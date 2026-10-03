package user

import (
	"context"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

type GetUserQuery struct {
	UserID int64
}

type DetailResult struct {
	User     user.User
	Ban      *user.Ban
	Sessions []user.Session
}

// GetUserHandler собирает карточку из трёх независимых вызовов, выполняя их параллельно.
// Первая ошибка отменяет остальные: неполная карточка (например, без бана) вводила бы в заблуждение.
type GetUserHandler struct {
	users    UserGetter
	bans     BanGetter
	sessions SessionLister

	logger *zap.Logger
}

func NewGetUserHandler(users UserGetter, bans BanGetter, sessions SessionLister, logger *zap.Logger) *GetUserHandler {
	return &GetUserHandler{users: users, bans: bans, sessions: sessions, logger: logger}
}

func (h *GetUserHandler) Handle(ctx context.Context, q GetUserQuery) (DetailResult, error) {
	var (
		res  DetailResult
		bans map[int64]user.Ban
	)

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		res.User, err = h.users.GetUser(gctx, q.UserID)
		return err
	})
	g.Go(func() (err error) {
		bans, err = h.bans.ActiveBans(gctx, []int64{q.UserID})
		return err
	})
	g.Go(func() (err error) {
		res.Sessions, err = h.sessions.ListSessions(gctx, q.UserID)
		return err
	})
	if err := g.Wait(); err != nil {
		return DetailResult{}, err
	}

	if b, ok := bans[q.UserID]; ok {
		res.Ban = &b
	}
	return res, nil
}
