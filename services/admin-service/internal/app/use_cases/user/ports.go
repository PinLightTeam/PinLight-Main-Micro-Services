package user

import (
	"context"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
)

type UserLister interface {
	ListUsers(ctx context.Context, f user.ListFilter) (user.Page, error)
}

type UserGetter interface {
	GetUser(ctx context.Context, id int64) (user.User, error)
}

type BanGetter interface {
	ActiveBans(ctx context.Context, userIDs []int64) (map[int64]user.Ban, error)
}

type SessionLister interface {
	ListSessions(ctx context.Context, userID int64) ([]user.Session, error)
}

// MarkStatsProvider — счётчики и активность по меткам (mark-service).
type MarkStatsProvider interface {
	MarksCount(ctx context.Context, userID int64) (int64, error)
	MarksHeatMap(ctx context.Context, userID int64, from, to time.Time) ([]user.MarkActivityPoint, error)
	// Реакции, полученные на метках пользователя.
	LikesReceived(ctx context.Context, userID int64) (int64, error)
	SharesReceived(ctx context.Context, userID int64) (int64, error)
}

// ProgressProvider — уровень и достижения (gamification-service).
type ProgressProvider interface {
	Progress(ctx context.Context, userID int64) (*user.Progress, error)
}
