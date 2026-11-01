// Package scheduler публикует запланированные посты, когда подходит время.
//
// Расписание держит admin-service, а не бот: так бот получает обычный
// post.published и ничего не знает о времени, а перенос и отмена — это
// правка в одной базе, без согласования с ботом.
package scheduler

import (
	"context"
	"time"

	"go.uber.org/zap"
)

// interval — точность расписания: пост выйдет не позже чем через столько
// после назначенного времени.
const interval = 15 * time.Second

// Publisher — один проход: публикует пачку созревших постов и
// возвращает, сколько обработано.
type Publisher interface {
	Handle(ctx context.Context) (int, error)
}

type Scheduler struct {
	publisher Publisher
	batch     int
	logger    *zap.Logger

	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

// New — batch должен совпадать с размером пачки Publisher: по нему
// понятно, что очередь не выбрана до конца.
func New(publisher Publisher, batch int, logger *zap.Logger) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())
	return &Scheduler{publisher: publisher, batch: batch, logger: logger, ctx: ctx, cancel: cancel, done: make(chan struct{})}
}

func (s *Scheduler) Run() error {
	defer close(s.done)
	s.logger.Info("post scheduler started", zap.Duration("interval", interval))

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			s.logger.Info("post scheduler stopped")
			return nil
		case <-ticker.C:
			s.tick()
		}
	}
}

// tick выбирает очередь целиком: после простоя сервиса накопившиеся
// посты выходят сразу, а не по пачке за тик.
func (s *Scheduler) tick() {
	for s.ctx.Err() == nil {
		n, err := s.publisher.Handle(s.ctx)
		if err != nil {
			s.logger.Warn("scheduled publishing failed", zap.Error(err))
			return
		}
		if n > 0 {
			s.logger.Info("scheduled posts processed", zap.Int("count", n))
		}
		if n < s.batch {
			return
		}
	}
}

func (s *Scheduler) Shutdown(ctx context.Context) error {
	s.cancel()
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
