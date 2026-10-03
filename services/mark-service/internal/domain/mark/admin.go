package mark

import "context"

// AdminFilter — отбор меток для админ-панели. Пустое поле не фильтрует,
// условия складываются по И.
type AdminFilter struct {
	// Поиск по названию и описанию, регистр не важен.
	Search string
	// Нулевой id не фильтрует: метки без категории и без автора не бывает.
	CategoryID uint
	UserID     uint
	// nil — и действующие, и завершённые.
	IsEnded *bool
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
	"category":  "category_name",
	"author":    "marks.user_name",
	"likes":     "likes_total",
	"shares":    "marks.shared_count",
	"status":    "marks.is_ended",
	"createdAt": "marks.created_at",
	"markName":  "marks.mark_name",
}

// SortExpression отдаёт выражение сортировки и признак, что поле известно.
func (s AdminSort) SortExpression() (string, bool) {
	if s.Field == "" {
		return "marks.created_at", true
	}
	column, ok := AdminSortFields[s.Field]
	return column, ok
}

// AdminMark — метка со счётчиками для списка панели.
//
// Отдельный тип, а не Mark: лайки в модели помечены gorm:"-" и ниоткуда
// не заполняются, поэтому их считает запрос списка — одним JOIN на всю
// страницу, а не отдельным обращением на каждую метку.
type AdminMark struct {
	Mark
	// LikesTotal — лайки этой метки (таблица реакций).
	LikesTotal int64
}

// AdminRepository — чтение меток для панели. Только чтение: модерации
// меток в панели нет, это решение по продукту.
type AdminRepository interface {
	// ListForAdmin отдаёт страницу меток и общее число по фильтру.
	// Общее число не ограничено постраничностью: оно нужно для пагинации.
	ListForAdmin(ctx context.Context, filter AdminFilter, sort AdminSort, page, pageSize int) ([]*AdminMark, int64, error)
	// GetForAdmin — одна метка со счётчиками.
	GetForAdmin(ctx context.Context, id uint) (*AdminMark, error)
}
