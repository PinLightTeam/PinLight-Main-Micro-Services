package cases

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Status string

const (
	New       Status = "new"
	Pending   Status = "pending"
	Rejected  Status = "rejected"
	Confirmed Status = "confirmed"
)

func (s Status) IsValid() bool {
	switch s {
	case New, Pending, Rejected, Confirmed:
		return true
	default:
		return false
	}
}

type Type string

const (
	System    Type = "system"
	Moderator Type = "moderator"
)

type Model struct {
	gorm.Model
	EntityType          string
	EntityID            uint
	AuthorID            uint
	Snapshot            datatypes.JSON `gorm:"type:jsonb"`
	SourceEventID       *string        `gorm:"uniqueIndex:idx_moderator_cases_source_event_id,where:source_event_id IS NOT NULL" json:"-"`
	Status              Status         `gorm:"default:'new'"`
	Type                Type           `gorm:"default:'system'"`
	ModeratorID         *uint
	Verdict             string `gorm:"type:text"`
	NotificationPending bool   `gorm:"not null;default:false;index:idx_moderation_notification_pending,where:notification_pending = true" json:"-"`
}

func (Model) TableName() string {
	return "moderation_cases"
}
