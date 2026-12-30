package owner

import (
	"context"
	"strings"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/fault"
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

type Service struct{ store *database.Store }

func New(store *database.Store) *Service { return &Service{store: store} }

func (s *Service) Current(ctx context.Context) (User, error) {
	u, err := s.store.GetOwner(ctx)
	if err != nil {
		return User{}, err
	}
	return newUser(u), nil
}

func checkTimezone(v fault.Invalid, tz string) {
	_, err := time.LoadLocation(tz)
	v.Add(err != nil || tz == "" || tz == "Local", "timezone", "Choose a timezone such as Africa/Nairobi or America/New_York.")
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
