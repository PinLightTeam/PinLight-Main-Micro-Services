package participation

import (
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

type Status string

const (
	StatusOpen   Status = "open"
	StatusClosed Status = "closed"
)

func (s Status) Valid() bool {
	switch s {
	case StatusOpen, StatusClosed:
		return true
	}
	return false
}

// Participation — набор участников при публичной метке. MarkID одновременно
// первичный и внешний ключ: у метки может быть только один набор.
// Заполненность вычисляется по подтверждённым участникам, а не хранится статусом.
type Participation struct {
	MarkID           uint `gorm:"primaryKey;autoIncrement:false"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Capacity         uint      `gorm:"not null;check:chk_mark_participations_capacity,capacity > 0"`
	MeetingAt        time.Time `gorm:"not null"`
	RequiresApproval bool      `gorm:"not null;default:false"`
	Status           Status    `gorm:"not null;size:16;default:'open';check:chk_mark_participations_status,status IN ('open','closed')"`

	// Срок показа, автор и модерация принадлежат Mark и здесь не дублируются.
	Mark         mark.Mark     `gorm:"foreignKey:MarkID;references:ID;constraint:OnDelete:CASCADE" json:"-"`
	Participants []Participant `gorm:"foreignKey:MarkID;references:MarkID;constraint:OnDelete:CASCADE" json:"-"`
}

func (Participation) TableName() string {
	return "mark_participations"
}

type ParticipantStatus string

const (
	ParticipantPending   ParticipantStatus = "pending"
	ParticipantConfirmed ParticipantStatus = "confirmed"
	ParticipantRejected  ParticipantStatus = "rejected"
	ParticipantCancelled ParticipantStatus = "cancelled"
)

func (s ParticipantStatus) Valid() bool {
	switch s {
	case ParticipantPending, ParticipantConfirmed, ParticipantRejected, ParticipantCancelled:
		return true
	}
	return false
}

// Participant сохраняется при отмене: повторная запись меняет ту же строку.
// UserID принадлежит auth-сервису, поэтому локального внешнего ключа на него нет.
// Статус задаётся явно: автоматическое подтверждение зависит от настроек набора.
type Participant struct {
	MarkID    uint              `gorm:"primaryKey;autoIncrement:false;index:idx_mark_participants_status,priority:1"`
	UserID    uint              `gorm:"primaryKey;autoIncrement:false;index:idx_mark_participants_user;check:chk_mark_participants_user,user_id > 0"`
	Status    ParticipantStatus `gorm:"not null;size:16;index:idx_mark_participants_status,priority:2;check:chk_mark_participants_status,status IN ('pending','confirmed','rejected','cancelled')"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Participant) TableName() string {
	return "mark_participants"
}
