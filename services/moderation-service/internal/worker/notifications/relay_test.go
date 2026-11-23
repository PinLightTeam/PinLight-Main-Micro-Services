package notifications

import (
	"context"
	"testing"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/kafka/producer"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type storeStub struct{}

func (storeStub) Drain(ctx context.Context, send func(events.ModerationRejectedEvent) error) error {
	return send(events.NewModerationRejected(events.ModerationRejectedPayload{CaseID: 12, AuthorID: 7}, time.Now()))
}

type publisherStub struct{ sent chan string }

func (p publisherStub) Publish(_ context.Context, key string, event any, _ []producer.Header) error {
	p.sent <- key
	return nil
}

func TestRelayPublishesAuthorKeyAndStops(t *testing.T) {
	p := publisherStub{sent: make(chan string, 2)}
	r := NewRelay(storeStub{}, p, zap.NewNop())
	done := make(chan error, 1)
	go func() { done <- r.Run() }()
	select {
	case key := <-p.sent:
		require.Equal(t, "7", key)
	case <-time.After(2 * time.Second):
		t.Fatal("relay did not publish")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	require.NoError(t, r.Shutdown(ctx))
	require.NoError(t, <-done)
}
