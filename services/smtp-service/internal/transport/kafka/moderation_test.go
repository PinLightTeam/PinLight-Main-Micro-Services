package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	pnluserclient "github.com/PinLightTeam/pnl-pkg/grpcclients/user"
	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	domain "github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/domain/template"
	templates "github.com/RealTimeMap/RealTimeMap-backend/services/smtp-service/internal/infrastructure/template"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

func TestModerationRejectionQueuesIdempotentEscapedEmail(t *testing.T) {
	for _, entity := range []string{"mark", "comment"} {
		enq := &recordingEnqueuer{}
		users := &stubUsers{byID: map[int64]*pnluserclient.User{7: {Email: "author@example.com", Username: "Author"}}}
		h := newHandlerWithUsers(enq, users)
		event := pnlevents.NewModerationRejected(pnlevents.ModerationRejectedPayload{CaseID: 12, EntityID: 42, EntityType: entity, AuthorID: 7, Verdict: "Причина <script>alert(1)</script>"}, time.Now())
		raw, err := json.Marshal(event)
		require.NoError(t, err)
		msg := kafka.Message{Value: raw}
		require.NoError(t, h.HandleMessage(context.Background(), msg))
		require.NoError(t, h.HandleMessage(context.Background(), msg))
		in := enq.last()
		require.Equal(t, "moderationRejected", in.TemplateID)
		require.Equal(t, "author@example.com", in.ToEmail)
		require.Equal(t, uint64(7), *in.UserID)
		require.Equal(t, "moderation.rejected:12", in.IdempotencyKey)
		require.Equal(t, enq.calls[0].IdempotencyKey, in.IdempotencyKey)
		provider, err := templates.NewProvider()
		require.NoError(t, err)
		out, err := domain.NewRenderer(provider).Render(context.Background(), in.TemplateID, nil, in.Data)
		require.NoError(t, err)
		require.Contains(t, out.HTML, "Причина")
		require.NotContains(t, out.HTML, "<script>")
		require.Contains(t, out.HTML, "&lt;script&gt;")
		users.err = errors.New("auth unavailable")
		require.ErrorIs(t, h.HandleMessage(context.Background(), msg), pnlconsumer.ErrRetryable)
		users.err = pnluserclient.ErrNotFound
		require.ErrorIs(t, h.HandleMessage(context.Background(), msg), pnlconsumer.ErrSkip)
	}
}
