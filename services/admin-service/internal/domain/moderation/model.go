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

type Page struct {
	Items    []Case
	Total    int64
	Page     int
	PageSize int
}
