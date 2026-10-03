package mark_admin

import (
	"context"

	"go.uber.org/zap"
)

type GetMarkHandler struct {
	reader Reader

	logger *zap.Logger
}

func NewGetMarkHandler(reader Reader, logger *zap.Logger) *GetMarkHandler {
	return &GetMarkHandler{reader: reader, logger: logger}
}

func (h *GetMarkHandler) Handle(ctx context.Context, id uint) (MarkResult, error) {
	item, err := h.reader.GetForAdmin(ctx, id)
	if err != nil {
		h.logger.Error("get mark for admin", zap.Uint("mark_id", id), zap.Error(err))
		return MarkResult{}, err
	}
	return toMarkResult(item), nil
}
