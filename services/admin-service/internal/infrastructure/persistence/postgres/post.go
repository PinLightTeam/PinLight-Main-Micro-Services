package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	pnltxmanager "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	postcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

type Posts struct {
	db *gorm.DB
}

func NewPosts(db *gorm.DB) postcases.Repository {
	return &Posts{db: db}
}

func (r *Posts) conn(ctx context.Context) *gorm.DB {
	return pnltxmanager.DBFromCtx(ctx, r.db)
}

func withAttachments(db *gorm.DB) *gorm.DB {
	return db.Order("position")
}

func (r *Posts) List(ctx context.Context, params post.ListParams) (post.Page, error) {
	// Поиск общий для страницы и счётчиков вкладок, статус — только для страницы.
	base := r.conn(ctx).Model(&postRecord{})
	if params.Search != "" {
		like := "%" + escapeLike(params.Search) + "%"
		base = base.Where("title ILIKE ? OR text ILIKE ?", like, like)
	}
	base = base.Session(&gorm.Session{})

	counts, err := r.counts(base)
	if err != nil {
		return post.Page{}, err
	}

	q := base
	if params.Status != "" {
		q = q.Where("status = ?", params.Status)
	}
	// Новая сессия: иначе select count(*) из Count протёк бы в Find.
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return post.Page{}, err
	}

	var records []postRecord
	err = q.Preload("Attachments", withAttachments).
		Order("created_at DESC, id DESC").
		Limit(params.PageSize).
		Offset((params.Page - 1) * params.PageSize).
		Find(&records).Error
	if err != nil {
		return post.Page{}, err
	}

	items := make([]post.Post, 0, len(records))
	for i := range records {
		items = append(items, *toDomain(&records[i]))
	}
	return post.Page{Items: items, Total: total, Page: params.Page, PageSize: params.PageSize, Counts: counts}, nil
}

func (r *Posts) counts(base *gorm.DB) (post.Counts, error) {
	var rows []struct {
		Status string
		N      int64
	}
	if err := base.Select("status, count(*) AS n").Group("status").Scan(&rows).Error; err != nil {
		return post.Counts{}, err
	}

	var c post.Counts
	for _, row := range rows {
		switch post.Status(row.Status) {
		case post.StatusDraft:
			c.Draft = row.N
		case post.StatusScheduled:
			c.Scheduled = row.N
		case post.StatusPublished:
			c.Published = row.N
		}
	}
	return c, nil
}

func (r *Posts) Get(ctx context.Context, id uint) (*post.Post, error) {
	return r.get(r.conn(ctx), id)
}

func (r *Posts) GetForUpdate(ctx context.Context, id uint) (*post.Post, error) {
	return r.get(r.conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}), id)
}

func (r *Posts) get(db *gorm.DB, id uint) (*post.Post, error) {
	var record postRecord
	err := db.Preload("Attachments", withAttachments).First(&record, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, post.ErrNotFound(id)
	}
	if err != nil {
		return nil, err
	}
	return toDomain(&record), nil
}

