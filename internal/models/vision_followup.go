package models

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/civil"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

var VisionStatuses = []string{"closer", "not_started", "stuck", "happened"}

type (
	VisionFollowUp = db.VisionFollowup
	VisionBoard    = db.VisionBoard
)

type VisionCheck struct {
	Picture VisionPicture
	Now     VisionFollowUp
	Last    *VisionFollowUp
}

func MonthOf(day time.Time) time.Time { return civil.Date(day.Year(), day.Month(), 1) }

func (s *VisionModel) Board(ctx context.Context, userID uuid.UUID) (VisionBoard, error) {
	b, err := s.store.GetVisionBoard(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return VisionBoard{UserID: userID}, nil
	}
	return b, err
}

func (s *VisionModel) SetItalic(ctx context.Context, userID uuid.UUID, italic bool) error {
	return s.store.SetVisionItalic(ctx, db.SetVisionItalicParams{UserID: userID, Italic: italic})
}

func (s *VisionModel) SetReady(ctx context.Context, userID uuid.UUID, ready bool) error {
	return s.store.SetVisionReady(ctx, db.SetVisionReadyParams{UserID: userID, Ready: ready})
}

func (s *VisionModel) FollowUpDue(ctx context.Context, u Owner) (bool, error) {
	due, err := s.store.VisionFollowUpDue(ctx, db.VisionFollowUpDueParams{UserID: u.ID, Month: MonthOf(u.Today())})
	return due != nil && *due, err
}

func (s *VisionModel) Month(ctx context.Context, u Owner, month time.Time) ([]VisionCheck, error) {
	pictures, err := s.store.ListVisionPictures(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	written, err := s.store.ListVisionFollowUps(ctx, db.ListVisionFollowUpsParams{UserID: u.ID, Month: month})
	if err != nil {
		return nil, err
	}
	end, _ := u.Bounds(month.AddDate(0, 1, 0))
	return visionMonth(pictures, written, month, end), nil
}

func visionMonth(pictures []VisionPicture, written []VisionFollowUp, month, end time.Time) []VisionCheck {
	var out []VisionCheck
	for _, p := range pictures {
		if !p.CreatedAt.Before(end) {
			continue
		}
		check := VisionCheck{Picture: p}
		for i, f := range written {
			if f.PictureID != p.ID {
				continue
			}
			if f.Month.Equal(month) {
				check.Now = f
			} else if check.Last == nil {
				check.Last = &written[i]
			}
		}
		out = append(out, check)
	}
	return out
}

type VisionAnswer struct{ Status, Did, Next string }

func (a *VisionAnswer) check() error {
	a.Did, a.Next = strings.TrimSpace(a.Did), strings.TrimSpace(a.Next)
	v := fault.Invalid{}
	v.Add(a.Status != "" && !slices.Contains(VisionStatuses, a.Status), "status", "Choose how it’s going from the list.")
	v.Add(a.Status == "" && a.Did+a.Next != "", "status", "Choose how it’s going for each picture you wrote about.")
	v.Add(utf8.RuneCountInString(a.Did) > 2000 || utf8.RuneCountInString(a.Next) > 2000, "did", "Keep each answer under 2,000 characters.")
	return v.Err()
}

func (s *VisionModel) SaveMonth(ctx context.Context, u Owner, month time.Time, answer func(uuid.UUID) VisionAnswer) error {
	if month.After(MonthOf(u.Today())) {
		return fault.Invalid{"month": "That month hasn’t started yet."}
	}
	checks, err := s.Month(ctx, u, month)
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		for _, c := range checks {
			a := answer(c.Picture.ID)
			if err := a.check(); err != nil {
				return err
			}
			if a.Status == "" {
				err = q.DeleteVisionFollowUp(ctx, db.DeleteVisionFollowUpParams{PictureID: c.Picture.ID, Month: month})
			} else {
				err = q.SaveVisionFollowUp(ctx, db.SaveVisionFollowUpParams{PictureID: c.Picture.ID, Month: month, Status: a.Status, Did: a.Did, Next: a.Next})
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}
