package post

import (
	"context"
	"slices"
	"time"

	"go.uber.org/zap"

	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

// Файлы заливаются до транзакции: держать блокировку строки, пока идёт
// загрузка в S3, значило бы стопорить чужие правки на секунды. Если
// транзакция потом откатится, объекты останутся в бакете без ссылок —
// хранилище content-addressed и удалений не делает, так что это норма.

type CreateHandler struct {
	repo     Repository
	events   Events
	tx       TxManager
	uploader uploader
	logger   *zap.Logger
}

func NewCreateHandler(repo Repository, ev Events, tx TxManager, files FileStorage, logger *zap.Logger) *CreateHandler {
	return &CreateHandler{repo: repo, events: ev, tx: tx, uploader: uploader{storage: files}, logger: logger}
}

func (h *CreateHandler) Handle(ctx context.Context, params post.CreateParams) (*post.Post, error) {
	links, err := linkAttachments(params.URLs)
	if err != nil {
		return nil, err
	}
	// Проверка до загрузки: незачем лить файлы ради поста, который всё
	// равно не пройдёт по лимитам.
	probe, err := mergeAttachments(nil, params.Order, placeholders(len(params.Files)), links)
	if err != nil {
		return nil, err
	}
	layout := params.Layout
	if layout == "" {
		layout = post.LayoutGroup
	}
	format := params.Format.OrHTML()
	draft := &post.Post{
		Title: params.Title, Text: params.Text, Format: format, Buttons: params.Buttons,
		Attachments: probe, Layout: layout,
	}
	if err := draft.Validate(); err != nil {
		return nil, err
	}

	uploaded, err := h.uploader.uploadAll(ctx, params.Files)
	if err != nil {
		return nil, err
	}
	attachments, err := mergeAttachments(nil, params.Order, uploaded, links)
	if err != nil {
		return nil, err
	}

	p := &post.Post{
		Version:     1,
		Status:      post.StatusDraft,
		Title:       params.Title,
		Text:        params.Text,
		Format:      format,
		Buttons:     params.Buttons,
		Attachments: attachments,
		Layout:      layout,
		Author:      params.Author,
	}

	err = h.tx.WithTx(ctx, func(ctx context.Context) error {
		if err := h.repo.Create(ctx, p); err != nil {
			return err
		}
		return h.events.Enqueue(ctx, pnlevents.PostCreated, p)
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

type UpdateHandler struct {
	repo     Repository
	events   Events
	tx       TxManager
	uploader uploader
	logger   *zap.Logger
}

func NewUpdateHandler(repo Repository, ev Events, tx TxManager, files FileStorage, logger *zap.Logger) *UpdateHandler {
	return &UpdateHandler{repo: repo, events: ev, tx: tx, uploader: uploader{storage: files}, logger: logger}
}

func (h *UpdateHandler) Handle(ctx context.Context, params post.UpdateParams) (*post.Post, error) {
	links, err := linkAttachments(params.URLs)
	if err != nil {
		return nil, err
	}

	current, err := h.repo.Get(ctx, params.ID)
	if err != nil {
		return nil, err
	}
	// Пробный прогон на копии с заглушками вместо новых файлов.
	probe := *current
	if _, err := applyUpdate(&probe, params, placeholders(len(params.Files)), links); err != nil {
		return nil, err
	}

	uploaded, err := h.uploader.uploadAll(ctx, params.Files)
	if err != nil {
		return nil, err
	}

	var result *post.Post
	err = h.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := h.repo.GetForUpdate(ctx, params.ID)
		if err != nil {
			return err
		}
		// Повторно уже под блокировкой: пост мог измениться после проверки.
		changed, err := applyUpdate(p, params, uploaded, links)
		if err != nil {
			return err
		}
		if !changed.any() {
			result = p
			return nil
		}

		p.Version++
		if p.Status == post.StatusPublished {
			p.AwaitDelivery()
		}
		p.UpdatedAt = time.Now().UTC()
		if err := h.repo.Update(ctx, p, changed.attachments); err != nil {
			return err
		}
		result = p
		return h.events.Enqueue(ctx, pnlevents.PostUpdated, p)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type changes struct {
	content     bool
	attachments bool
}

func (c changes) any() bool { return c.content || c.attachments }

// applyUpdate применяет правку к посту и сообщает, что именно поменялось.
func applyUpdate(p *post.Post, params post.UpdateParams, files, links []post.Attachment) (changes, error) {
	var c changes
	if err := checkVersion(params.Version, p.Version); err != nil {
		return c, err
	}

	if params.Title != nil && *params.Title != p.Title {
		p.Title = *params.Title
		c.content = true
	}
	if params.Text != nil && *params.Text != p.Text {
		p.Text = *params.Text
		c.content = true
	}

	if params.Format != nil && *params.Format != p.Format.OrHTML() {
		p.Format = *params.Format
		c.content = true
	}
	if params.Buttons != nil && !sameButtons(*params.Buttons, p.Buttons) {
		p.Buttons = *params.Buttons
		c.content = true
	}

	if params.Layout != nil && *params.Layout != p.Layout {
		if p.Status == post.StatusPublished {
			return c, post.ErrLayoutLocked()
		}
		p.Layout = *params.Layout
		c.content = true
	}

	if params.ReplaceAttachments {
		next, err := mergeAttachments(p.Attachments, params.Order, files, links)
		if err != nil {
			return c, err
		}
		if !sameAttachments(p.Attachments, next) {
			if p.Status == post.StatusPublished {
				return c, post.ErrAttachmentsLocked()
			}
			p.Attachments = next
			c.attachments = true
		}
	}

	return c, p.Validate()
}

func sameButtons(a, b [][]post.Button) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !slices.Equal(a[i], b[i]) {
			return false
		}
	}
	return true
}

type PublishHandler struct {
	repo   Repository
	events Events
	tx     TxManager
	logger *zap.Logger
}

func NewPublishHandler(repo Repository, ev Events, tx TxManager, logger *zap.Logger) *PublishHandler {
	return &PublishHandler{repo: repo, events: ev, tx: tx, logger: logger}
}

// Handle отдаёт пост боту сейчас или ставит в расписание. Сам пост в канал
// отсюда не уходит: бот выкладывает его, прочитав post.published.
func (h *PublishHandler) Handle(ctx context.Context, params post.PublishParams) (*post.Post, error) {
	var result *post.Post
	err := h.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := h.repo.GetForUpdate(ctx, params.ID)
		if err != nil {
			return err
		}
		if err := checkVersion(params.Version, p.Version); err != nil {
			return err
		}

		now := time.Now().UTC()
		eventType := pnlevents.PostPublished
		if params.ScheduledAt != nil {
			// Расписание — правка поста, а не публикация: боту знать о нём
			// незачем, post.published придёт, когда подойдёт время.
			eventType = pnlevents.PostUpdated
			err = p.Schedule(params.By, params.ScheduledAt.UTC(), now)
		} else {
			err = p.Publish(params.By, now)
		}
		if err != nil {
			return err
		}

		p.UpdatedAt = now
		if err := h.repo.Update(ctx, p, false); err != nil {
			return err
		}
		result = p
		return h.events.Enqueue(ctx, eventType, p)
	})
	if err != nil {
		return nil, err
	}

	h.logger.Info("post sent to publication",
		zap.Uint("post_id", result.ID),
		zap.String("status", string(result.Status)),
		zap.Uint("by", params.By.ID),
	)
	return result, nil
}

type UnscheduleHandler struct {
	repo   Repository
	events Events
	tx     TxManager
}

func NewUnscheduleHandler(repo Repository, ev Events, tx TxManager) *UnscheduleHandler {
	return &UnscheduleHandler{repo: repo, events: ev, tx: tx}
}

// Handle возвращает запланированный пост в черновики.
func (h *UnscheduleHandler) Handle(ctx context.Context, params post.VersionedParams) (*post.Post, error) {
	var result *post.Post
	err := h.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := h.repo.GetForUpdate(ctx, params.ID)
		if err != nil {
			return err
		}
		if err := checkVersion(params.Version, p.Version); err != nil {
			return err
		}
		if err := p.Unschedule(); err != nil {
			return err
		}
		p.UpdatedAt = time.Now().UTC()
		if err := h.repo.Update(ctx, p, false); err != nil {
			return err
		}
		result = p
		return h.events.Enqueue(ctx, pnlevents.PostUpdated, p)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

type DeleteHandler struct {
	repo   Repository
	events Events
	tx     TxManager
	logger *zap.Logger
}

func NewDeleteHandler(repo Repository, ev Events, tx TxManager, logger *zap.Logger) *DeleteHandler {
	return &DeleteHandler{repo: repo, events: ev, tx: tx, logger: logger}
}

// Handle удаляет черновик или запланированный пост. Бот получает
// post.deleted: черновики он видел по post.created.
func (h *DeleteHandler) Handle(ctx context.Context, params post.VersionedParams) error {
	return h.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := h.repo.GetForUpdate(ctx, params.ID)
		if err != nil {
			return err
		}
		if err := checkVersion(params.Version, p.Version); err != nil {
			return err
		}
		if err := p.CanDelete(); err != nil {
			return err
		}
		if err := h.repo.Delete(ctx, p.ID); err != nil {
			return err
		}
		// Версия растёт и у удаления: снимок с ним не должен проиграть
		// по версии последней правке, если события придут не по порядку.
		p.Version++
		p.UpdatedAt = time.Now().UTC()
		return h.events.Enqueue(ctx, pnlevents.PostDeleted, p)
	})
}

