package notifications

import (
	"context"
	"fmt"
	"time"

	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	pnlproducer "github.com/PinLightTeam/pnl-pkg/transport/kafka/producer"
	"go.uber.org/zap"
)

type Store interface {
	Drain(context.Context, func(pnlevents.ModerationRejectedEvent) error) error
}
type Publisher interface {
	Publish(context.Context, string, any, []pnlproducer.Header) error
}

type Relay struct {
	store     Store
	publisher Publisher
	logger    *zap.Logger
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
}

func NewRelay(store Store, publisher Publisher, logger *zap.Logger) *Relay {
	ctx, cancel := context.WithCancel(context.Background())
	return &Relay{store: store, publisher: publisher, logger: logger, ctx: ctx, cancel: cancel, done: make(chan struct{})}
}

func (r *Relay) Run() error {
	defer close(r.done)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := r.store.Drain(r.ctx, func(event pnlevents.ModerationRejectedEvent) error {
			ctx, cancel := context.WithTimeout(r.ctx, 5*time.Second)
			defer cancel()
			return r.publisher.Publish(ctx, fmt.Sprint(event.Payload.AuthorID), event, nil)
		}); err != nil && r.ctx.Err() == nil {
			r.logger.Warn("failed to publish moderation notifications; will retry", zap.Error(err))
		}
		select {
		case <-r.ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (r *Relay) Shutdown(ctx context.Context) error {
	r.cancel()
	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
