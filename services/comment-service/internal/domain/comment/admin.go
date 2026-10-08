package comment

import "context"

// AdminFilter — отбор комментариев для админ-панели.
//
// Отдельно от CommentFilter: та обслуживает ленту приложения — курсор,
// одна ветка, флаги читателя. Панели нужна постраничность, вся ветка
// разом и удалённые комментарии наравне с живыми.
type AdminFilter struct {
	// К чему относятся комментарии. Тип сущности строкой: в базе лежит
	// то, что прислал клиент, и сверять его с константой нельзя.
	Entity   string
	EntityID uint

	// Status — только с этим статусом. Пустой не фильтрует.
	Status CommentStatus
	// OnlyRemoved — только снятые модератором: отдельный разбор решений
	// администрации, по статусу его не выразить одним полем.
	OnlyRemoved bool
}

// AdminComment — комментарий со счётчиками для панели.
//
// Отдельный тип, а не Comment: лайки и число ответов в модели помечены
// gorm:"->" и заполняются только выборкой.
type AdminComment struct {
	Comment
	// LikesTotal — лайки этого комментария (таблица реакций).
	LikesTotal int64
	// RepliesTotal — прямые ответы, вместе с удалёнными: панель должна
	// видеть ветку целиком, иначе непонятно, на что отвечали.
	RepliesTotal int64
}

// AdminRepository — чтение комментариев для панели.
//
// Запись идёт через доменный сервис: он один знает, как снять и вернуть
// комментарий, не потеряв исходный текст.
type AdminRepository interface {
	// ListForAdmin отдаёт страницу комментариев и общее число по фильтру.
	// Удалённые входят в выдачу: их тоже модерируют.
	ListForAdmin(ctx context.Context, filter AdminFilter, page, pageSize int) ([]*AdminComment, int64, error)
	// CountForEntity — сколько всего комментариев у сущности и сколько
	// из них снято. Нужно для шапки раздела, без выборки самих строк.
	CountForEntity(ctx context.Context, entity string, entityID uint) (total int64, removed int64, err error)
}
