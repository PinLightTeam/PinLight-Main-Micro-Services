package mark_admin

import (
	"context"
	"errors"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	"github.com/stretchr/testify/require"
)

type fakeContentEditor struct {
	item  *mark.AdminMark
	err   error
	calls int
}

func (f *fakeContentEditor) UpdateContent(_ context.Context, _ uint, name, description string) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	f.item.MarkName, f.item.AdditionalInfo = name, &description
	return nil
}

func (f *fakeContentEditor) GetForAdmin(_ context.Context, _ uint) (*mark.AdminMark, error) {
	return f.item, nil
}

func TestEditContent(t *testing.T) {
	fake := &fakeContentEditor{item: &mark.AdminMark{}}
	handler := NewEditHandler(fake)
	updated, err := handler.Handle(context.Background(), 1, "  Название  ", "Описание")
	require.NoError(t, err)
	require.Equal(t, "Название", updated.MarkName)
	require.Equal(t, "Описание", updated.AdditionalInfo)

	_, err = handler.Handle(context.Background(), 1, "  ", "Описание")
	var domainErr apperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 422, domainErr.HTTPStatus())
	require.Equal(t, 1, fake.calls)
	fake.err = errors.New("database failure")
	_, err = handler.Handle(context.Background(), 1, "Название", "")
	require.ErrorIs(t, err, fake.err)
}
