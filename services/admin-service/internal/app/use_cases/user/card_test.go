package user

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"go.uber.org/zap"
)

// stubCore — обязательная часть карточки: всегда отвечает успешно.
type stubCore struct{}

func (stubCore) GetUser(context.Context, int64) (user.User, error) {
	return user.User{ID: 7, Username: "probe", CreatedAt: time.Now().AddDate(0, 0, -10)}, nil
}

func (stubCore) ActiveBans(context.Context, []int64) (map[int64]user.Ban, error) {
	return map[int64]user.Ban{}, nil
}

func (stubCore) ListSessions(context.Context, int64) ([]user.Session, error) {
	return nil, nil
}

// stubMarks отдаёт цифры либо падает — проверяем обе ветки деградации.
type stubMarks struct {
	err error
}

func (s stubMarks) MarksCount(context.Context, int64) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	return 12, nil
}

func (s stubMarks) MarksHeatMap(context.Context, int64, time.Time, time.Time) ([]user.MarkActivityPoint, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []user.MarkActivityPoint{{Day: time.Now(), Count: 3}}, nil
}

func (s stubMarks) LikesReceived(context.Context, int64) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	return 1840, nil
}

func (s stubMarks) SharesReceived(context.Context, int64) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	return 212, nil
}

func TestCardUsesRealLikesAndShares(t *testing.T) {
	h := NewGetCardHandler(stubCore{}, stubCore{}, stubCore{}, stubMarks{}, nil, zap.NewNop())

	card, err := h.Handle(context.Background(), GetCardQuery{UserID: 7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if card.Stats.Likes != 1840 {
		t.Errorf("likes = %d, want 1840", card.Stats.Likes)
	}
	if card.Stats.Shares != 212 {
		t.Errorf("shares = %d, want 212", card.Stats.Shares)
	}
	// Реальные цифры не должны числиться заглушками.
	for _, field := range []string{"likes", "shares", "publicMarks"} {
		if slices.Contains(card.Stats.Stubbed, field) {
			t.Errorf("%q помечено заглушкой, хотя данные пришли", field)
		}
	}
	// А то, для чего источника нет, — должно.
	for _, field := range []string{"reports", "groups"} {
		if !slices.Contains(card.Stats.Stubbed, field) {
			t.Errorf("%q должно быть помечено заглушкой", field)
		}
	}
}

// Падение mark-service не должно ронять карточку, но и выдавать нули
// за факт тоже: цифры помечаются отсутствующими.
func TestCardDegradesWhenMarkServiceFails(t *testing.T) {
	failing := stubMarks{err: errors.New("mark-service down")}
	h := NewGetCardHandler(stubCore{}, stubCore{}, stubCore{}, failing, nil, zap.NewNop())

	card, err := h.Handle(context.Background(), GetCardQuery{UserID: 7})
	if err != nil {
		t.Fatalf("карточка должна отдаваться без статистики, получили: %v", err)
	}

	if card.User.Username != "probe" {
		t.Errorf("профиль потерян: %+v", card.User)
	}
	for _, field := range []string{"likes", "shares", "publicMarks"} {
		if !slices.Contains(card.Stats.Stubbed, field) {
			t.Errorf("%q должно быть помечено отсутствующим при отказе сервиса", field)
		}
	}
}

// Без клиента (пустой адрес в конфиге) поведение то же, что при отказе.
func TestCardWithoutMarkClient(t *testing.T) {
	h := NewGetCardHandler(stubCore{}, stubCore{}, stubCore{}, nil, nil, zap.NewNop())

	card, err := h.Handle(context.Background(), GetCardQuery{UserID: 7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !slices.Contains(card.Stats.Stubbed, "likes") {
		t.Error("без клиента лайки должны быть помечены отсутствующими")
	}
	if card.Stats.DaysInApp != 10 {
		t.Errorf("daysInApp = %d, want 10", card.Stats.DaysInApp)
	}
}
