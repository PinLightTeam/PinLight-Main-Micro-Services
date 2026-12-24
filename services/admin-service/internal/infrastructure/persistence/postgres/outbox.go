package postgres

import (
	"context"
	"encoding/json"
	"strconv"

	"gorm.io/gorm"

	pnltxmanager "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	postcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

// PostEvents пишет события постов в outbox. Отправляет их в Kafka
// outbox.Relay отдельно от запроса.
type PostEvents struct {
	db    *gorm.DB
	topic string
}

func NewPostEvents(db *gorm.DB, topic string) postcases.Events {
	return &PostEvents{db: db, topic: topic}
}

func (e *PostEvents) Enqueue(ctx context.Context, eventType string, p *post.Post) error {
	body, err := json.Marshal(pnlevents.NewPostEvent(eventType, toPayload(p)))
	if err != nil {
		return err
	}

	id := strconv.FormatUint(uint64(p.ID), 10)
	// user_id — тот, чьё действие породило событие: автор, а у публикации
	// и расписания — кто их запустил.
	userID := p.Author.ID
	switch {
	case eventType == pnlevents.PostPublished && p.PublishedBy != nil:
		userID = p.PublishedBy.ID
	case p.ScheduledBy != nil:
		userID = p.ScheduledBy.ID
	}

	return pnltxmanager.DBFromCtx(ctx, e.db).Create(&outboxRecord{
		Topic: e.topic,
		// Ключ — id поста: события одного поста попадают в одну партицию
		// и приходят боту по порядку.
		Key:       id,
		EventType: eventType,
		UserID:    strconv.FormatUint(uint64(userID), 10),
		SourceID:  id,
		Payload:   body,
	}).Error
}

func toActor(a *post.Actor) *pnlevents.PostActor {
	if a == nil {
		return nil
	}
	return &pnlevents.PostActor{ID: a.ID, Name: a.Name}
}

func toButtons(rows [][]post.Button) [][]pnlevents.PostButtonPayload {
	out := make([][]pnlevents.PostButtonPayload, 0, len(rows))
	for _, row := range rows {
		r := make([]pnlevents.PostButtonPayload, 0, len(row))
		for _, b := range row {
			r = append(r, pnlevents.PostButtonPayload{Text: b.Text, URL: b.URL})
		}
		out = append(out, r)
	}
	return out
}

func toPayload(p *post.Post) pnlevents.PostPayload {
	attachments := make([]pnlevents.PostAttachmentPayload, 0, len(p.Attachments))
	for _, a := range p.Attachments {
		attachments = append(attachments, pnlevents.PostAttachmentPayload{
			ID:       a.ID,
			Position: a.Position,
			Kind:     string(a.Kind),
			Source:   string(a.Source),
			URL:      a.URL,
			MimeType: a.MimeType,
			FileName: a.FileName,
			Size:     a.Size,
			Width:    a.Width,
			Height:   a.Height,
		})
	}
	return pnlevents.PostPayload{
		PostID:      p.ID,
		Version:     p.Version,
		Status:      string(p.Status),
		Title:       p.Title,
		Text:        p.Rendered(),
		ParseMode:   pnlevents.PostParseMode,
		Buttons:     toButtons(p.Buttons),
		Attachments: attachments,
		Layout:      string(p.Layout.OrGroup()),
		Author:      pnlevents.PostActor{ID: p.Author.ID, Name: p.Author.Name},
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		ScheduledAt: p.ScheduledAt,
		PublishedAt: p.PublishedAt,
		PublishedBy: toActor(p.PublishedBy),
	}
}
