// Package attraction — справочник достопримечательностей в админ-панели.
package attraction

// Статусы объекта. Черновик не виден в приложении, архив снят с карты,
// но сохранён.
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
	StatusArchived  = "archived"
)

// Statuses — допустимые значения фильтра по статусу. Нужны транспорту,
// чтобы отвергнуть опечатку, не ходя в mark-service.
var Statuses = []string{StatusDraft, StatusPublished, StatusArchived}

// Attraction — достопримечательность. Источник данных — mark-service,
// admin-service только оркестрирует запросы панели: проверки slug,
// координат и слайдов живут там, в доменном сервисе.
type Attraction struct {
	// Идентификатор строкой: в базе это uuid, но панели он нужен только
	// как значение для ссылки.
	ID       string
	Slug     string
	Name     string
	City     string
	Category string
	Status   string

	Latitude  float64
	Longitude float64

	// SlidesCount — наполненность объекта: сколько у него слайдов.
	SlidesCount uint

	// Время в RFC 3339 (UTC). Пустая строка — значения нет.
	CreatedAt string
	UpdatedAt string
}

// SlideBlock — блок слайда. Content остаётся строкой с JSON: его
// устройство зависит от типа блока и решается приложением, а панель его
// только показывает и передаёт обратно.
type SlideBlock struct {
	ID        string
	Position  uint
	BlockType string
	Content   string
}

type Slide struct {
	ID         string
	Position   uint
	DurationMs uint
	Blocks     []SlideBlock
}

// Detail — карточка вместе со слайдами. Отдельно от Attraction: в списке
// слайды не нужны, и тянуть их на каждую строку значило бы грузить весь
// справочник ради одной страницы.
type Detail struct {
	Attraction Attraction
	Slides     []Slide
}

// SlideBlockInput — блок слайда на запись: id присваивает mark-service.
type SlideBlockInput struct {
	Position  uint
	BlockType string
	Content   string
}

type SlideInput struct {
	Position   uint
	DurationMs uint
	Blocks     []SlideBlockInput
}

// CreateParams — новый объект. Статусом управляет Publish: отдельной
// строки со статусом здесь нет, чтобы не плодить место, где они
// перечислены.
type CreateParams struct {
	Slug     string
	Name     string
	City     string
	Category string
	Publish  bool

	Latitude  float64
	Longitude float64

	Slides []SlideInput
}

// UpdateParams — правка: nil означает «не трогать поле». Иначе смена
// одного статуса затирала бы имя и город пустыми строками.
type UpdateParams struct {
	Slug     *string
	Name     *string
	City     *string
	Category *string
	Status   *string

	// Координаты меняются только парой: широта без долготы смысла не имеет.
	Latitude  *float64
	Longitude *float64

	// ReplaceSlides отделяет «слайды не трогать» от «удалить все слайды»:
	// по пустому срезу это не различить.
	ReplaceSlides bool
	Slides        []SlideInput
}

// ListParams — отбор объектов. Пустое поле не фильтрует.
type ListParams struct {
	Page     int
	PageSize int

	Search   string
	City     string
	Category string
	// Пустая строка — все статусы.
	Status string

	// Пустое поле — порядок по умолчанию (новые сверху).
	SortBy   string
	SortDesc bool
}

// Page — страница объектов вместе с общим числом по фильтру.
type Page struct {
	Items    []Attraction
	Total    int64
	Page     int
	PageSize int
}
