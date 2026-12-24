package access

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	pnluserclient "github.com/PinLightTeam/pnl-pkg/grpcclients/user"
)

type fakeUsers struct {
	access *pnluserclient.Access
	err    error
}

func (f fakeUsers) GetUserAccess(context.Context, int64) (*pnluserclient.Access, error) {
	return f.access, f.err
}

func TestIsModerator(t *testing.T) {
	tests := []struct {
		name    string
		users   fakeUsers
		want    bool
		wantErr bool
	}{
		{"plain user", fakeUsers{access: &pnluserclient.Access{Roles: []string{"user"}}}, false, false},
		{"moderator", fakeUsers{access: &pnluserclient.Access{Roles: []string{"user", "moderator"}}}, true, false},
		{"admin", fakeUsers{access: &pnluserclient.Access{Roles: []string{"admin"}}}, true, false},
		{"superuser", fakeUsers{access: &pnluserclient.Access{IsSuperuser: true}}, true, false},
		{"unknown user", fakeUsers{err: pnluserclient.ErrNotFound}, false, false},
		{"auth down", fakeUsers{err: pnluserclient.ErrUnavailable}, false, true},
		{"other error", fakeUsers{err: errors.New("boom")}, false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewGateway(tc.users).IsModerator(context.Background(), 7)
			require.Equal(t, tc.want, got)
			require.Equal(t, tc.wantErr, err != nil)
		})
	}
}

type usersByID map[int64]*pnluserclient.Access

func (u usersByID) GetUserAccess(_ context.Context, id int64) (*pnluserclient.Access, error) {
	if a, ok := u[id]; ok {
		return a, nil
	}
	return nil, pnluserclient.ErrNotFound
}

func TestCanReassign(t *testing.T) {
	current := &pnluserclient.Access{Roles: []string{"moderator"}, Priority: 50}
	tests := []struct {
		name    string
		actor   *pnluserclient.Access
		current *pnluserclient.Access
		want    bool
	}{
		{"higher with permission", &pnluserclient.Access{Roles: []string{"admin"}, Priority: 100, Permissions: []string{reassignPermission}}, current, true},
		{"higher without permission", &pnluserclient.Access{Roles: []string{"admin"}, Priority: 100}, current, false},
		{"same rank", &pnluserclient.Access{Roles: []string{"moderator"}, Priority: 50, Permissions: []string{reassignPermission}}, current, false},
		{"lower rank", &pnluserclient.Access{Roles: []string{"moderator"}, Priority: 50, Permissions: []string{reassignPermission}}, &pnluserclient.Access{Roles: []string{"admin"}, Priority: 100}, false},
		{"superuser over moderator", &pnluserclient.Access{IsSuperuser: true}, current, true},
		{"superuser over superuser", &pnluserclient.Access{IsSuperuser: true}, &pnluserclient.Access{IsSuperuser: true}, false},
		{"scoped role is not global", &pnluserclient.Access{Roles: []string{"admin@chat:1"}, Priority: 100, Permissions: []string{reassignPermission}}, current, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewGateway(usersByID{1: tt.actor, 2: tt.current}).CanReassign(context.Background(), 1, 2)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
