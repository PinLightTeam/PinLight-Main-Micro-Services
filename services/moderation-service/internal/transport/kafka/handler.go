package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	pkgkafka "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/consumer"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

const (
	markEntityType    = cases.EntityMark
	commentEntityType = cases.EntityComment
)

type CaseCreator interface {
	Enqueue(ctx context.Context, params cases.CreateCaseParams) (*cases.QueueItem, error)
}

type Handler struct {
	cases  CaseCreator
	logger *zap.Logger
}

func NewHandler(caseService CaseCreator, logger *zap.Logger) *Handler {
	return &Handler{cases: caseService, logger: logger}
}

func (h *Handler) HandleMessage(ctx context.Context, msg kafka.Message) error {
	var event events.RawEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return consumer.Skip(fmt.Errorf("unmarshal moderation event: %w", err))
	}

	eventType := event.Type
	if eventType == "" {
		eventType = pkgkafka.ExtractMeta(msg).EventType
	}
	if eventType == "" {
		return consumer.Skip(errors.New("moderation event type is missing"))
	}

	var (
		entityType string
		entityID   uint
		authorID   uint
		snapshot   json.RawMessage
	)
	switch eventType {
	case events.CommentCreated:
		var payload events.CommentPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return consumer.Skip(fmt.Errorf("unmarshal comment-created payload: %w", err))
		}
		if payload.CommentID == 0 || payload.UserID == 0 || payload.Content == "" {
			return consumer.Skip(errors.New("comment-created payload is missing required fields"))
		}
		entityType = commentEntityType
		entityID = payload.CommentID
		authorID = payload.UserID
		snapshot = event.Payload

	case events.MarkCreated, "mark.created":
		var payload events.MarkPayload
		if err := json.Unmarshal(event.Payload, &payload); err != nil {
			return consumer.Skip(fmt.Errorf("unmarshal mark-created payload: %w", err))
		}
		if payload.MarkID <= 0 || payload.OwnerID <= 0 {
			return consumer.Skip(errors.New("mark-created payload is missing required fields"))
		}
		entityType = markEntityType
		entityID = uint(payload.MarkID)
		authorID = uint(payload.OwnerID)
		snapshot = payload.ModerationSnapshot
		if len(snapshot) == 0 {
			snapshot = event.Payload
		}

	default:
		// В подписанных топиках есть и другие типы событий. Они не относятся
		// к создаваемому контенту и штатно коммитятся без повторной обработки.
		return nil
	}

	if event.ID == "" {
		return consumer.Skip(errors.New("moderation event ID is missing"))
	}

	_, err := h.cases.Enqueue(ctx, cases.CreateCaseParams{
		EntityType:    entityType,
		EntityID:      entityID,
		AuthorID:      authorID,
		Snapshot:      snapshot,
		SourceEventID: event.ID,
	})
	if err != nil {
		var domainErr apperror.DomainError
		if errors.As(err, &domainErr) && domainErr.HTTPStatus() < 500 {
			return consumer.Skip(err)
		}
		h.logger.Error("failed to create moderation queue item; message will be retried",
			zap.String("event_id", event.ID),
			zap.String("event_type", eventType),
			zap.Error(err),
		)
		return consumer.Retryable(err)
	}

	h.logger.Info("moderation queue item created",
		zap.String("event_id", event.ID),
		zap.String("event_type", eventType),
		zap.String("entity_type", entityType),
		zap.Uint("entity_id", entityID),
	)
	return nil
}
