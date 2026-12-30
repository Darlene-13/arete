package models

import (
	"context"
	"strings"
	"time"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

type Owner struct {
	db.User
	Loc *time.Location
}

func newOwner(u db.User) Owner {
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		loc = time.UTC
	}
	return Owner{User: u, Loc: loc}
}

func (u Owner) Today() time.Time { return u.DayOf(time.Now()) }

func (u Owner) DayOf(t time.Time) time.Time { return civil.Of(t, u.Loc, int(u.DayStartsAt)) }

func (u Owner) Bounds(day time.Time) (time.Time, time.Time) {
	return civil.Bounds(day, u.Loc, int(u.DayStartsAt))
}

type OwnerModel struct{ store *postgres.Store }

func NewOwnerModel(store *postgres.Store) *OwnerModel { return &OwnerModel{store: store} }

func (s *OwnerModel) Current(ctx context.Context) (Owner, error) {
	u, err := s.store.GetOwner(ctx)
	if err != nil {
		return Owner{}, err
	}
	return newOwner(u), nil
}

func checkTimezone(v fault.Invalid, tz string) {
	_, err := time.LoadLocation(tz)
	v.Add(err != nil || tz == "" || tz == "Local", "timezone", "Choose a timezone such as Africa/Nairobi or America/New_York.")
}

func (s *OwnerModel) UpdateProfile(ctx context.Context, u Owner, name, tz string, dayStartsAt int) error {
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
