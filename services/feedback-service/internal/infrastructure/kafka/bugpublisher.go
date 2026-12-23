// Package kafka публикует события feedback-service в шину.
package kafka

import (
	"context"
	"errors"
	"strconv"
	"time"

	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	pnlproducer "github.com/PinLightTeam/pnl-pkg/transport/kafka/producer"
	bugcases "github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/app/use_cases/bug"
	"github.com/RealTimeMap/RealTimeMap-backend/services/feedback-service/internal/domain/bug"
	"go.uber.org/zap"
)

type BugPublisher struct {
	producer *pnlproducer.Producer
	logger   *zap.Logger
}

func NewBugPublisher(p *pnlproducer.Producer, logger *zap.Logger) bugcases.EventPublisher {
	return &BugPublisher{producer: p, logger: logger}
}

// PublishBugConfirmed сообщает, что баг из отчёта пользователя подтверждён.
//
// user_id и source_id дублируются в headers: gamification-service берёт
// мету из тела и откатывается на заголовки, если тело её не несёт.
func (p *BugPublisher) PublishBugConfirmed(ctx context.Context, b *bug.Model) error {
	if b.UserID == nil {
		return errors.New("bug has no author to credit")
	}

	payload := pnlevents.BugPayload{
		BugID:  b.ID,
		UserID: *b.UserID,
		Tag:    string(b.Tag),
	}
	meta := pnlproducer.EventMeta{
		EventType: pnlevents.BugConfirmed,
		UserID:    strconv.FormatUint(uint64(*b.UserID), 10),
		SourceID:  strconv.FormatUint(uint64(b.ID), 10),
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if err := p.producer.PublishWithMeta(ctx, meta, pnlevents.NewBugConfirmed(payload)); err != nil {
		p.logger.Error("failed to publish bug event",
			zap.String("event_type", pnlevents.BugConfirmed),
			zap.Uint("bug_id", b.ID),
			zap.Error(err),
		)
		return err
	}

	p.logger.Debug("published bug event",
		zap.String("event_type", pnlevents.BugConfirmed),
		zap.Uint("bug_id", b.ID),
	)
	return nil
}

// PublishBugCreated сообщает о новом отчёте. Анонимный отчёт тоже
// публикуется: разработчикам он нужен независимо от автора.
func (p *BugPublisher) PublishBugCreated(ctx context.Context, b *bug.Model) error {
	payload := pnlevents.BugCreatedPayload{
		BugID:      b.ID,
		UserID:     b.UserID,
		Title:      b.Title,
		Desc:       b.Desc,
		Tag:        string(b.Tag),
		Platform:   b.Device.Platform,
		OS:         b.Device.OS,
		Resolution: b.Device.Resolution,
		Build:      b.App.Build,
		CreatedAt:  b.CreatedAt,
	}
	meta := pnlproducer.EventMeta{
		EventType: pnlevents.BugCreated,
		SourceID:  strconv.FormatUint(uint64(b.ID), 10),
		Timestamp: time.Now().Format(time.RFC3339),
	}

	if err := p.producer.PublishWithMeta(ctx, meta, pnlevents.NewBugCreated(payload)); err != nil {
		p.logger.Error("failed to publish bug event",
			zap.String("event_type", pnlevents.BugCreated),
			zap.Uint("bug_id", b.ID),
			zap.Error(err),
		)
		return err
	}
	return nil
}

func (p *BugPublisher) Close() error {
	return p.producer.Close()
}
