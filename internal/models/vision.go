package models

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"slices"
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/pinterest"
	"github.com/Darlene-13/arete/internal/postgres"
	"github.com/Darlene-13/arete/internal/postgres/db"
)

const (
	VisionLimit      = 30
	visionImageBytes = 3 << 20
	visionImageSide  = 4000
)

type VisionPicture = db.ListVisionPicturesRow

type VisionModel struct {
	store *postgres.Store
	pins  *pinterest.Client
}

func NewVisionModel(store *postgres.Store, pins *pinterest.Client) *VisionModel {
	return &VisionModel{store: store, pins: pins}
}

func visionCaption(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	v := fault.Invalid{}
	v.Add(utf8.RuneCountInString(s) > 160, "caption", "Keep the words under 160 characters.")
	return s, v.Err()
}

func visionSize(image []byte) (width, height int, err error) {
	if len(image) > visionImageBytes {
		return 0, 0, fault.Invalid{"picture": "That picture is too large. Choose one under 3 MB."}
	}
	size, err := jpeg.DecodeConfig(bytes.NewReader(image))
	if err != nil {
		return 0, 0, fault.Invalid{"picture": "That isn’t a JPEG picture."}
	}
	if size.Width > visionImageSide || size.Height > visionImageSide {
		return 0, 0, fault.Invalid{"picture": "That picture is too large. Choose one under 4,000 pixels on each side."}
	}
	if _, err := jpeg.Decode(bytes.NewReader(image)); err != nil {
		return 0, 0, fault.Invalid{"picture": "That picture is damaged and can’t be opened."}
	}
	return size.Width, size.Height, nil
}

func (s *VisionModel) Add(ctx context.Context, userID uuid.UUID, caption string, image []byte) error {
	caption, err := visionCaption(caption)
	if err != nil {
		return err
	}
	return s.insert(ctx, userID, caption, "", image)
}

func (s *VisionModel) AddPin(ctx context.Context, userID uuid.UUID, link string) error {
	pin, picture, err := s.pins.Picture(ctx, link)
	switch {
	case errors.Is(err, pinterest.ErrNotPin):
		return fault.Invalid{"link": "That isn’t a link to a single pin. Open the pin on Pinterest, press Share and copy its link."}
	case errors.Is(err, pinterest.ErrMissing):
		return fault.Invalid{"link": "Pinterest has no public picture for that pin. It may be private or deleted."}
	case errors.Is(err, pinterest.ErrUnreachable):
		return fault.Invalid{"link": "Pinterest didn’t answer. Try that link again in a minute."}
	case err != nil:
		return err
	}
	if picture, err = asJPEG(picture); err != nil {
		return err
	}
	return s.insert(ctx, userID, "", pin, picture)
}

func asJPEG(picture []byte) ([]byte, error) {
	unknown := fault.Invalid{"link": "That pin’s picture is in a format the board can’t show. Save it to your device and add it as a picture."}
	size, format, err := image.DecodeConfig(bytes.NewReader(picture))
	if err != nil || size.Width > visionImageSide || size.Height > visionImageSide {
		return nil, unknown
	}
	if format == "jpeg" {
		return picture, nil
	}
	decoded, _, err := image.Decode(bytes.NewReader(picture))
	if err != nil {
		return nil, unknown
	}
	var b bytes.Buffer
	err = jpeg.Encode(&b, decoded, &jpeg.Options{Quality: 85})
	return b.Bytes(), err
}

func (s *VisionModel) insert(ctx context.Context, userID uuid.UUID, caption, pin string, image []byte) error {
	width, height, err := visionSize(image)
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.LockVision(ctx, userID); err != nil {
			return err
		}
		n, err := q.CountVisionPictures(ctx, userID)
		if err != nil {
			return err
		}
		if n >= VisionLimit {
			return fault.Invalid{"picture": fmt.Sprintf("Your board is full at %d pictures. Delete one to make room.", VisionLimit)}
		}
		return q.InsertVisionPicture(ctx, db.InsertVisionPictureParams{UserID: userID, Caption: caption, Pin: pin, Width: int32(width), Height: int32(height), Image: image})
	})
}

func (s *VisionModel) Pictures(ctx context.Context, userID uuid.UUID) ([]VisionPicture, error) {
	return s.store.ListVisionPictures(ctx, userID)
}

func (s *VisionModel) Image(ctx context.Context, userID, id uuid.UUID) ([]byte, error) {
	image, err := s.store.GetVisionImage(ctx, db.GetVisionImageParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fault.ErrNotFound
	}
	return image, err
}

func (s *VisionModel) Write(ctx context.Context, userID, id uuid.UUID, caption, note string) error {
	caption, err := visionCaption(caption)
	if err != nil {
		return err
	}
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > 2000 {
		return fault.Invalid{"note": "Keep your notes under 2,000 characters."}
	}
	return fault.Affected(s.store.WriteVisionPicture(ctx, db.WriteVisionPictureParams{ID: id, UserID: userID, Caption: caption, Note: note}))
}

func (s *VisionModel) Move(ctx context.Context, userID, id uuid.UUID, to string) error {
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := q.LockVision(ctx, userID); err != nil {
			return err
		}
		pictures, err := q.ListVisionPictures(ctx, userID)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(pictures))
		for i, p := range pictures {
			ids[i] = p.ID
		}
		if ids, err = reorder(ids, id, to); err != nil {
			return err
		}
		return q.OrderVisionPictures(ctx, db.OrderVisionPicturesParams{UserID: userID, Ids: ids})
	})
}

func reorder(ids []uuid.UUID, id uuid.UUID, to string) ([]uuid.UUID, error) {
	at := slices.Index(ids, id)
	if at < 0 {
		return nil, fault.ErrNotFound
	}
	var target int
	switch to {
	case "first":
		target = 0
	case "earlier":
		target = max(at-1, 0)
	case "later":
		target = min(at+1, len(ids)-1)
	default:
		return nil, fault.Invalid{"to": "Choose where the picture should go."}
	}
	return slices.Insert(slices.Delete(slices.Clone(ids), at, at+1), target, id), nil
}

func (s *VisionModel) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return fault.Affected(s.store.DeleteVisionPicture(ctx, db.DeleteVisionPictureParams{ID: id, UserID: userID}))
}
