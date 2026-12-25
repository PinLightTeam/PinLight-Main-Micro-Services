package user

import (
	"context"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"go.uber.org/zap"
)

type ListUsersQuery struct {
	Pagination  pnlpagination.Params
	Search      string
	IsActive    *bool
	IsSuperuser *bool
}

type ListItem struct {
	User user.User
	Ban  *user.Ban
}

type ListResult struct {
	Items []ListItem
	Total int64
}

// ListUsersHandler — страница пользователей, обогащённая банами одним пакетным вызовом.
type ListUsersHandler struct {
	users UserLister
	bans  BanGetter

	logger *zap.Logger
}

func NewListUsersHandler(users UserLister, bans BanGetter, logger *zap.Logger) *ListUsersHandler {
	return &ListUsersHandler{users: users, bans: bans, logger: logger}
}

func (h *ListUsersHandler) Handle(ctx context.Context, q ListUsersQuery) (ListResult, error) {
	page, err := h.users.ListUsers(ctx, user.ListFilter{
		Page:        q.Pagination.Page,
		PageSize:    q.Pagination.PageSize,
		Search:      q.Search,
		IsActive:    q.IsActive,
		IsSuperuser: q.IsSuperuser,
	})
	if err != nil {
		return ListResult{}, err
	}

	ids := make([]int64, len(page.Items))
	for i, u := range page.Items {
		ids[i] = u.ID
	}
	bans, err := h.bans.ActiveBans(ctx, ids)
	if err != nil {
		return ListResult{}, err
	}

	items := make([]ListItem, len(page.Items))
	for i, u := range page.Items {
		items[i] = ListItem{User: u}
		if b, ok := bans[u.ID]; ok {
			items[i].Ban = &b
		}
	}
	return ListResult{Items: items, Total: page.Total}, nil
}
