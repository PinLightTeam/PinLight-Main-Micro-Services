package access

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	userclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/user"
)

type fakeUsers struct {
	access *userclient.Access
	err    error
}

func (f fakeUsers) GetUserAccess(context.Context, int64) (*userclient.Access, error) {
	return f.access, f.err
}

func TestIsModerator(t *testing.T) {
	tests := []struct {
		name    string
		users   fakeUsers
		want    bool
		wantErr bool
	}{
		{"plain user", fakeUsers{access: &userclient.Access{Roles: []string{"user"}}}, false, false},
		{"moderator", fakeUsers{access: &userclient.Access{Roles: []string{"user", "moderator"}}}, true, false},
		{"admin", fakeUsers{access: &userclient.Access{Roles: []string{"admin"}}}, true, false},
		{"superuser", fakeUsers{access: &userclient.Access{IsSuperuser: true}}, true, false},
		{"unknown user", fakeUsers{err: userclient.ErrNotFound}, false, false},
		{"auth down", fakeUsers{err: userclient.ErrUnavailable}, false, true},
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

type usersByID map[int64]*userclient.Access

func (u usersByID) GetUserAccess(_ context.Context, id int64) (*userclient.Access, error) {
	if a, ok := u[id]; ok {
		return a, nil
	}
	return nil, userclient.ErrNotFound
}

func TestCanReassign(t *testing.T) {
	current := &userclient.Access{Roles: []string{"moderator"}, Priority: 50}
	tests := []struct {
		name    string
		actor   *userclient.Access
		current *userclient.Access
		want    bool
	}{
		{"higher with permission", &userclient.Access{Roles: []string{"admin"}, Priority: 100, Permissions: []string{reassignPermission}}, current, true},
		{"higher without permission", &userclient.Access{Roles: []string{"admin"}, Priority: 100}, current, false},
		{"same rank", &userclient.Access{Roles: []string{"moderator"}, Priority: 50, Permissions: []string{reassignPermission}}, current, false},
		{"lower rank", &userclient.Access{Roles: []string{"moderator"}, Priority: 50, Permissions: []string{reassignPermission}}, &userclient.Access{Roles: []string{"admin"}, Priority: 100}, false},
		{"superuser over moderator", &userclient.Access{IsSuperuser: true}, current, true},
		{"superuser over superuser", &userclient.Access{IsSuperuser: true}, &userclient.Access{IsSuperuser: true}, false},
		{"scoped role is not global", &userclient.Access{Roles: []string{"admin@chat:1"}, Priority: 100, Permissions: []string{reassignPermission}}, current, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewGateway(usersByID{1: tt.actor, 2: tt.current}).CanReassign(context.Background(), 1, 2)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
