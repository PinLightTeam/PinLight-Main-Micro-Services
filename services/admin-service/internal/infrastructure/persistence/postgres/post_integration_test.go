package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	pnldbtest "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnltxmanager "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/outbox"
)

// Интеграционный тест постов и outbox на настоящем Postgres.
//
//	go test ./services/admin-service/... -run Integration -v

func TestIntegrationPostLifecycle(t *testing.T) {
	db := pnldbtest.Open(t, "rtm_admin")
	require.NoError(t, Migrate(db))
	ctx := context.Background()

	repo := NewPosts(db)
	ev := NewPostEvents(db, "admin-service.events.test")
	tx := pnltxmanager.NewTxManager(db)

	p := &post.Post{
		Version: 1, Status: post.StatusDraft, Title: "integration-" + t.Name(), Text: "текст", Author: post.Actor{ID: 7, Name: "admin1"},
		Attachments: []post.Attachment{
			{Position: 0, Kind: post.KindPhoto, URL: "u1", StorageKey: "k1", MimeType: "image/jpeg", Size: 1},
			{Position: 1, Kind: post.KindVideo, URL: "u2", StorageKey: "k2", MimeType: "video/mp4", Size: 2},
		},
	}
	require.NoError(t, tx.WithTx(ctx, func(ctx context.Context) error {
		if err := repo.Create(ctx, p); err != nil {
			return err
		}
		return ev.Enqueue(ctx, pnlevents.PostCreated, p)
	}))
	t.Cleanup(func() {
		db.Where("id = ?", p.ID).Delete(&postRecord{})
		db.Where("source_id = ?", strconv.FormatUint(uint64(p.ID), 10)).Delete(&outboxRecord{})
	})
	require.NotZero(t, p.ID)
	require.NotZero(t, p.Attachments[0].ID)
	assert.False(t, p.CreatedAt.IsZero())

	// Замена: второе вложение первым, первое снято, новое в конец.
	first, second := p.Attachments[0], p.Attachments[1]
	second.Position = 0
	p.Attachments = []post.Attachment{second, {Position: 1, Kind: post.KindPhoto, URL: "u3", StorageKey: "k3", MimeType: "image/png", Size: 3}}
	p.Version++
	p.UpdatedAt = time.Now().UTC()
	require.NoError(t, tx.WithTx(ctx, func(ctx context.Context) error {
		if _, err := repo.GetForUpdate(ctx, p.ID); err != nil {
			return err
		}
		return repo.Update(ctx, p, true)
	}))

	got, err := repo.Get(ctx, p.ID)
	require.NoError(t, err)
	require.Len(t, got.Attachments, 2)
	assert.Equal(t, second.ID, got.Attachments[0].ID)
	assert.Equal(t, "u3", got.Attachments[1].URL)
	assert.Equal(t, uint(2), got.Version)
	for _, a := range got.Attachments {
		assert.NotEqual(t, first.ID, a.ID, "снятое вложение удалено")
	}

	// Расписание: время в прошлом делает пост «созревшим» для планировщика.
	now := time.Now().UTC()
	require.NoError(t, got.Schedule(post.Actor{ID: 9, Name: "planner"}, now.Add(time.Minute), now))
	require.NoError(t, repo.Update(ctx, got, false))
	due, err := repo.DueForUpdate(ctx, now.Add(2*time.Minute), 100)
	require.NoError(t, err)
	assert.Contains(t, postIDs(due), p.ID)

	require.NoError(t, got.Publish(*got.ScheduledBy, now))
	require.NoError(t, repo.Update(ctx, got, false))
	published, err := repo.Get(ctx, p.ID)
	require.NoError(t, err)
	assert.Equal(t, post.StatusPublished, published.Status)
	assert.Equal(t, post.Actor{ID: 9, Name: "planner"}, *published.PublishedBy)
	assert.Nil(t, published.ScheduledAt)

	page, err := repo.List(ctx, post.ListParams{Page: 1, PageSize: 10, Status: post.StatusPublished, Search: "integration-" + t.Name()})
	require.NoError(t, err)
	assert.EqualValues(t, 1, page.Total)
	assert.EqualValues(t, 1, page.Counts.Published)
	require.Len(t, page.Items, 1)
	assert.Len(t, page.Items[0].Attachments, 2)

	_, err = repo.Get(ctx, 0)
	assert.Error(t, err)

	// Событие в outbox — полный снимок поста.
	var rec outboxRecord
	require.NoError(t, db.Where("source_id = ? AND event_type = ?", strconv.FormatUint(uint64(p.ID), 10), pnlevents.PostCreated).First(&rec).Error)
	var body pnlevents.PostEvent
	require.NoError(t, json.Unmarshal(rec.Payload, &body))
	assert.Equal(t, pnlevents.PostCreated, body.Type)
	assert.Equal(t, p.ID, body.Payload.PostID)
	assert.Len(t, body.Payload.Attachments, 2)

	drainOwn(t, db, rec.ID)
}

func postIDs(items []post.Post) []uint {
	out := make([]uint, 0, len(items))
	for _, p := range items {
		out = append(out, p.ID)
	}
	return out
}

// drainOwn проверяет релей на своём событии. Чужие неотправленные события
// в базе разработчика трогать нельзя — тогда проверка пропускается.
func drainOwn(t *testing.T, gdb *gorm.DB, id uint64) {
	var foreign int64
	require.NoError(t, gdb.Model(&outboxRecord{}).Where("sent_at IS NULL AND id <> ?", id).Count(&foreign).Error)
	if foreign > 0 {
		t.Logf("skip drain: %d foreign unsent events", foreign)
		return
	}

	store := NewOutboxStore(gdb)
	ctx := context.Background()

	_, err := store.Drain(ctx, 10, func(outbox.Message) error { return errors.New("broker down") })
	assert.Error(t, err)

	var sent []string
	n, err := store.Drain(ctx, 10, func(m outbox.Message) error {
		sent = append(sent, m.EventType)
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	assert.Equal(t, []string{pnlevents.PostCreated}, sent)

	n, err = store.Drain(ctx, 10, func(outbox.Message) error { return nil })
	require.NoError(t, err)
	assert.Zero(t, n, "отправленное не уходит повторно")
}
