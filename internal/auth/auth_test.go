package auth

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/testdb"
)

const token = "a-long-enough-setup-token"

func input() SetupInput {
	return SetupInput{Token: token, Email: "owner@example.com", Name: "Owner", Password: "correct horse battery", Timezone: "Africa/Nairobi"}
}

func TestPasswordHash(t *testing.T) {
	t.Parallel()
	h := HashPassword("pässword with spaces")
	if strings.Contains(h, "pässword") || h == HashPassword("pässword with spaces") {
		t.Fatal("hash must be salted and must not contain the password")
	}
	for _, c := range []struct {
		pw   string
		want bool
	}{{"pässword with spaces", true}, {"password with spaces", false}, {"", false}} {
		if ok, err := VerifyPassword(h, c.pw); err != nil || ok != c.want {
			t.Errorf("%q: %v, %v", c.pw, ok, err)
		}
	}
	for _, bad := range []string{"", "plain", "$argon2id$v=19$m=1,t=1,p=1$$", "$2b$10$abc"} {
		if ok, err := VerifyPassword(bad, "x"); ok || err == nil {
			t.Errorf("malformed hash %q was accepted", bad)
		}
	}
}

func TestSetupAllowsExactlyOneOwner(t *testing.T) {
	t.Parallel()
	s, ctx := New(testdb.Open(t), token), context.Background()
	wrong := input()
	wrong.Token = "not-the-token-at-all"
	var invalid fault.Invalid
	if err := s.Setup(ctx, wrong, "1.1.1.1"); !errors.As(err, &invalid) || invalid["token"] == "" {
		t.Fatalf("wrong token: %v", err)
	}
	if err := New(s.store, "short").Setup(ctx, input(), "1.1.1.1"); !errors.Is(err, ErrSetupClosed) {
		t.Fatalf("a weak SETUP_TOKEN must disable setup: %v", err)
	}
	var wg sync.WaitGroup
	results := make([]error, 4)
	for i := range results {
		wg.Go(func() { results[i] = s.Setup(ctx, input(), "1.1.1.1") })
	}
	wg.Wait()
	created := 0
	for _, err := range results {
		if err == nil {
			created++
		} else if !errors.Is(err, ErrSetupClosed) {
			t.Errorf("unexpected: %v", err)
		}
	}
	if created != 1 {
		t.Fatalf("%d owners created", created)
	}
}

func TestSessionsAndThrottling(t *testing.T) {
	t.Parallel()
	s, ctx := New(testdb.Open(t), token), context.Background()
	if err := s.Setup(ctx, input(), "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	login := func(pw, ip string) (string, error) { return s.Login(ctx, " OWNER@example.com ", pw, ip, "test") }
	a, err := login("correct horse battery", "1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := login("correct horse battery", "1.1.1.1")
	if err != nil || a == b {
		t.Fatal("each login needs its own token", err)
	}
	u, err := s.Authenticate(ctx, a)
	if err != nil || u.Loc.String() != "Africa/Nairobi" {
		t.Fatal(u.Loc, err)
	}
	for _, bad := range []string{"", "x", strings.Repeat("A", 43)} {
		if _, err := s.Authenticate(ctx, bad); !errors.Is(err, fault.NotFound) {
			t.Errorf("token %q: %v", bad, err)
		}
	}
	if err := s.ChangePassword(ctx, u, "correct horse battery", "a different passphrase", a, "1.1.1.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, b); !errors.Is(err, fault.NotFound) {
		t.Error("changing the password must sign out other devices")
	}
	if _, err := s.Authenticate(ctx, a); err != nil {
		t.Error("the device that changed the password stays signed in", err)
	}
	for range maxFailuresPerIP {
		if _, err := login("wrong", "6.6.6.6"); !errors.Is(err, ErrBadCredentials) {
			t.Fatal(err)
		}
	}
	if _, err := login("a different passphrase", "6.6.6.6"); !errors.Is(err, ErrThrottled) {
		t.Errorf("a blocked address must stay blocked even with the right password: %v", err)
	}
	if _, err := login("a different passphrase", "7.7.7.7"); err != nil {
		t.Errorf("the owner must still get in from elsewhere: %v", err)
	}
	if _, err := s.store.Pool.Exec(ctx, "UPDATE sessions SET expires_at = now()"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, a); !errors.Is(err, fault.NotFound) {
		t.Error("expired sessions must not authenticate")
	}
}