func (r *Posts) DueForUpdate(ctx context.Context, now time.Time, limit int) ([]post.Post, error) {
	var records []postRecord
	err := r.conn(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Preload("Attachments", withAttachments).
		Where("status = ? AND scheduled_at <= ?", post.StatusScheduled, now).
		Order("scheduled_at, id").
		Limit(limit).
		Find(&records).Error
	if err != nil {
		return nil, err
	}

	out := make([]post.Post, 0, len(records))
	for i := range records {
		out = append(out, *toDomain(&records[i]))
	}
	return out, nil
}

func (r *Posts) Create(ctx context.Context, p *post.Post) error {
	record := toRecord(p)
	if err := r.conn(ctx).Create(record).Error; err != nil {
		return err
	}
	// Id и время присваивает база: возвращаем их в доменный пост, иначе
	// событие ушло бы с нулями.
	*p = *toDomain(record)
	return nil
}

func (r *Posts) Update(ctx context.Context, p *post.Post, replaceAttachments bool) error {
	db := r.conn(ctx)
	scheduledBy, scheduledByName := actorColumns(p.ScheduledBy)
	publishedBy, publishedByName := actorColumns(p.PublishedBy)

	// Карта, а не структура: Updates со структурой пропустил бы нулевые
	// значения, а расписание нужно уметь сбрасывать в NULL.
	res := db.Model(&postRecord{}).Where("id = ?", p.ID).Updates(map[string]any{
		"version":           p.Version,
		"status":            string(p.Status),
		"title":             p.Title,
		"text":              p.Text,
		"layout":            string(p.Layout.OrGroup()),
		"format":            string(p.Format.OrHTML()),
		"buttons":           buttonsColumn(p.Buttons),
		"delivery_status":   string(p.Delivery.Status),
		"delivery_version":  p.Delivery.Version,
		"delivery_error":    p.Delivery.Error,
		"delivery_at":       p.Delivery.At,
		"updated_at":        p.UpdatedAt,
		"scheduled_at":      p.ScheduledAt,
		"scheduled_by":      scheduledBy,
		"scheduled_by_name": scheduledByName,
		"published_at":      p.PublishedAt,
		"published_by":      publishedBy,
		"published_by_name": publishedByName,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return post.ErrNotFound(p.ID)
	}

	if !replaceAttachments {
		return nil
	}
	return r.replaceAttachments(db, p)
}

func (r *Posts) UpdateDelivery(ctx context.Context, id uint, d post.Delivery) error {
	res := r.conn(ctx).Model(&postRecord{}).Where("id = ?", id).Updates(map[string]any{
		"delivery_status":  string(d.Status),
		"delivery_version": d.Version,
		"delivery_error":   d.Error,
		"delivery_at":      d.At,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return post.ErrNotFound(id)
	}
	return nil
}

func (r *Posts) Delete(ctx context.Context, id uint) error {
	res := r.conn(ctx).Delete(&postRecord{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return post.ErrNotFound(id)
	}
	return nil
}

// replaceAttachments приводит вложения в базе к p.Attachments: снятые
// удаляет, оставленным обновляет позицию, новые вставляет.
func (r *Posts) replaceAttachments(db *gorm.DB, p *post.Post) error {
	keep := make([]uint, 0, len(p.Attachments))
	for _, a := range p.Attachments {
		if a.ID != 0 {
			keep = append(keep, a.ID)
		}
	}

	del := db.Where("post_id = ?", p.ID)
	if len(keep) > 0 {
		del = del.Where("id NOT IN ?", keep)
	}
	if err := del.Delete(&attachmentRecord{}).Error; err != nil {
		return err
	}

	for i := range p.Attachments {
		a := &p.Attachments[i]
		if a.ID != 0 {
			err := db.Model(&attachmentRecord{}).Where("id = ?", a.ID).Update("position", a.Position).Error
			if err != nil {
				return err
			}
			continue
		}
		record := toAttachmentRecord(p.ID, *a)
		if err := db.Create(&record).Error; err != nil {
			return err
		}
		a.ID = record.ID
	}
	return nil
}

type buttonJSON struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

func buttonsColumn(rows [][]post.Button) []byte {
	out := make([][]buttonJSON, 0, len(rows))
	for _, row := range rows {
		r := make([]buttonJSON, 0, len(row))
		for _, b := range row {
			r = append(r, buttonJSON(b))
		}
		out = append(out, r)
	}
	data, _ := json.Marshal(out)
	return data
}

// buttonsFrom: битая колонка не должна ронять чтение поста — без кнопок.
func buttonsFrom(data []byte) [][]post.Button {
	var rows [][]buttonJSON
	if len(data) == 0 || json.Unmarshal(data, &rows) != nil {
		return nil
	}
	out := make([][]post.Button, 0, len(rows))
	for _, row := range rows {
		r := make([]post.Button, 0, len(row))
		for _, b := range row {
			r = append(r, post.Button(b))
		}
		out = append(out, r)
	}
	return out
}

func actorColumns(a *post.Actor) (*uint, string) {
	if a == nil {
		return nil, ""
	}
	id := a.ID
	return &id, a.Name
}

func actorFrom(id *uint, name string) *post.Actor {
	if id == nil {
		return nil
	}
	return &post.Actor{ID: *id, Name: name}
}

func toRecord(p *post.Post) *postRecord {
	scheduledBy, scheduledByName := actorColumns(p.ScheduledBy)
	publishedBy, publishedByName := actorColumns(p.PublishedBy)
	record := &postRecord{
		ID:              p.ID,
		Version:         p.Version,
		Status:          string(p.Status),
		Title:           p.Title,
		Text:            p.Text,
		Layout:          string(p.Layout.OrGroup()),
		Format:          string(p.Format.OrHTML()),
		Buttons:         buttonsColumn(p.Buttons),
		DeliveryStatus:  string(p.Delivery.Status),
		DeliveryVersion: p.Delivery.Version,
		DeliveryError:   p.Delivery.Error,
		DeliveryAt:      p.Delivery.At,
		AuthorID:        p.Author.ID,
		AuthorName:      p.Author.Name,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
		ScheduledAt:     p.ScheduledAt,
		ScheduledBy:     scheduledBy,
		ScheduledByName: scheduledByName,
		PublishedAt:     p.PublishedAt,
		PublishedBy:     publishedBy,
		PublishedByName: publishedByName,
	}
	for _, a := range p.Attachments {
		record.Attachments = append(record.Attachments, toAttachmentRecord(p.ID, a))
	}
	return record
}

func toAttachmentRecord(postID uint, a post.Attachment) attachmentRecord {
	source := a.Source
	if source == "" {
		source = post.SourceUpload
	}
	return attachmentRecord{
		ID:         a.ID,
		PostID:     postID,
		Position:   a.Position,
		Kind:       string(a.Kind),
		Source:     string(source),
		URL:        a.URL,
		StorageKey: a.StorageKey,
		MimeType:   a.MimeType,
		FileName:   a.FileName,
		Size:       a.Size,
		Width:      a.Width,
		Height:     a.Height,
	}
}

func toDomain(r *postRecord) *post.Post {
	p := &post.Post{
		ID:      r.ID,
		Version: r.Version,
		Status:  post.Status(r.Status),
		Title:   r.Title,
		Text:    r.Text,
		Layout:  post.Layout(r.Layout).OrGroup(),
		Format:  post.Format(r.Format).OrHTML(),
		Buttons: buttonsFrom(r.Buttons),
		Delivery: post.Delivery{
			Status:  post.DeliveryStatus(r.DeliveryStatus),
			Version: r.DeliveryVersion,
			Error:   r.DeliveryError,
			At:      r.DeliveryAt,
		},
		Author:      post.Actor{ID: r.AuthorID, Name: r.AuthorName},
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
		ScheduledAt: r.ScheduledAt,
		ScheduledBy: actorFrom(r.ScheduledBy, r.ScheduledByName),
		PublishedAt: r.PublishedAt,
		PublishedBy: actorFrom(r.PublishedBy, r.PublishedByName),
		Attachments: make([]post.Attachment, 0, len(r.Attachments)),
	}
	for _, a := range r.Attachments {
		p.Attachments = append(p.Attachments, post.Attachment{
			ID:         a.ID,
			Position:   a.Position,
			Kind:       post.Kind(a.Kind),
			Source:     post.Source(a.Source),
			URL:        a.URL,
			StorageKey: a.StorageKey,
			MimeType:   a.MimeType,
			FileName:   a.FileName,
			Size:       a.Size,
			Width:      a.Width,
			Height:     a.Height,
		})
	}
	return p
}

// escapeLike экранирует спецсимволы LIKE: иначе «100%» в поиске совпало бы
// со всем подряд.
func escapeLike(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r == '%' || r == '_' || r == '\\' {
			out = append(out, '\\')
		}
		out = append(out, r)
	}
	return string(out)
}
