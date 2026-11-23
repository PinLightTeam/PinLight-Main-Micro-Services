package mark

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
)

type Editor interface {
	Edit(context.Context, uint, string, string) (mark.Mark, error)
}

type EditHandler struct{ editor Editor }

func NewEditHandler(editor Editor) *EditHandler { return &EditHandler{editor: editor} }

func (h *EditHandler) Handle(ctx context.Context, id uint, name, description string) (mark.Mark, error) {
	return h.editor.Edit(ctx, id, name, description)
}
