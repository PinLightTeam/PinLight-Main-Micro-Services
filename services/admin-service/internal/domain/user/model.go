package user

import "time"

type User struct {
	ID             int64
	Username       string
	Email          string
	Phone          string
	Avatar         string
	IsActive       bool
	IsSuperuser    bool
	IsVerified     bool
	Level          int
	CurrentExp     int
	TotalExp       int
	CreatedAt      time.Time
	UpdatedAt      time.Time
	OAuthProviders []string
}

// Ban — действующий бан. BannedUntil nil у бессрочного.
type Ban struct {
	ID          int64
	UserID      int64
	Reason      string
	ReasonText  string
	BannedAt    time.Time
	BannedUntil *time.Time
	IsPermanent bool
	ModeratorID *int64
}

type Session struct {
	ID         string
	DeviceName string
	UserAgent  string
	IPAddress  string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
}

type ListFilter struct {
	Page        int
	PageSize    int
	Search      string
	IsActive    *bool
	IsSuperuser *bool
}

type Page struct {
	Items []User
	Total int64
}

// MarkActivityPoint — активность по меткам за один день.
type MarkActivityPoint struct {
	Day   time.Time
	Count int64
}

// Progress — уровень и опыт из gamification-сервиса.
type Progress struct {
	Level       int
	LevelName   string
	CurrentExp  int
	ExpToNext   int
	ProgressPct float64
}

// CardStats — цифры карточки пользователя.
//
// Часть значений реальная, часть — заглушки: источников для них в системе
// пока нет. Какие именно, честно перечисляет Stubbed, чтобы панель не
// выдавала нули за факт.
type CardStats struct {
	PublicMarks  int64
	Achievements int64
	Likes        int64
	Shares       int64
	Reports      int64
	Groups       int64
	DaysInApp    int64

	// Имена полей, отданных заглушкой: likes, shares, reports, groups.
	Stubbed []string
}

// Card — всё, что показывает карточка пользователя.
type Card struct {
	User         User
	Ban          *Ban
	Sessions     []Session
	Stats        CardStats
	Progress     *Progress
	MarkActivity []MarkActivityPoint
}
