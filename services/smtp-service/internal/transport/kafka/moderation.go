package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/consumer"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/domain/email"
	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

func (h *Handler) handleModerationRejected(ctx context.Context, msg kafka.Message) error {
	var event events.RawEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return consumer.Skip(err)
	}
	p, err := events.ParseModerationRejected(event.Payload)
	if err != nil {
		return consumer.Skip(err)
	}
	recipient, err := h.users.GetUserByID(ctx, int64(p.AuthorID))
	if err != nil {
		return h.classifyLookupError(err, p.AuthorID)
	}
	userID := uint64(p.AuthorID)
	label := "Метка"
	if p.EntityType == "comment" {
		label = "Комментарий"
	}
	_, err = h.emails.Enqueue(ctx, email.EnqueueInput{
		TemplateID: "moderationRejected", ToEmail: recipient.Email, UserID: &userID,
		IdempotencyKey: fmt.Sprintf("%s:%d", events.ModerationRejected, p.CaseID), TraceID: traceID(msg),
		Data: map[string]any{"username": authorName(recipient.Username), "entityLabel": label, "entityId": p.EntityID, "caseId": p.CaseID, "verdict": p.Verdict, "mapUrl": h.frontendPath("/map")},
	})
	if err != nil {
		return h.classifyEnqueueErrorFor(err, "moderation rejection", zap.Uint("case_id", p.CaseID))
	}
	return nil
}
