// Package mark — метки в админ-панели.
package mark

// Mark — метка. Источник данных — mark-service, admin-service
// только оркестрирует запросы панели.
//
// Раздел read-only: модерации меток в панели нет — решение по продукту.
type Mark struct {
	ID             uint
	MarkName       string
	AdditionalInfo string

	UserID   uint
	UserName string

	CategoryID    uint
	CategoryName  string
	CategoryColor string
	CategoryIcon  string

	// Время в RFC 3339 (UTC). Пустая строка — значения нет.
	CreatedAt string
	StartAt   string
	EndAt     string

	// Временная метка живёт час, завершённая уже не видна на карте.
	IsTemp  bool
	IsEnded bool

	Latitude  float64
	Longitude float64

	LikesCount  int64
	SharedCount int64
	PhotosCount uint
}

// ListParams — отбор меток. Нулевое поле не фильтрует.
type ListParams struct {
	Page     int
	PageSize int

	Search     string
	CategoryID uint
	UserID     uint
	// nil — и действующие, и завершённые.
	IsEnded *bool

	// Пустое поле — порядок по умолчанию (новые сверху).
	SortBy   string
	SortDesc bool
}

// Page — страница меток вместе с общим числом по фильтру.
type Page struct {
	Items    []Mark
	Total    int64
	Page     int
	PageSize int
}
