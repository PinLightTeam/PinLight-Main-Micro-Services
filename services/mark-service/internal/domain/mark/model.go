package mark

import (
	"math"
	"time"

	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
)

var AllowedDuration = []int{12, 24, 36, 48}

const (
	ended      string = "Ended"
	active     string = "Active"
	notStarted string = "Not Started"
)

type MarkType string

const (
	MarkTypeTemporary MarkType = "temporary" // Временная метка - метка которая создается без времени окончания пользователя
	MarkTypeUser      MarkType = "user"
)

type UserProfile struct {
	ID       uint
	Username string
	Tag      string
	Avatar   string
}

type Mark struct {
	gorm.Model
	MarkName       string
	UserID         uint
	UserName       string `gorm:"not null"`
	CategoryID     uint
	Category       category.Category
	AdditionalInfo *string
	Kind           Kind `gorm:"not null;size:24;default:'place';index:idx_marks_kind;check:chk_marks_kind,kind IN ('place','participation')"`

	// Временные промежутки
	StartAt time.Time `gorm:"index:idx_marks_time,priority:1,where:NOT is_ended"`
	EndAt   time.Time `gorm:"index:idx_marks_time,priority:2"`

	// Флаги для быстрой провреки
	IsTemp  bool `gorm:"default:false"`
	IsEnded bool `gorm:"default:false"`
	// IsHidden — метку снял модератор. Отдельно от IsEnded: та гаснет
	// сама по сроку показа, а эта убрана с карты решением администрации,
	// и вернуть её обратно может только администрация.
	IsHidden bool `gorm:"default:false;index"`

	// Гео данные
	Geom    pnltypes.Point  `gorm:"type:geometry(POINT,4326);not null"`
	Geohash string          `gorm:"not null"`
	Photos  pnltypes.Photos `gorm:"type:jsonb"`

	// Метрики
	SharedCount int64 `gorm:"default:0"`
	LikesCount  int64 `gorm:"-"`
	IsLiked     bool  `gorm:"-"`

	Owner *UserProfile `gorm:"-" json:"-"`
}

func (m *Mark) BeforeCreate(_ *gorm.DB) (err error) {
	// m.EndAt = m.StartAt.Add(time.Duration(m.Duration) * time.Hour)
	return
}

func (m *Mark) ProgressPercent() float64 {
	now := time.Now()
	if now.Before(m.StartAt) {
		return 0.0
	}

	if now.After(m.EndAt) {
		return 100.0
	}

	totalDuration := m.EndAt.Sub(m.StartAt).Seconds()
	passedDuration := now.Sub(m.StartAt).Seconds()

	if totalDuration <= 0 {
		return 100.0
	}

	return math.Round((passedDuration/totalDuration)*10000) / 100
}

func (m *Mark) DaysLeft() int {
	now := time.Now().UTC()
	start := m.StartAt.UTC()
	end := m.EndAt.UTC()

	if now.Before(start) {
		return int(end.Sub(start).Hours() / 24) // Сколько всего дней
	}
	if now.After(end) {
		return 0
	}

	diff := end.Sub(now) // Осталось от текущего момента
	return int(diff.Hours() / 24)
}

func (m *Mark) DaysSinceStart() int {
	now := time.Now().UTC()
	start := m.StartAt.UTC()
	end := m.EndAt.UTC()

	if now.Before(start) {
		return 0
	}
	if now.After(end) {
		// Если закончилось
		return int(end.Sub(start).Hours() / 24)
	}

	diff := now.Sub(start)
	return int(diff.Hours() / 24)
}

func (m *Mark) Status() string {
	now := time.Now()

	if m.IsEndedAt(now) {
		return ended
	}
	if now.Before(m.StartAt) {
		return notStarted
	}
	return active
}

// IsEndedAt отвечает, завершена ли метка на момент moment.
//
// Флаг IsEnded в базе значит «погашена досрочно»: его ставит администрация
// или сам автор. Естественное завершение по сроку показа в базе не
// отмечается — колонку никто не пересчитывает, и метка с истёкшим end_at
// остаётся с is_ended = false. Поэтому срок проверяется здесь, а не
// доверяется колонке: иначе завершённая метка числится действующей.
//
// Нулевой EndAt (значения нет) завершением не считается: такая метка
// иначе выглядела бы погашенной 1 января первого года.
func (m *Mark) IsEndedAt(moment time.Time) bool {
	if m.IsEnded {
		return true
	}
	return !m.EndAt.IsZero() && moment.After(m.EndAt)
}

// DefaultEndAt метод добавляет время окончания для тех меток где не указано EndAt (Временные метки)
func (m *Mark) DefaultEndAt() {
	m.EndAt = m.StartAt.Add(time.Duration(1) * time.Hour)
	m.IsTemp = true
	return
}

func (m *Mark) GetMarkType() MarkType {
	if m.IsTemp {
		return MarkTypeTemporary
	}
	return MarkTypeUser
}

func (m *Mark) GetMarkPhotos() []string {
	if m.Photos == nil {
		return nil
	}
	photos := make([]string, 0, len(m.Photos))
	for _, photo := range m.Photos {
		photos = append(photos, photo.URL)
	}
	return photos
}

type Cluster struct {
	Center pnltypes.Point
	Count  int
}

type MonthlyActivity struct {
	Month string
	Count int64
}

type DayActivity struct {
	Day   time.Time
	Count int64
}
