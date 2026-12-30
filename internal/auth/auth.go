package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/fault"
)

const (
	sessionIdle     = 30 * 24 * time.Hour
	sessionAbsolute = 90 * 24 * time.Hour
	touchEvery      = time.Hour

	maxFailuresPerIP      = 8
	maxFailuresPerAccount = 30

	MinSetupToken = 16
)

var (
	ErrBadCredentials = errors.New("that email and password do not match")
	ErrThrottled      = errors.New("too many attempts; wait fifteen minutes and try again")
	ErrSetupClosed    = errors.New("setup is not available")
)

type User struct {
	db.User
	Loc *time.Location
}

func newUser(u db.User) User {
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		loc = time.UTC
	}
	return User{User: u, Loc: loc}
}

func (u User) Today() time.Time { return u.DayOf(time.Now()) }

func (u User) DayOf(t time.Time) time.Time { return civil.Of(t, u.Loc, int(u.DayStartsAt)) }

func (u User) Bounds(day time.Time) (time.Time, time.Time) {
	return civil.Bounds(day, u.Loc, int(u.DayStartsAt))
}

type Service struct {
	store      *database.Store
	setupToken string
	decoy      func() string
}

func New(store *database.Store, setupToken string) *Service {
	return &Service{store: store, setupToken: setupToken, decoy: sync.OnceValue(func() string { return HashPassword("decoy") })}
}

func (s *Service) OwnerExists(ctx context.Context) (bool, error) { return s.store.OwnerExists(ctx) }

func (s *Service) SetupEnabled() bool { return len(s.setupToken) >= MinSetupToken }

type SetupInput struct{ Token, Email, Name, Password, Timezone string }

func (s *Service) Setup(ctx context.Context, in SetupInput, ip string) error {
	if !s.SetupEnabled() {
		return ErrSetupClosed
	}
	exists, err := s.store.OwnerExists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return ErrSetupClosed
	}
	key := "setup:" + ip
	if blocked, err := s.store.GetBlockedUntil(ctx, []string{key}); err != nil {
		return err
	} else if blocked {
		return ErrThrottled
	}
	in.Email, in.Name = strings.TrimSpace(in.Email), strings.TrimSpace(in.Name)
	v := fault.Invalid{}
	given, want := sha256.Sum256([]byte(in.Token)), sha256.Sum256([]byte(s.setupToken))
	if subtle.ConstantTimeCompare(given[:], want[:]) != 1 {
		if err := s.store.RecordLoginFailure(ctx, db.RecordLoginFailureParams{Key: key, MaxFailures: maxFailuresPerIP}); err != nil {
			return err
		}
		v["token"] = "That setup token does not match SETUP_TOKEN."
	}
	addr, err := mail.ParseAddress(in.Email)
	v.Add(err != nil || addr.Address != in.Email, "email", "Enter a valid email address.")
	v.Add(in.Name == "", "name", "Enter the name you want to be greeted by.")
	checkPassword(v, "password", in.Password)
	checkTimezone(v, in.Timezone)
	if err := v.Err(); err != nil {
		return err
	}
	_, err = s.store.CreateOwner(ctx, db.CreateOwnerParams{
		Email: in.Email, DisplayName: in.Name, Timezone: in.Timezone, PasswordHash: HashPassword(in.Password)})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrSetupClosed
	}
	return err
}

func checkPassword(v fault.Invalid, field, p string) {
	v.Add(utf8.RuneCountInString(p) < 12, field, "Use at least 12 characters.")
	v.Add(len(p) > 512, field, "Use a shorter password.")
}

func checkTimezone(v fault.Invalid, tz string) {
	_, err := time.LoadLocation(tz)
	v.Add(err != nil || tz == "" || tz == "Local", "timezone", "Choose a timezone such as Africa/Nairobi or America/New_York.")
}

