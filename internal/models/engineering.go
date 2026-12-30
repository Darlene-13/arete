package models

import (
	"context"
	"uuid"

	"github.com/Darlene-13/arete/internal/postgres/db"
)

var EngineeringAreas = []string{"backend", "infrastructure", "agentic"}

func (s *LearningModel) AreaPaths(ctx context.Context, userID uuid.UUID, area string) ([]db.ListPathsRow, error) {
	return s.store.ListPaths(ctx, db.ListPathsParams{UserID: userID, Area: &area})
}

func (s *LearningModel) AreaTopics(ctx context.Context, userID uuid.UUID, area string) ([]db.ListAreaTopicsRow, error) {
	return s.store.ListAreaTopics(ctx, db.ListAreaTopicsParams{UserID: userID, Area: area})
}

func (s *LearningModel) AreaEvidence(ctx context.Context, userID uuid.UUID, area string) ([]db.ListAreaEvidenceRow, error) {
	return s.store.ListAreaEvidence(ctx, db.ListAreaEvidenceParams{UserID: userID, Area: area})
}

func (s *LearningModel) AreaStudy(ctx context.Context, userID uuid.UUID, area string) ([]db.ListAreaStudyRow, error) {
	return s.store.ListAreaStudy(ctx, db.ListAreaStudyParams{UserID: userID, Area: area})
}
