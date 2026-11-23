package mark_admin

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

type ContentEditor interface {
	UpdateContent(context.Context, uint, string, string) error
	GetForAdmin(context.Context, uint) (*mark.AdminMark, error)
}

type EditHandler struct{ editor ContentEditor }

func NewEditHandler(editor ContentEditor) *EditHandler { return &EditHandler{editor: editor} }

func (h *EditHandler) Handle(ctx context.Context, id uint, name, description string) (MarkResult, error) {
	name = strings.TrimSpace(name)
	if id == 0 || name == "" || utf8.RuneCountInString(name) > 200 || utf8.RuneCountInString(description) > 5000 {
		return MarkResult{}, apperror.NewFieldValidationError("markName", "invalid mark content", "value_error", nil)
	}
	if err := h.editor.UpdateContent(ctx, id, name, description); err != nil {
		return MarkResult{}, err
	}
	item, err := h.editor.GetForAdmin(ctx, id)
	if err != nil {
		return MarkResult{}, err
	}
	return toMarkResult(item), nil
}