// DueBatch — сколько постов публикуется за один проход планировщика.
const DueBatch = 20

type PublishDueHandler struct {
	repo   Repository
	events Events
	tx     TxManager
	logger *zap.Logger
}

func NewPublishDueHandler(repo Repository, ev Events, tx TxManager, logger *zap.Logger) *PublishDueHandler {
	return &PublishDueHandler{repo: repo, events: ev, tx: tx, logger: logger}
}

// Handle публикует запланированные посты, чьё время пришло, и
// возвращает, сколько обработано.
//
// Пост, который больше не проходит проверки, возвращается в черновики:
// иначе планировщик спотыкался бы о него каждый проход.
func (h *PublishDueHandler) Handle(ctx context.Context) (int, error) {
	done := 0
	err := h.tx.WithTx(ctx, func(ctx context.Context) error {
		now := time.Now().UTC()
		due, err := h.repo.DueForUpdate(ctx, now, DueBatch)
		if err != nil {
			return err
		}

		for i := range due {
			p := &due[i]
			by := post.Actor{}
			if p.ScheduledBy != nil {
				by = *p.ScheduledBy
			}

			eventType := pnlevents.PostPublished
			if err := p.Publish(by, now); err != nil {
				h.logger.Warn("scheduled post rejected, back to drafts",
					zap.Uint("post_id", p.ID), zap.Error(err))
				if err := p.Unschedule(); err != nil {
					return err
				}
				eventType = pnlevents.PostUpdated
			}

			p.UpdatedAt = now
			if err := h.repo.Update(ctx, p, false); err != nil {
				return err
			}
			if err := h.events.Enqueue(ctx, eventType, p); err != nil {
				return err
			}
			done++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return done, nil
}

// checkVersion: 0 — клиент версию не прислал, проверка не нужна.
func checkVersion(expected, actual uint) error {
	if expected != 0 && expected != actual {
		return post.ErrVersionConflict(expected, actual)
	}
	return nil
}
