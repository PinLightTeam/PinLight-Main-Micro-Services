package user

import (
	"context"
	"testing"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	"github.com/stretchr/testify/require"
)

type profileEditorStub struct {
	name, tag string
}

func (*profileEditorStub) GetProfile(context.Context, uint) (Profile, error) { return Profile{}, nil }
func (e *profileEditorStub) UpdateProfile(_ context.Context, _ uint, name, tag string) error {
	e.name, e.tag = name, tag
	return nil
}

func TestUpdateProfileValidation(t *testing.T) {
	editor := &profileEditorStub{}
	h := NewUpdateProfileHandler(editor)
	require.NoError(t, h.Handle(context.Background(), 1, " name ", " tag "))
	require.Equal(t, "name", editor.name)
	require.Equal(t, "tag", editor.tag)
	err := h.Handle(context.Background(), 1, " ", "tag")
	var domainErr apperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 422, domainErr.HTTPStatus())
	require.Equal(t, "name", editor.name)
}
