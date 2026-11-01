// Package postgres — собственные данные admin-service в базе rtm_admin.
package postgres

import (
	"time"

	"gorm.io/gorm"
)

type postRecord struct {
	ID      uint   `gorm:"primaryKey"`
	Version uint   `gorm:"not null;default:1"`
	Status  string `gorm:"size:16;not null;index"`
	Title   string `gorm:"size:255;not null;default:''"`
	Text    string `gorm:"type:text;not null;default:''"`
	Layout  string `gorm:"size:16;not null;default:'group'"`
	Format  string `gorm:"size:16;not null;default:'html'"`
	// Buttons — ряды кнопок [[{text, url}]].
	Buttons []byte `gorm:"type:jsonb;not null;default:'[]'"`

	DeliveryStatus  string `gorm:"size:16;not null;default:''"`
	DeliveryVersion uint   `gorm:"not null;default:0"`
	DeliveryError   string `gorm:"type:text;not null;default:''"`
	DeliveryAt      *time.Time

	AuthorID   uint   `gorm:"not null"`
	AuthorName string `gorm:"size:128;not null;default:''"`

	CreatedAt time.Time `gorm:"not null;index"`
	UpdatedAt time.Time `gorm:"not null"`

	// Частичный индекс: планировщик ищет только запланированные.
	ScheduledAt     *time.Time `gorm:"index:idx_posts_scheduled,where:status = 'scheduled'"`
	ScheduledBy     *uint
	ScheduledByName string `gorm:"size:128;not null;default:''"`

	PublishedAt     *time.Time
	PublishedBy     *uint
	PublishedByName string `gorm:"size:128;not null;default:''"`

	Attachments []attachmentRecord `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE"`
}

func (postRecord) TableName() string { return "posts" }

type attachmentRecord struct {
	ID       uint   `gorm:"primaryKey"`
	PostID   uint   `gorm:"not null;index"`
	Position uint   `gorm:"not null"`
	Kind     string `gorm:"size:16;not null"`
	Source   string `gorm:"size:16;not null;default:'upload'"`
	URL      string `gorm:"type:text;not null"`
	// Пустой у ссылок: файла в нашем бакете нет.
	StorageKey string `gorm:"size:255;not null;default:''"`
	MimeType   string `gorm:"size:64;not null;default:''"`
	FileName   string `gorm:"size:255"`
	Size       int64  `gorm:"not null;default:0"`
	Width      int
	Height     int
	CreatedAt  time.Time
}

func (attachmentRecord) TableName() string { return "post_attachments" }

// outboxRecord — событие, ждущее отправки в Kafka. Payload — готовое тело
// сообщения: релей шлёт его как есть, не зная типов событий.
type outboxRecord struct {
	ID        uint64 `gorm:"primaryKey"`
	Topic     string `gorm:"size:255;not null"`
	Key       string `gorm:"size:255;not null"`
	EventType string `gorm:"size:64;not null"`
	UserID    string `gorm:"size:64"`
	SourceID  string `gorm:"size:64"`
	Payload   []byte `gorm:"type:jsonb;not null"`
	CreatedAt time.Time
	// Частичный индекс: релей ищет только неотправленные.
	SentAt *time.Time `gorm:"index:idx_outbox_unsent,where:sent_at IS NULL"`
}

func (outboxRecord) TableName() string { return "outbox_events" }

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&postRecord{}, &attachmentRecord{}, &outboxRecord{}, &integrationRecord{})
}
