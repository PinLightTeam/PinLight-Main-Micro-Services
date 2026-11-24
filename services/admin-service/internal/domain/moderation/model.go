// Package moderation — тикеты модерации в представлении админ-панели.
// Владелец данных — moderation-service.
package moderation

// Case — тикет модерации. Время — строки RFC 3339.
type Case struct {
	ID         uint
	EntityType string
	EntityID   uint
	AuthorID   uint
	// Snapshot — JSON объекта на момент создания тикета.
	Snapshot string
	Status   string
	Type     string
	// ModeratorID — 0, если тикет никому не назначен.
	ModeratorID uint
	CreatedAt   string
	UpdatedAt   string
	Verdict     string
}

// ListParams — отбор тикетов. Пустое поле не фильтрует.
type ListParams struct {
	Page       int
	PageSize   int
	Status     string
	EntityType string
}

type QueueItem struct {
	ID           uint
	EntityType   string
	EntityID     uint
	AuthorID     uint
	Snapshot     string
	ReportsCount int64
	CreatedAt    string
}

type QueuePage struct {
	Items    []QueueItem
	Total    int64
	Page     int
	PageSize int
}

type Report struct {
	ID          uint   `json:"id"`
	ReporterID  *uint  `json:"reporterId"`
	ReasonID    uint   `json:"reasonId"`
	ReasonTitle string `json:"reasonTitle"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	Legacy      bool   `json:"legacy"`
}

type ReportPage struct {
	Items    []Report `json:"items"`
	Total    int64    `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}

type VerdictTemplate struct {
	ID        uint   `json:"id"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	CreatedBy uint   `json:"createdBy"`
	CreatedAt string `json:"createdAt"`
}

type ReportReason struct {
	ID    uint   `json:"id"`
	Code  string `json:"code"`
	Title string `json:"title"`
}

type VerdictTemplatePage struct {
	Items    []VerdictTemplate `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
}

type Page struct {
	Items    []Case
	Total    int64
	Page     int
	PageSize int
}
