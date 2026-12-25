package moderation

import (
	"context"
	"errors"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlprofileclient "github.com/PinLightTeam/pnl-pkg/grpcclients/profile"
	pnluserclient "github.com/PinLightTeam/pnl-pkg/grpcclients/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"github.com/stretchr/testify/require"
)

type candidateUsersStub struct{}

func (candidateUsersStub) ListUsers(_ context.Context, f user.ListFilter) (user.Page, error) {
	if f.IsActive == nil || !*f.IsActive {
		return user.Page{}, errors.New("active filter missing")
	}
	return user.Page{Items: []user.User{{ID: 1}, {ID: 2}, {ID: 3}}, Total: 51}, nil
}

type candidateAccessStub struct{ err error }

func (s candidateAccessStub) GetUserAccess(_ context.Context, id int64) (*pnluserclient.Access, error) {
	if s.err != nil {
		return nil, s.err
	}
	switch id {
	case 1:
		return &pnluserclient.Access{Roles: []string{"moderator@chat:1"}}, nil
	case 2:
		return &pnluserclient.Access{Roles: []string{"admin"}}, nil
	default:
		return &pnluserclient.Access{Roles: []string{"user"}}, nil
	}
}

type candidateProfilesStub struct{}

func (candidateProfilesStub) GetUserProfileByIDs(_ context.Context, ids []uint) ([]*pnlprofileclient.UserProfile, error) {
	return []*pnlprofileclient.UserProfile{{ID: ids[0], Username: "moderator"}, {ID: 3}}, nil
}

func TestCandidatesFilterRolesAndExposeNextPage(t *testing.T) {
	h := NewCandidatesHandler(candidateUsersStub{}, candidateAccessStub{}, candidateProfilesStub{})
	page, err := h.Handle(context.Background(), "", 1)
	require.NoError(t, err)
	require.Equal(t, []Candidate{{ID: 2, Username: "moderator"}}, page.Items)
	require.Equal(t, 2, *page.NextPage)
}

func TestCandidatesFailClosedWhenAccessUnavailable(t *testing.T) {
	h := NewCandidatesHandler(candidateUsersStub{}, candidateAccessStub{err: errors.New("offline")}, candidateProfilesStub{})
	_, err := h.Handle(context.Background(), "", 1)
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 503, domainErr.HTTPStatus())
}
