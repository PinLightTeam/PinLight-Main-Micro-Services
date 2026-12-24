package kafka

import (
	"context"
	"errors"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/app/use_cases/push"
	"github.com/stretchr/testify/require"
)

type moderationPushStub struct {
	recipient uint
	payload   push.Push
	calls     int
	result    push.Result
	err       error
}

func (s *moderationPushStub) Handle(_ context.Context, recipient uint, payload push.Push) (push.Result, error) {
	s.recipient, s.payload = recipient, payload
	s.calls++
	return s.result, s.err
}

func TestModerationRejectionNotifiesOnlyAuthorAndRetriesFailures(t *testing.T) {
	for _, entity := range []string{"mark", "comment"} {
		h, _ := newHandler()
		sender := &moderationPushStub{}
		h.WithModeration(sender)
		msg := message(t, pnlevents.ModerationRejected, pnlevents.ModerationRejectedPayload{CaseID: 12, EntityID: 42, EntityType: entity, AuthorID: 7, Verdict: "Нарушение"})
		require.NoError(t, h.HandleMessage(context.Background(), msg))
		require.Equal(t, uint(7), sender.recipient)
		require.Equal(t, "Нарушение", sender.payload.Body)
		require.Equal(t, "12", sender.payload.Data["caseId"])
		sender.err = errors.New("FCM down")
		require.ErrorIs(t, h.HandleMessage(context.Background(), msg), pnlconsumer.ErrRetryable)
		sender.err = nil
		sender.result.Failed = 1
		require.ErrorIs(t, h.HandleMessage(context.Background(), msg), pnlconsumer.ErrRetryable)
		sender.err = pnlapperror.NewNotFoundErrorByID("devices", 7)
		require.NoError(t, h.HandleMessage(context.Background(), msg))
		before := sender.calls
		require.NoError(t, h.HandleMessage(context.Background(), message(t, "moderation.confirmed", map[string]any{})))
		require.Equal(t, before, sender.calls)
	}
}

func TestMalformedModerationRejectionIsSkipped(t *testing.T) {
	h, _ := newHandler()
	sender := &moderationPushStub{}
	h.WithModeration(sender)
	require.ErrorIs(t, h.HandleMessage(context.Background(), message(t, pnlevents.ModerationRejected, pnlevents.ModerationRejectedPayload{})), pnlconsumer.ErrSkip)
	require.Zero(t, sender.calls)
}
