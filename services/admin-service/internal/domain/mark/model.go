// Package mark — метки в админ-панели.
package mark

// Mark — метка. Источник данных — mark-service, admin-service
// только оркестрирует запросы панели.
//
// Панель умеет снять метку с карты и удалить её; удаление мягкое,
// метку можно восстановить.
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
	IsTemp bool
	// IsEnded — завершена на момент ответа: либо погашена досрочно, либо
	// истёк срок показа. Считает mark-service при каждом запросе, в базе
	// это значение не хранится.
	IsEnded bool
	// IsHidden — снята модератором: с карты убрана, в панели видна.
	IsHidden bool
	// IsDeleted — удалена и живёт только для восстановления.
	IsDeleted bool
	// Status — active | ended | not_started. Отдельно от IsEnded:
	// отличает ещё не начавшуюся метку от действующей.
	Status string

	Latitude  float64
	Longitude float64

	LikesCount  int64
	SharedCount int64
	PhotosCount uint
	// Photos — снимки метки для ручной модерации: по счётчику нельзя
	// понять, что на них. Приходят только в карточке.
	Photos []Photo
}

// Photo — снимок метки: то, что нужно показать и опознать файл.
// Хеши и ключи хранилища наружу не отдаются — модерации они не нужны.
type Photo struct {
	URL    string
	Width  uint
	Height uint
	// MimeType вида image/jpeg.
	MimeType string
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
	// nil — и снятые модератором, и нет.
	IsHidden *bool
	// Удалённые метки: по умолчанию их не видно.
	IncludeDeleted bool
	OnlyDeleted    bool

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
