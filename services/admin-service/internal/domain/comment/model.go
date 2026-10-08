// Package comment — комментарии в админ-панели.
package comment

// Author — автор комментария.
type Author struct {
	ID       uint
	Username string
	Tag      string
	Avatar   string
	IsAdmin  bool
}

// Comment — комментарий. Источник данных — comment-service,
// admin-service только оркестрирует запросы панели.
//
// Панель умеет снять комментарий и вернуть ошибочно снятый. Удаление
// мягкое: исходный текст сохраняется.
type Comment struct {
	ID uint
	// Content — то, что видит читатель: у снятого это заглушка,
	// а не исходный текст.
	Content string
	Author  Author

	// ParentID — ответ на другой комментарий; 0 у корневого.
	ParentID uint
	Depth    uint

	// Status: active | deleted | removed_by_moderator.
	Status string
	// IsDeleted — убран кем угодно, IsRemovedByModerator — именно
	// администрацией. Два поля, а не одно: читателю они выглядят
	// одинаково, но панели нужно отличать решение администрации
	// от решения автора.
	IsDeleted            bool
	IsRemovedByModerator bool

	// OriginalContent — текст до удаления: по нему решают, возвращать
	// комментарий или нет. Пусто у живого и у удалённого до того, как
	// сервис начал сохранять копию.
	OriginalContent string
	RemovedByUserID uint
	// Время в RFC 3339 (UTC). Пустая строка — значения нет.
	RemovedAt string

	LikesCount int64
	// RepliesCount — прямые ответы, вместе с удалёнными: ветку панель
	// показывает целиком.
	RepliesCount int64

	CreatedAt string
	UpdatedAt string
}

// ListParams — отбор комментариев. Нулевое поле не фильтрует.
type ListParams struct {
	Page     int
	PageSize int

	// К чему относятся комментарии.
	Entity   string
	EntityID uint

	Status string
	// OnlyRemoved — только снятые модератором. Сильнее Status.
	OnlyRemoved bool
}

// Page — страница комментариев вместе со сводкой по сущности.
type Page struct {
	Items    []Comment
	Total    int64
	Page     int
	PageSize int

	// Считаются по всей сущности, без учёта фильтра: шапка раздела
	// показывает, сколько всего комментариев у метки и сколько снято.
	TotalForEntity   int64
	RemovedForEntity int64
}
