package attraction_admin

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

// Getter — чтение одного объекта в любом статусе, вместе со слайдами.
//
// Публичный сценарий Get ходит через GetPublished и черновик не отдаёт;
// панели же нужен именно любой статус — иначе карточку незаполненного
// объекта не открыть и не отредактировать.
type Getter interface {
	GetByID(ctx context.Context, id uuid.UUID) (attraction.Model, error)
}

type GetAttractionHandler struct {
	getter Getter

	logger *zap.Logger
}

func NewGetAttractionHandler(getter Getter, logger *zap.Logger) *GetAttractionHandler {
	return &GetAttractionHandler{getter: getter, logger: logger}
}

func (h *GetAttractionHandler) Handle(ctx context.Context, id uuid.UUID) (DetailResult, error) {
	obj, err := h.getter.GetByID(ctx, id)
	if err != nil {
		h.logger.Error("get attraction for admin", zap.Error(err))
		return DetailResult{}, err
	}
	return toDetailResult(obj), nil
}
