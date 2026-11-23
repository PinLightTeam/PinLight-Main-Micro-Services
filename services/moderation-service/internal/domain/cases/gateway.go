package cases

import "context"

// Типы объектов модерации.
const (
	EntityMark    = "mark"
	EntityComment = "comment"
)

// ContentGateway — порт к сервисам, которым принадлежит контент.
// Весь контент активен, пока не отклонён модерацией; отклонение убирает
// его у владельца (метка скрывается, комментарий снимается).
type ContentGateway interface {
	// Deactivate идемпотентен: уже скрытый или удалённый объект ошибкой
	// не считается. Недоступность владельца или неизвестный тип объекта —
	// ошибка, и решение по тикету не сохраняется.
	Deactivate(ctx context.Context, entityType string, entityID, moderatorID uint) error
}

// AccessGateway — порт к auth-сервису, источнику ролей пользователей.
type AccessGateway interface {
	// IsModerator — есть ли у пользователя роль moderator или выше.
	// Несуществующий пользователь не модератор; недоступность auth-сервиса —
	// ошибка, и назначение не выполняется.
	IsModerator(ctx context.Context, userID uint) (bool, error)
	// CanReassign checks the actor's explicit permission and rank against the
	// currently assigned moderator using authoritative access data.
	CanReassign(ctx context.Context, actorID, currentID uint) (bool, error)
}
