// Package access — шлюз moderation-service к auth-сервису: роли пользователей.
package access

import (
	"context"
	"errors"

	pnluserclient "github.com/PinLightTeam/pnl-pkg/grpcclients/user"
	pnlrbac "github.com/PinLightTeam/pnl-pkg/rbac"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

type UserAPI interface {
	GetUserAccess(ctx context.Context, id int64) (*pnluserclient.Access, error)
}

// Gateway реализует cases.AccessGateway поверх UserService auth-бэкенда.
type Gateway struct {
	users UserAPI
}

func NewGateway(users UserAPI) *Gateway {
	return &Gateway{users: users}
}

func (g *Gateway) IsModerator(ctx context.Context, userID uint) (bool, error) {
	access, err := g.users.GetUserAccess(ctx, int64(userID))
	switch {
	case err == nil:
		return pnlrbac.IsModeratorOrHigher(access.Roles, access.IsSuperuser), nil
	case errors.Is(err, pnluserclient.ErrNotFound):
		return false, nil
	case errors.Is(err, pnluserclient.ErrUnavailable):
		return false, cases.ErrAccessUnavailable(err)
	default:
		return false, err
	}
}

const reassignPermission = "admin.moderation.reassign"

func (g *Gateway) CanReassign(ctx context.Context, actorID, currentID uint) (bool, error) {
	if actorID == 0 || currentID == 0 {
		return false, nil
	}
	actor, err := g.users.GetUserAccess(ctx, int64(actorID))
	if err != nil {
		if errors.Is(err, pnluserclient.ErrNotFound) {
			return false, nil
		}
		if errors.Is(err, pnluserclient.ErrUnavailable) {
			return false, cases.ErrAccessUnavailable(err)
		}
		return false, err
	}
	if !pnlrbac.IsModeratorOrHigher(actor.Roles, actor.IsSuperuser) {
		return false, nil
	}
	hasPermission := actor.IsSuperuser
	for _, permission := range actor.Permissions {
		if permission == "*" || permission == reassignPermission {
			hasPermission = true
			break
		}
	}
	if !hasPermission {
		return false, nil
	}
	current, err := g.users.GetUserAccess(ctx, int64(currentID))
	if err != nil {
		if errors.Is(err, pnluserclient.ErrUnavailable) {
			return false, cases.ErrAccessUnavailable(err)
		}
		// If the current moderator no longer exists, their rank cannot be
		// compared safely; do not silently allow reassignment.
		if errors.Is(err, pnluserclient.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if current.IsSuperuser {
		return false, nil
	}
	return actor.IsSuperuser || actor.Priority > current.Priority, nil
}
