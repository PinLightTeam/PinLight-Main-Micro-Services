package mark_admin

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

// Moderator — модерация меток: снятие с карты и удаление.
//
// Отдельно от Reader: чтение нужно всем, кто открывает раздел, а запись
// доступна по праву администрации, и порт это разделение сохраняет.
type Moderator interface {
	GetForAdmin(ctx context.Context, id uint) (*mark.AdminMark, error)
	SetHidden(ctx context.Context, id uint, hidden bool) error
	SoftDelete(ctx context.Context, id uint) error
	Restore(ctx context.Context, id uint) error
}

// SetHiddenHandler снимает метку с карты или возвращает её обратно.
type SetHiddenHandler struct {
	moderator Moderator

	logger *zap.Logger
}

func NewSetHiddenHandler(moderator Moderator, logger *zap.Logger) *SetHiddenHandler {
	return &SetHiddenHandler{moderator: moderator, logger: logger}
}

// Handle возвращает метку уже в новом состоянии: панель перерисовывает
// строку по ответу, не делая второй запрос.
func (h *SetHiddenHandler) Handle(ctx context.Context, id uint, hidden bool) (MarkResult, error) {
	item, err := h.moderator.GetForAdmin(ctx, id)
	if err != nil {
		h.logger.Error("set mark hidden: load", zap.Uint("mark_id", id), zap.Error(err))
		return MarkResult{}, err
	}

	// Удалённую метку скрывать нечего: её и так нет ни в одной выборке.
	// Отвечаем конфликтом, а не молча меняем флаг, иначе панель решит,
	// что метка снята с карты, хотя восстановится она видимой.
	if item.IsDeleted() {
		return MarkResult{}, mark.ErrMarkDeleted(id)
	}

	// Состояние уже такое, какое просили: второй запрос ничего не меняет,
	// но и ошибкой не считается — результат тот же.
	if item.IsHidden == hidden {
		return toMarkResult(item), nil
	}

	if err := h.moderator.SetHidden(ctx, id, hidden); err != nil {
		h.logger.Error("set mark hidden", zap.Uint("mark_id", id), zap.Error(err))
		return MarkResult{}, err
	}

	item.IsHidden = hidden
	return toMarkResult(item), nil
}

// DeleteHandler удаляет метку. Удаление мягкое: данные остаются,
// и метку можно восстановить.
type DeleteHandler struct {
	moderator Moderator

	logger *zap.Logger
}

func NewDeleteHandler(moderator Moderator, logger *zap.Logger) *DeleteHandler {
	return &DeleteHandler{moderator: moderator, logger: logger}
}

func (h *DeleteHandler) Handle(ctx context.Context, id uint) error {
	// Метку читаем, чтобы отличить «нет такой» от «уже удалена»:
	// без этого повторное удаление отвечало бы «метки нет».
	item, err := h.moderator.GetForAdmin(ctx, id)
	if err != nil {
		h.logger.Error("delete mark: load", zap.Uint("mark_id", id), zap.Error(err))
		return err
	}
	if item.IsDeleted() {
		return nil
	}

	if err := h.moderator.SoftDelete(ctx, id); err != nil {
		h.logger.Error("delete mark", zap.Uint("mark_id", id), zap.Error(err))
		return err
	}
	return nil
}

// RestoreHandler возвращает удалённую метку.
//
// Скрытие при восстановлении не сбрасывается: метку снимали с карты
// отдельным решением, и возвращать её на карту заодно с восстановлением
// значило бы отменить это решение молча.
type RestoreHandler struct {
	moderator Moderator

	logger *zap.Logger
}

func NewRestoreHandler(moderator Moderator, logger *zap.Logger) *RestoreHandler {
	return &RestoreHandler{moderator: moderator, logger: logger}
}

func (h *RestoreHandler) Handle(ctx context.Context, id uint) (MarkResult, error) {
	if err := h.moderator.Restore(ctx, id); err != nil {
		h.logger.Error("restore mark", zap.Uint("mark_id", id), zap.Error(err))
		return MarkResult{}, err
	}

	// Перечитываем, а не собираем ответ из прежнего состояния: статус
	// считается по сроку показа, и восстановленная метка может оказаться
	// уже завершённой.
	item, err := h.moderator.GetForAdmin(ctx, id)
	if err != nil {
		h.logger.Error("restore mark: load", zap.Uint("mark_id", id), zap.Error(err))
		return MarkResult{}, err
	}
	return toMarkResult(item), nil
}
