package learning

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Darlene-13/arete/internal/database"
	"github.com/Darlene-13/arete/internal/database/db"
	"github.com/Darlene-13/arete/internal/entity"
	"github.com/Darlene-13/arete/internal/fault"
	"github.com/Darlene-13/arete/internal/notes"
	"github.com/Darlene-13/arete/internal/owner"
)

var (
	Statuses   = []string{"active", "paused", "completed"}
	Activities = []string{"read", "watch", "explain", "practise", "build", "review"}
	Levels     = []string{"Not started", "Read about it", "Understand the concept", "Explain it clearly", "Implement it independently", "Apply it in a real system"}
)

const EvidenceFrom = 3

type Service struct{ store *database.Store }

func New(store *database.Store) *Service { return &Service{store} }

type PathInput struct {
	ID         uuid.UUID
	Title      string
	Objectives string
	Status     string
	Tags       []string
	Version    int32
}

func (in *PathInput) prepare() (entity.Draft, error) {
	in.Title = strings.TrimSpace(in.Title)
	d := entity.Draft{ID: in.ID, Kind: entity.Path, Title: in.Title, Body: in.Objectives, Tags: in.Tags}
	v := fault.Invalid{}
	d.Check(v, true)
	v.Add(!slices.Contains(Statuses, in.Status), "status", "Choose a status.")
	return d, v.Err()
}

func (s *Service) CreatePath(ctx context.Context, userID uuid.UUID, in PathInput) (uuid.UUID, error) {
	in.ID, in.Status = uuid.NewV7(), "active"
	d, err := in.prepare()
	if err != nil {
		return in.ID, err
	}
	return in.ID, s.store.InTx(ctx, func(q *db.Queries) error {
		if err := entity.Create(ctx, q, userID, d); err != nil {
			return err
		}
		return q.InsertPath(ctx, db.InsertPathParams{ID: in.ID, Objectives: in.Objectives})
	})
}

func (s *Service) UpdatePath(ctx context.Context, userID uuid.UUID, in PathInput) error {
	d, err := in.prepare()
	if err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if _, err := entity.Update(ctx, q, userID, d, in.Version); err != nil {
			return err
		}
		return q.UpdatePath(ctx, db.UpdatePathParams{ID: in.ID, Objectives: in.Objectives, Status: in.Status})
	})
}

func found[T any](v T, err error) (T, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return v, fault.NotFound
	}
	return v, err
}

func (s *Service) Path(ctx context.Context, userID, id uuid.UUID) (db.GetPathRow, error) {
	return found(s.store.GetPath(ctx, db.GetPathParams{ID: id, UserID: userID}))
}

func (s *Service) Paths(ctx context.Context, userID uuid.UUID, status *string) ([]db.ListPathsRow, error) {
	return s.store.ListPaths(ctx, db.ListPathsParams{UserID: userID, Status: status})
}

func (s *Service) AddTopic(ctx context.Context, userID, pathID uuid.UUID, title string) error {
	d := entity.Draft{ID: uuid.NewV7(), Kind: entity.Topic, Title: strings.TrimSpace(title)}
	v := fault.Invalid{}
	d.Check(v, true)
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		if err := entity.Create(ctx, q, userID, d); err != nil {
			return err
		}
		return fault.Affected(q.InsertTopic(ctx, db.InsertTopicParams{ID: d.ID, PathID: pathID, UserID: userID}))
	})
}

func (s *Service) RenameTopic(ctx context.Context, userID, id uuid.UUID, title string, version int32) error {
	d := entity.Draft{ID: id, Kind: entity.Topic, Title: strings.TrimSpace(title)}
	v := fault.Invalid{}
	d.Check(v, true)
	if err := v.Err(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(q *db.Queries) error {
		_, err := entity.Update(ctx, q, userID, d, version)
		return err
	})
}

func (s *Service) Topic(ctx context.Context, userID, id uuid.UUID) (db.GetTopicRow, error) {
	return found(s.store.GetTopic(ctx, db.GetTopicParams{ID: id, UserID: userID}))
}

func (s *Service) Topics(ctx context.Context, userID, pathID uuid.UUID) ([]db.ListTopicsRow, error) {
	return s.store.ListTopics(ctx, db.ListTopicsParams{PathID: pathID, UserID: userID})
}

func (s *Service) SetReview(ctx context.Context, userID, id uuid.UUID, day *time.Time) error {
	return fault.Affected(s.store.SetTopicReview(ctx, db.SetTopicReviewParams{ID: id, UserID: userID, NextReview: day}))
}

