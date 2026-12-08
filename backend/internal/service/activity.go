package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"

	db "github.com/ali-samuel/ally/internal/repository/db"
	"github.com/ali-samuel/ally/internal/model"
)

type ActivityService struct {
	queries *db.Queries
}

func NewActivityService(queries *db.Queries) *ActivityService {
	return &ActivityService{queries: queries}
}

func (s *ActivityService) Log(
	ctx context.Context,
	entityType, entityID, actorID, action string,
	metadata map[string]any,
) error {
	entityUUID, err := uuid.Parse(entityID)
	if err != nil {
		return fmt.Errorf("invalid entity id: %w", err)
	}

	actorUUID, err := uuid.Parse(actorID)
	if err != nil {
		return fmt.Errorf("invalid actor id: %w", err)
	}

	// Build the NullRawMessage for JSONB
	var metaVal pqtype.NullRawMessage
	if metadata != nil {
		metaBytes, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("serializing metadata: %w", err)
		}
		metaVal = pqtype.NullRawMessage{RawMessage: metaBytes, Valid: true}
	}

	_, err = s.queries.CreateActivityLog(ctx, db.CreateActivityLogParams{
		EntityType: entityType,
		EntityID:   entityUUID,
		ActorID:    uuid.NullUUID{UUID: actorUUID, Valid: true},
		Action:     action,
		Metadata:   metaVal,
	})
	return err
}

func (s *ActivityService) ListByEntity(ctx context.Context, entityType, entityID string, limit, offset int) ([]model.ActivityResponse, error) {
	entityUUID, err := uuid.Parse(entityID)
	if err != nil {
		return nil, fmt.Errorf("invalid entity id: %w", err)
	}

	logs, err := s.queries.ListActivityByEntity(ctx, db.ListActivityByEntityParams{
		EntityType: entityType,
		EntityID:   entityUUID,
		Limit:      int32(limit),
		Offset:     int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("listing activity: %w", err)
	}

	return toActivityResponses(logs), nil
}

func (s *ActivityService) ListByActor(ctx context.Context, actorID string, limit, offset int) ([]model.ActivityResponse, error) {
	actorUUID, err := uuid.Parse(actorID)
	if err != nil {
		return nil, fmt.Errorf("invalid actor id: %w", err)
	}

	logs, err := s.queries.ListActivityByActor(ctx, db.ListActivityByActorParams{
		ActorID: uuid.NullUUID{UUID: actorUUID, Valid: true},
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("listing activity by actor: %w", err)
	}

	return toActivityResponses(logs), nil
}

func toActivityResponses(logs []db.ActivityLog) []model.ActivityResponse {
	result := make([]model.ActivityResponse, len(logs))
	for i, l := range logs {
		result[i] = toActivityResponse(l)
	}
	return result
}

func toActivityResponse(l db.ActivityLog) model.ActivityResponse {
	resp := model.ActivityResponse{
		ID:         l.ID.String(),
		EntityType: l.EntityType,
		EntityID:   l.EntityID.String(),
		Action:     l.Action,
		CreatedAt:  l.CreatedAt,
	}
	if l.ActorID.Valid {
		s := l.ActorID.UUID.String()
		resp.ActorID = &s
	}
	// Deserialize JSONB metadata back to map
	if l.Metadata.Valid {
		var meta map[string]any
		if err := json.Unmarshal(l.Metadata.RawMessage, &meta); err == nil {
			resp.Metadata = meta
		}
	}
	return resp
}
