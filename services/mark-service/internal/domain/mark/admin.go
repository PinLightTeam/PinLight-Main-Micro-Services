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
	// nil — и действующие, и завершённые. Завершённость считается по
	// сроку показа, а не только по колонке is_ended: её никто не
	// пересчитывает, поэтому истёкшая метка остаётся в ней действующей.
	IsEnded *bool
	// nil — и снятые модератором, и нет.
	IsHidden *bool
	// Удалённые метки в выборку не попадают, пока их не попросят явно:
	// панель показывает их отдельным фильтром, чтобы было что восстановить.
	IncludeDeleted bool
	OnlyDeleted    bool
}

// AdminSort — порядок строк в списке панели.
type AdminSort struct {
	// Поле из AdminSortFields. Пустое — по дате создания.
	Field string
	// Desc учитывается только вместе с Field: порядок по умолчанию
	// задаёт SortExpression, и нулевое значение Desc его не переопределяет.
	Desc bool
}

// AdminSortFields — по каким полям можно сортировать и какое выражение
// за этим стоит.
//
// Белый список, а не подстановка пришедшего значения: имя колонки нельзя
// передать плейсхолдером, поэтому единственный безопасный путь — сверка
// с заранее известным набором.
var AdminSortFields = map[string]string{
	"category": "category_name",
	"author":   "marks.user_name",
	"likes":    "likes_total",
	"shares":   "marks.shared_count",
	// Сортировка по статусу — по сроку показа, а не по колонке is_ended:
	// по ней почти все строки равны и порядок получался случайным.
	"status":    "marks.end_at",
	"createdAt": "marks.created_at",
	"markName":  "marks.mark_name",
	"hidden":    "marks.is_hidden",
}

// SortExpression отдаёт выражение сортировки, направление и признак,
// что поле известно.
//
// Направление возвращается здесь, а не выводится из Desc в репозитории:
// у пустого поля порядок «новые сверху», а нулевое значение Desc —
// это false, то есть ASC. Пока направление считалось по Desc,
// список по умолчанию начинался с самых старых меток.
func (s AdminSort) SortExpression() (column string, desc bool, ok bool) {
	if s.Field == "" {
		return "marks.created_at", true, true
	}
	column, ok = AdminSortFields[s.Field]
	return column, s.Desc, ok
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

// IsDeleted — метка удалена и живёт только для восстановления.
// Признак берётся из gorm.DeletedAt: отдельной колонки для него нет.
func (m *AdminMark) IsDeleted() bool {
	return m.DeletedAt.Valid
}

// AdminRepository — чтение и модерация меток из панели.
//
// Модерация здесь, а не в публичном репозитории: та правит метки от имени
// автора и проверяет владельца, а эти операции выполняются по праву
// администрации над любой меткой.
type AdminRepository interface {
	// ListForAdmin отдаёт страницу меток и общее число по фильтру.
	// Общее число не ограничено постраничностью: оно нужно для пагинации.
	ListForAdmin(ctx context.Context, filter AdminFilter, sort AdminSort, page, pageSize int) ([]*AdminMark, int64, error)
	// GetForAdmin — одна метка со счётчиками. Удалённую тоже отдаёт:
	// иначе после удаления панель не смогла бы показать, что восстановить.
	GetForAdmin(ctx context.Context, id uint) (*AdminMark, error)
	UpdateContent(ctx context.Context, id uint, name, description string) error
	// SetHidden снимает метку с карты или возвращает её обратно.
	SetHidden(ctx context.Context, id uint, hidden bool) error
	// SoftDelete убирает метку из всех выборок, сохраняя данные:
	// у модели gorm.DeletedAt, поэтому восстановление остаётся возможным.
	SoftDelete(ctx context.Context, id uint) error
	// Restore возвращает удалённую метку. Не ошибка, если она не удалена:
	// повторный вызов должен приводить к тому же состоянию.
	Restore(ctx context.Context, id uint) error
}
