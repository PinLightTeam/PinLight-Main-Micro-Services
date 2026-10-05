package attraction

import "context"

// AdminFilter — отбор достопримечательностей для админ-панели.
// Пустое поле не фильтрует, условия складываются по И.
type AdminFilter struct {
	// Поиск по названию и slug, регистр не важен.
	Search string
	// Город и категория сравниваются целиком, без вхождения: это значения
	// из справочника, а не свободный ввод.
	City     string
	Category string
	// Пустой статус — все: и черновики, и опубликованные, и архив.
	Status Status
}

// AdminSort — порядок строк в списке панели.
type AdminSort struct {
	// Поле из AdminSortFields. Пустое — по дате создания.
	Field string
	Desc  bool
}

// AdminSortFields — по каким полям можно сортировать и какое выражение
// за этим стоит.
//
// Белый список, а не подстановка пришедшего значения: имя колонки нельзя
// передать плейсхолдером, поэтому единственный безопасный путь — сверка
// с заранее известным набором.
var AdminSortFields = map[string]string{
	"name":      "attractions.name",
	"city":      "attractions.city",
	"category":  "attractions.category",
	"status":    "attractions.status",
	"slides":    "slides_count",
	"createdAt": "attractions.created_at",
	"updatedAt": "attractions.updated_at",
}

// SortExpression отдаёт выражение сортировки и признак, что поле известно.
func (s AdminSort) SortExpression() (string, bool) {
	if s.Field == "" {
		return "attractions.created_at", true
	}
	column, ok := AdminSortFields[s.Field]
	return column, ok
}

// AdminAttraction — достопримечательность со счётчиком слайдов для списка
// панели.
//
// Отдельный тип, а не Model: сами слайды списку не нужны, а их число
// считается подзапросом — одним запросом на всю страницу, а не отдельным
// обращением на каждую строку.
type AdminAttraction struct {
	Model
	// SlidesCount — сколько слайдов у объекта.
	SlidesCount uint
}

// AdminRepository — чтение достопримечательностей для панели.
//
// Пока только чтение: структура слайдов и блоков ещё не согласована,
// поэтому правка остаётся в публичном REST под AdminOnly.
type AdminRepository interface {
	// ListForAdmin отдаёт страницу объектов и общее число по фильтру.
	// Общее число не ограничено постраничностью: оно нужно для пагинации.
	ListForAdmin(ctx context.Context, filter AdminFilter, sort AdminSort, page, pageSize int) ([]*AdminAttraction, int64, error)
}