func (s *Service) DueForReview(ctx context.Context, u owner.User) ([]db.ListTopicsDueForReviewRow, error) {
	return s.store.ListTopicsDueForReview(ctx, db.ListTopicsDueForReviewParams{UserID: u.ID, Today: u.Today()})
}

func (s *Service) RecordLevel(ctx context.Context, u owner.User, topicID uuid.UUID, level int, evidence, link string, day time.Time) error {
	evidence, link = strings.TrimSpace(evidence), strings.TrimSpace(link)
	v := fault.Invalid{}
	v.Add(level < 1 || level > 5, "level", "Choose a level.")
	v.Add(level >= EvidenceFrom && evidence == "" && link == "", "evidence", "From “Explain it clearly” upwards, note what shows it: an explanation you wrote, code, or a system you built.")
	v.Add(!notes.ValidLink(link), "link", "Links must start with http:// or https://.")
	v.Add(utf8.RuneCountInString(evidence) > 5000, "evidence", "Keep the evidence under 5,000 characters.")
	v.Add(day.IsZero(), "day", "Choose a date.")
	v.Add(day.After(u.Today()), "day", "That day has not happened yet.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertTopicLevel(ctx, db.InsertTopicLevelParams{TopicID: topicID, UserID: u.ID, Level: int16(level),
		Evidence: notes.Optional(evidence), EvidenceUrl: notes.Optional(link), ReachedDay: day}))
}

func (s *Service) LevelHistory(ctx context.Context, userID, topicID uuid.UUID) ([]db.TopicLevel, error) {
	return s.store.ListTopicLevels(ctx, db.ListTopicLevelsParams{TopicID: topicID, UserID: userID})
}

func (s *Service) DeleteLevel(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.DeleteTopicLevel(ctx, db.DeleteTopicLevelParams{ID: id, UserID: userID}))
}

func (s *Service) LogStudy(ctx context.Context, u owner.User, topicID uuid.UUID, day time.Time, minutes int, activity, text string) error {
	text = strings.TrimSpace(text)
	v := fault.Invalid{}
	v.Add(day.IsZero(), "day", "Choose a date.")
	v.Add(day.After(u.Today()), "day", "That day has not happened yet.")
	v.Add(minutes < 1 || minutes > 1440, "minutes", "Enter between 1 and 1440 minutes.")
	v.Add(!slices.Contains(Activities, activity), "activity", "Choose what you did.")
	v.Add(utf8.RuneCountInString(text) > 5000, "notes", "Keep session notes under 5,000 characters.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertStudySession(ctx, db.InsertStudySessionParams{TopicID: topicID, UserID: u.ID, Day: day, Minutes: int32(minutes), Activity: activity, Notes: text}))
}

func (s *Service) StudySessions(ctx context.Context, userID, topicID uuid.UUID) ([]db.StudySession, error) {
	return s.store.ListStudySessions(ctx, db.ListStudySessionsParams{TopicID: topicID, UserID: userID})
}

func (s *Service) DeleteStudy(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.DeleteStudySession(ctx, db.DeleteStudySessionParams{ID: id, UserID: userID}))
}

func (s *Service) AddResource(ctx context.Context, userID, pathID uuid.UUID, title, link string) error {
	title, link = strings.TrimSpace(title), strings.TrimSpace(link)
	v := fault.Invalid{}
	v.Add(title == "" || utf8.RuneCountInString(title) > 300, "title", "Name the resource in up to 300 characters.")
	v.Add(!notes.ValidLink(link), "url", "Links must start with http:// or https://.")
	if err := v.Err(); err != nil {
		return err
	}
	return fault.Affected(s.store.InsertResource(ctx, db.InsertResourceParams{PathID: pathID, UserID: userID, Title: title, Url: notes.Optional(link)}))
}

func (s *Service) Resources(ctx context.Context, userID, pathID uuid.UUID) ([]db.LearningResource, error) {
	return s.store.ListResources(ctx, db.ListResourcesParams{PathID: pathID, UserID: userID})
}

func (s *Service) ToggleResource(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.ToggleResource(ctx, db.ToggleResourceParams{ID: id, UserID: userID}))
}

func (s *Service) DeleteResource(ctx context.Context, userID, id uuid.UUID) (uuid.UUID, error) {
	return found(s.store.DeleteResource(ctx, db.DeleteResourceParams{ID: id, UserID: userID}))
}
