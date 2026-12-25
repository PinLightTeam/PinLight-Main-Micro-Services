// Package outbox переносит события из таблицы outbox_events в Kafka.
//
// Пост и событие о нём пишутся одной транзакцией, а в шину событие уходит
// отсюда, в фоне. Так сбой брокера не теряет post.published: событие ждёт
// в базе и уйдёт, когда Kafka вернётся. Цена — at-least-once: после сбоя
// между отправкой и отметкой событие уйдёт повторно, бот отсеивает дубли
// по id конверта и version.
package outbox

import (
	"context"
	"encoding/json"
	"time"

	"go.uber.org/zap"

	pnlproducer "github.com/PinLightTeam/pnl-pkg/transport/kafka/producer"
)

type Message struct {
	Topic     string
	Key       string
	EventType string
	UserID    string
	SourceID  string
	Payload   []byte
	CreatedAt time.Time
}

type Store interface {
	// Drain отдаёт send до limit неотправленных событий по порядку и
	// отмечает отправленными те, что прошли. Первая ошибка send
	// останавливает пачку: следующее событие поста не должно обогнать
	// предыдущее.
	Drain(ctx context.Context, limit int, send func(Message) error) (int, error)
	// Cleanup удаляет отправленные события старше before.
	Cleanup(ctx context.Context, before time.Time) error
}

const (
	pollInterval    = time.Second
	batchSize       = 100
	retention       = 7 * 24 * time.Hour
	cleanupInterval = time.Hour
	sendTimeout     = 10 * time.Second
)

type Relay struct {
	store    Store
	producer *pnlproducer.Producer
	logger   *zap.Logger

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

func NewRelay(store Store, p *pnlproducer.Producer, logger *zap.Logger) *Relay {
	ctx, cancel := context.WithCancel(context.Background())
	return &Relay{store: store, producer: p, logger: logger, ctx: ctx, cancel: cancel, done: make(chan struct{})}
}

func (r *Relay) Run() error {
	defer close(r.done)
	r.logger.Info("outbox relay started")

	poll := time.NewTicker(pollInterval)
	defer poll.Stop()
	cleanup := time.NewTicker(cleanupInterval)
	defer cleanup.Stop()

	for {
		select {
		case <-r.ctx.Done():
			r.logger.Info("outbox relay stopped")
			return nil
		case <-poll.C:
			r.drain()
		case <-cleanup.C:
			if err := r.store.Cleanup(r.ctx, time.Now().Add(-retention)); err != nil {
				r.logger.Warn("outbox cleanup failed", zap.Error(err))
			}
		}
	}
}

// drain выгребает очередь целиком, а не по одной пачке за тик: после
// простоя брокера накопленное уходит сразу.
func (r *Relay) drain() {
	for r.ctx.Err() == nil {
		n, err := r.store.Drain(r.ctx, batchSize, r.send)
		if err != nil {
			r.logger.Warn("outbox drain stopped", zap.Int("sent", n), zap.Error(err))
			return
		}
		if n < batchSize {
			return
		}
	}
}

func (r *Relay) send(m Message) error {
	ctx, cancel := context.WithTimeout(r.ctx, sendTimeout)
	defer cancel()

	meta := pnlproducer.EventMeta{
		EventType: m.EventType,
		UserID:    m.UserID,
		SourceID:  m.SourceID,
		Timestamp: m.CreatedAt.UTC().Format(time.RFC3339),
	}
	return r.producer.PublishTo(ctx, m.Topic, m.Key, json.RawMessage(m.Payload), meta.ToHeaders())
}

func (r *Relay) Shutdown(ctx context.Context) error {
	r.cancel()
	select {
	case <-r.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	return r.producer.Close()
}
