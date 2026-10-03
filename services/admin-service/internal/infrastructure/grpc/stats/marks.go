// Package stats — клиенты сервисов, поставляющих статистику для карточки.
//
// Эти источники необязательные: их отказ не должен ронять карточку,
// поэтому обёртки ничего не ретраят и возвращают ошибку как есть —
// решение о деградации принимает use case.
package stats

import (
	"context"
	"time"

	markclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/stats/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
)

// Marks адаптирует общий клиент MarkStatsService к порту use case.
type Marks struct {
	client *markclient.Client
}

func NewMarks(client *markclient.Client) *Marks {
	return &Marks{client: client}
}

func (m *Marks) MarksCount(ctx context.Context, userID int64) (int64, error) {
	return m.client.GetUserMarksCount(ctx, uint(userID))
}

func (m *Marks) MarksHeatMap(
	ctx context.Context,
	userID int64,
	from, to time.Time,
) ([]user.MarkActivityPoint, error) {
	items, err := m.client.GetUserMarksHeatMap(ctx, uint(userID), from, to)
	if err != nil {
		return nil, err
	}

	points := make([]user.MarkActivityPoint, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		points = append(points, user.MarkActivityPoint{Day: item.Day, Count: item.Count})
	}
	return points, nil
}

func (m *Marks) LikesReceived(ctx context.Context, userID int64) (int64, error) {
	return m.client.GetUserLikesReceived(ctx, uint(userID))
}

func (m *Marks) SharesReceived(ctx context.Context, userID int64) (int64, error) {
	return m.client.GetUserSharesReceived(ctx, uint(userID))
}