func (s *Service) Login(ctx context.Context, email, password, ip, userAgent string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 320 || len(password) > 512 {
		return "", ErrBadCredentials
	}
	ipKey, acctKey := "ip:"+ip, "acct:"+email
	if blocked, err := s.store.GetBlockedUntil(ctx, []string{ipKey, acctKey}); err != nil {
		return "", err
	} else if blocked {
		return "", ErrThrottled
	}
	user, err := s.store.GetUserByEmail(ctx, email)
	known := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	hash := user.PasswordHash
	if !known {
		hash = s.decoy()
	}
	ok, err := VerifyPassword(hash, password)
	if err != nil {
		return "", err
	}
	if !ok || !known {
		if err := s.store.RecordLoginFailure(ctx, db.RecordLoginFailureParams{Key: ipKey, MaxFailures: maxFailuresPerIP}); err != nil {
			return "", err
		}
		if err := s.store.RecordLoginFailure(ctx, db.RecordLoginFailureParams{Key: acctKey, MaxFailures: maxFailuresPerAccount}); err != nil {
			return "", err
		}
		if known {
			if err := s.store.InsertAuthEvent(ctx, db.InsertAuthEventParams{UserID: &user.ID, Event: "login_failed"}); err != nil {
				return "", err
			}
		}
		return "", ErrBadCredentials
	}
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	if len(userAgent) > 300 {
		userAgent = strings.ToValidUTF8(userAgent[:300], "")
	}
	err = s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.CreateSession(ctx, db.CreateSessionParams{TokenHash: hashToken(token), UserID: user.ID,
			ExpiresAt: time.Now().Add(sessionIdle), UserAgent: &userAgent}); err != nil {
			return err
		}
		if err := q.ClearLoginFailures(ctx, []string{ipKey, acctKey}); err != nil {
			return err
		}
		if err := q.DeleteExpiredSessions(ctx); err != nil {
			return err
		}
		return q.InsertAuthEvent(ctx, db.InsertAuthEventParams{UserID: &user.ID, Event: "login"})
	})
	return token, err
}

func hashToken(token string) []byte { h := sha256.Sum256([]byte(token)); return h[:] }

func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if len(token) != 43 {
		return User{}, fault.NotFound
	}
	row, err := s.store.GetSessionUser(ctx, hashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, fault.NotFound
	}
	if err != nil {
		return User{}, err
	}
	if time.Since(row.LastSeenAt) > touchEvery {
		expires := time.Now().Add(sessionIdle)
		if limit := row.SessionCreatedAt.Add(sessionAbsolute); expires.After(limit) {
			expires = limit
		}
		if err := s.store.TouchSession(ctx, db.TouchSessionParams{TokenHash: hashToken(token), ExpiresAt: expires}); err != nil {
			return User{}, err
		}
	}
	return newUser(row.User), nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.store.DeleteSession(ctx, hashToken(token))
}

func (s *Service) SessionCount(ctx context.Context, u User) (int64, error) {
	return s.store.CountSessions(ctx, u.ID)
}

func (s *Service) LogoutOthers(ctx context.Context, u User, token string) (int64, error) {
	return s.store.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: u.ID, TokenHash: hashToken(token)})
}

func (s *Service) UpdateProfile(ctx context.Context, u User, name, tz string, dayStartsAt int) error {
	name = strings.TrimSpace(name)
	v := fault.Invalid{}
	v.Add(name == "" || len(name) > 100, "name", "Enter a name of up to 100 characters.")
	v.Add(dayStartsAt < 0 || dayStartsAt > 6, "day_starts_at", "Choose an hour between midnight and 6 am.")
	checkTimezone(v, tz)
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.UpdateProfile(ctx, db.UpdateProfileParams{ID: u.ID, DisplayName: name, Timezone: tz, DayStartsAt: int16(dayStartsAt)})
}

func (s *Service) ChangePassword(ctx context.Context, u User, current, next, token, ip string) error {
	key := "password:" + ip
	if blocked, err := s.store.GetBlockedUntil(ctx, []string{key}); err != nil {
		return err
	} else if blocked {
		return ErrThrottled
	}
	ok, err := VerifyPassword(u.PasswordHash, current)
	if err != nil {
		return err
	}
	v := fault.Invalid{}
	if !ok {
		if err := s.store.RecordLoginFailure(ctx, db.RecordLoginFailureParams{Key: key, MaxFailures: maxFailuresPerIP}); err != nil {
			return err
		}
		v["current"] = "Your current password is not correct."
	}
	checkPassword(v, "next", next)
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.UpdatePassword(ctx, db.UpdatePasswordParams{ID: u.ID, PasswordHash: HashPassword(next)}); err != nil {
			return err
		}
		if _, err := q.DeleteOtherSessions(ctx, db.DeleteOtherSessionsParams{UserID: u.ID, TokenHash: hashToken(token)}); err != nil {
			return err
		}
		return q.InsertAuthEvent(ctx, db.InsertAuthEventParams{UserID: &u.ID, Event: "password_changed"})
	})
}

func (s *Service) ResetPassword(ctx context.Context, email, next string) error {
	v := fault.Invalid{}
	checkPassword(v, "password", next)
	if err := v.Err(); err != nil {
		return err
	}
	u, err := s.store.GetUserByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, pgx.ErrNoRows) {
		return fault.NotFound
	}
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.UpdatePassword(ctx, db.UpdatePasswordParams{ID: u.ID, PasswordHash: HashPassword(next)}); err != nil {
			return err
		}
		if err := q.DeleteAllSessions(ctx, u.ID); err != nil {
			return err
		}
		return q.InsertAuthEvent(ctx, db.InsertAuthEventParams{UserID: &u.ID, Event: "password_reset"})
	})
}
