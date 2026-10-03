package user

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

type GetCardQuery struct {
	UserID int64
	// Глубина графика активности в днях. 0 — значение по умолчанию.
	ActivityDays int
}

const defaultActivityDays = 30

// Поля, для которых в системе пока нет источника. Панель показывает их
// как «нет данных», а не как ноль: ноль — это утверждение, которого мы
// сделать не можем.
//
// Лайки и репосты сюда больше не входят: их отдаёт MarkStatsService.
// achievements: ProgressService отдаёт уровень и опыт, но не счётчик
// достижений — отдельного метода в контракте нет.
var stubbedStats = []string{"reports", "groups", "achievements"}

// Когда mark-service недоступен, его цифры тоже становятся недостоверными —
// помечаем их как отсутствующие, а не показываем нулями.
var markStatsFields = []string{"publicMarks", "likes", "shares"}

// GetCardHandler собирает карточку пользователя.
//
// Данные делятся на два класса. Профиль, бан и сессии обязательны: без них
// карточки нет, и ошибка любого из них — ошибка всего запроса. Статистика
// (метки, уровень) необязательна: mark-service или gamification могут лежать,
// и это не повод не показать модератору профиль и кнопку бана. Поэтому их
// ошибки логируются и превращаются в пустые блоки.
type GetCardHandler struct {
	users    UserGetter
	bans     BanGetter
	sessions SessionLister
	marks    MarkStatsProvider
	progress ProgressProvider

	logger *zap.Logger
}

func NewGetCardHandler(
	users UserGetter,
	bans BanGetter,
	sessions SessionLister,
	marks MarkStatsProvider,
	progress ProgressProvider,
	logger *zap.Logger,
) *GetCardHandler {
	return &GetCardHandler{
		users:    users,
		bans:     bans,
		sessions: sessions,
		marks:    marks,
		progress: progress,
		logger:   logger,
	}
}

func (h *GetCardHandler) Handle(ctx context.Context, q GetCardQuery) (user.Card, error) {
	days := q.ActivityDays
	if days <= 0 {
		days = defaultActivityDays
	}

	var (
		card user.Card
		bans map[int64]user.Ban
	)

	// Обязательная часть: первая ошибка отменяет остальные вызовы.
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		card.User, err = h.users.GetUser(gctx, q.UserID)
		return err
	})
	g.Go(func() (err error) {
		bans, err = h.bans.ActiveBans(gctx, []int64{q.UserID})
		return err
	})
	g.Go(func() (err error) {
		card.Sessions, err = h.sessions.ListSessions(gctx, q.UserID)
		return err
	})
	if err := g.Wait(); err != nil {
		return user.Card{}, err
	}

	if b, ok := bans[q.UserID]; ok {
		card.Ban = &b
	}

	h.fillStats(ctx, &card, q.UserID, days)
	return card, nil
}

// fillStats добирает необязательную статистику. Ошибки не возвращает:
// каждый источник отвечает только за свой блок карточки.
//
// Каждая горутина пишет в свою переменную, а не в card: иначе параллельная
// запись в разные поля одной структуры — гонка, которую не поймает ни тест,
// ни ревью, пока она не выстрелит в проде.
func (h *GetCardHandler) fillStats(ctx context.Context, card *user.Card, userID int64, days int) {
	// Копия: append ниже не должен мутировать общий слайс пакета.
	card.Stats.Stubbed = append([]string(nil), stubbedStats...)
	card.Stats.DaysInApp = daysSince(card.User.CreatedAt)

	var (
		marksCount  int64
		likes       int64
		shares      int64
		marksFailed atomic.Bool
		activity    []user.MarkActivityPoint
		progress    *user.Progress
		wg          errgroup.Group
	)

	if h.marks != nil {
		wg.Go(func() error {
			count, err := h.marks.MarksCount(ctx, userID)
			if err != nil {
				h.logger.Warn("mark stats unavailable",
					zap.Int64("user_id", userID), zap.Error(err))
				marksFailed.Store(true)
				return nil
			}
			marksCount = count
			return nil
		})

		wg.Go(func() error {
			count, err := h.marks.LikesReceived(ctx, userID)
			if err != nil {
				h.logger.Warn("likes unavailable",
					zap.Int64("user_id", userID), zap.Error(err))
				marksFailed.Store(true)
				return nil
			}
			likes = count
			return nil
		})

		wg.Go(func() error {
			count, err := h.marks.SharesReceived(ctx, userID)
			if err != nil {
				h.logger.Warn("shares unavailable",
					zap.Int64("user_id", userID), zap.Error(err))
				marksFailed.Store(true)
				return nil
			}
			shares = count
			return nil
		})

		wg.Go(func() error {
			to := time.Now()
			from := to.AddDate(0, 0, -days)
			points, err := h.marks.MarksHeatMap(ctx, userID, from, to)
			if err != nil {
				h.logger.Warn("mark activity unavailable",
					zap.Int64("user_id", userID), zap.Error(err))
				return nil
			}
			activity = points
			return nil
		})
	}

	if h.progress != nil {
		wg.Go(func() error {
			p, err := h.progress.Progress(ctx, userID)
			if err != nil {
				h.logger.Warn("progress unavailable",
					zap.Int64("user_id", userID), zap.Error(err))
				return nil
			}
			progress = p
			return nil
		})
	}

	// Ошибок здесь быть не может: все горутины возвращают nil.
	_ = wg.Wait()

	card.Stats.PublicMarks = marksCount
	card.Stats.Likes = likes
	card.Stats.Shares = shares
	// Нет клиента или сервис не ответил — цифры недостоверны.
	if h.marks == nil || marksFailed.Load() {
		card.Stats.Stubbed = append(card.Stats.Stubbed, markStatsFields...)
	}
	card.MarkActivity = activity
	card.Progress = progress
}

func daysSince(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return int64(time.Since(t).Hours() / 24)
}
