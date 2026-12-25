package content

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	pnlcommentclient "github.com/PinLightTeam/pnl-pkg/grpcclients/commentadmin"
	pnlmarkclient "github.com/PinLightTeam/pnl-pkg/grpcclients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

type fakeMarks struct {
	item   *pnlmarkclient.Mark
	id     uint
	hidden bool
	err    error
}

func (f *fakeMarks) GetMark(_ context.Context, id uint) (pnlmarkclient.Mark, error) {
	if f.item != nil {
		return *f.item, f.err
	}
	return pnlmarkclient.Mark{ID: id, UserID: 7}, f.err
}

func (f *fakeMarks) SetMarkHidden(_ context.Context, id uint, hidden bool) (pnlmarkclient.Mark, error) {
	f.id, f.hidden = id, hidden
	return pnlmarkclient.Mark{}, f.err
}

type fakeComments struct {
	item            *pnlcommentclient.Comment
	id, moderatorID uint
	err             error
}

func (f *fakeComments) GetComment(_ context.Context, id uint) (pnlcommentclient.Comment, error) {
	if f.item != nil {
		return *f.item, f.err
	}
	return pnlcommentclient.Comment{ID: id, Status: "active", Author: pnlcommentclient.Author{ID: 8}}, f.err
}

func (f *fakeComments) RemoveComment(_ context.Context, id, moderatorID uint) (pnlcommentclient.Comment, error) {
	f.id, f.moderatorID = id, moderatorID
	return pnlcommentclient.Comment{}, f.err
}

func TestDeactivateMarkHidesIt(t *testing.T) {
	marks := &fakeMarks{}
	g := NewGateway(marks, &fakeComments{})

	require.NoError(t, g.Deactivate(context.Background(), cases.EntityMark, 42, 7))
	require.Equal(t, uint(42), marks.id)
	require.True(t, marks.hidden)
}

func TestDeactivateCommentPassesModerator(t *testing.T) {
	comments := &fakeComments{}
	g := NewGateway(&fakeMarks{}, comments)

	require.NoError(t, g.Deactivate(context.Background(), cases.EntityComment, 5, 7))
	require.Equal(t, uint(5), comments.id)
	require.Equal(t, uint(7), comments.moderatorID)
}

func TestDeactivateTreatsGoneContentAsDone(t *testing.T) {
	g := NewGateway(
		&fakeMarks{err: pnlmarkclient.ErrMarkNotFound},
		&fakeComments{err: pnlcommentclient.ErrCommentConflict},
	)

	require.NoError(t, g.Deactivate(context.Background(), cases.EntityMark, 1, 7))
	require.NoError(t, g.Deactivate(context.Background(), cases.EntityComment, 1, 7))
}

func TestDeactivateMapsUnavailableAndUnknown(t *testing.T) {
	g := NewGateway(&fakeMarks{err: pnlmarkclient.ErrServiceUnavailable}, nil)

	err := g.Deactivate(context.Background(), cases.EntityMark, 1, 7)
	require.Error(t, err)
	require.Contains(t, err.Error(), "mark-service")

	require.Error(t, g.Deactivate(context.Background(), cases.EntityComment, 1, 7), "comments client not configured")
	require.Error(t, g.Deactivate(context.Background(), "unknown", 1, 7))
	require.False(t, errors.Is(g.Deactivate(context.Background(), "unknown", 1, 7), pnlmarkclient.ErrServiceUnavailable))
}
