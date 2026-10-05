//go:build livedb

// Проверка запроса списка на настоящем PostGIS: GORM-выражения,
// подзапрос со счётчиком слайдов и сортировка по нему компилируются
// только в живой базе, компилятор Go тут ничего не гарантирует.
//
// Запуск: go test -tags livedb ./...  при поднятой базе из LIVE_DB_DSN.
package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/paulmach/orb"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/types"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

func liveDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("LIVE_DB_DSN")
	if dsn == "" {
		t.Skip("LIVE_DB_DSN не задан")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		t.Fatalf("подключение: %v", err)
	}
	return db
}

func seed(t *testing.T, db *gorm.DB) {
	t.Helper()

	if err := db.AutoMigrate(&attraction.Model{}, &attraction.Slide{}, &attraction.SlideBlock{}); err != nil {
		t.Fatalf("миграция: %v", err)
	}
	// Чистим в порядке зависимостей.
	db.Exec("TRUNCATE attraction_slide_blocks, attraction_slides, attractions CASCADE")

	rows := []struct {
		slug, name, city, category string
		status                     attraction.Status
		slides                     int
	}{
		{"winter-palace", "Зимний дворец", "Санкт-Петербург", "Музей", attraction.StatusPublished, 4},
		{"isaac", "Исаакиевский собор", "Санкт-Петербург", "Храм", attraction.StatusDraft, 2},
		{"gorky-park", "Парк Горького", "Москва", "Парк", attraction.StatusArchived, 6},
		// 100% в названии — проверка экранирования ILIKE.
		{"pct", "Скидка 100%_вход", "Москва", "Музей", attraction.StatusPublished, 0},
		// Ловушки: совпадут, только если '%' и '_' из ввода не экранированы
		// и сработали как подстановочные символы.
		{"trap-pct", "Скидка 100 рублей вход", "Москва", "Музей", attraction.StatusPublished, 0},
		{"trap-us", "Скидка 100%Zвход", "Москва", "Музей", attraction.StatusPublished, 0},
	}

	for _, r := range rows {
		obj := attraction.Model{
			ID:       uuid.New(),
			Slug:     r.slug,
			Name:     r.name,
			City:     r.city,
			Category: r.category,
			Status:   r.status,
			// Point хранится как [долгота, широта].
			Geom: types.Point{Point: orb.Point{30.3, 59.9}},
		}
		if err := db.Create(&obj).Error; err != nil {
			t.Fatalf("вставка %s: %v", r.slug, err)
		}
		for i := 0; i < r.slides; i++ {
			slide := attraction.Slide{
				ID:           uuid.New(),
				AttractionID: obj.ID,
				Position:     uint(i),
				DurationMs:   5000,
			}
			if err := db.Create(&slide).Error; err != nil {
				t.Fatalf("слайд %s/%d: %v", r.slug, i, err)
			}
		}
	}
}

func TestListForAdminLive(t *testing.T) {
	db := liveDB(t)
	seed(t, db)

	repo := NewAttractionAdminRepository(db, zap.NewNop())
	ctx := context.Background()

	t.Run("без фильтров отдаёт всё и считает слайды", func(t *testing.T) {
		rows, total, err := repo.ListForAdmin(ctx, attraction.AdminFilter{}, attraction.AdminSort{}, 1, 20)
		if err != nil {
			t.Fatalf("запрос: %v", err)
		}
		if total != 6 {
			t.Fatalf("total = %d, ждали 6", total)
		}
		counts := map[string]uint{}
		for _, r := range rows {
			counts[r.Slug] = r.SlidesCount
		}
		for slug, want := range map[string]uint{"winter-palace": 4, "isaac": 2, "gorky-park": 6, "pct": 0} {
			if counts[slug] != want {
				t.Errorf("слайдов у %s = %d, ждали %d", slug, counts[slug], want)
			}
		}
	})

	t.Run("статус отбирает одну строку", func(t *testing.T) {
		rows, total, err := repo.ListForAdmin(ctx,
			attraction.AdminFilter{Status: attraction.StatusDraft}, attraction.AdminSort{}, 1, 20)
		if err != nil {
			t.Fatalf("запрос: %v", err)
		}
		if total != 1 || len(rows) != 1 || rows[0].Slug != "isaac" {
			t.Fatalf("ждали только черновик isaac, получили total=%d rows=%d", total, len(rows))
		}
	})

	t.Run("город сравнивается без учёта регистра", func(t *testing.T) {
		_, total, err := repo.ListForAdmin(ctx,
			attraction.AdminFilter{City: "мОсКвА"}, attraction.AdminSort{}, 1, 20)
		if err != nil {
			t.Fatalf("запрос: %v", err)
		}
		if total != 4 {
			t.Fatalf("total = %d, ждали 4", total)
		}
	})

	t.Run("поиск по проценту не превращается в «всё подряд»", func(t *testing.T) {
		// Если '%' и '_' не экранированы, они станут подстановочными
		// и шаблон поймает ещё и строки-ловушки.
		rows, total, err := repo.ListForAdmin(ctx,
			attraction.AdminFilter{Search: "100%_вход"}, attraction.AdminSort{}, 1, 20)
		if err != nil {
			t.Fatalf("запрос: %v", err)
		}
		if total != 1 || len(rows) != 1 || rows[0].Slug != "pct" {
			t.Fatalf("ждали одну строку pct, получили total=%d", total)
		}
	})

	t.Run("сортировка по числу слайдов работает в SQL", func(t *testing.T) {
		rows, _, err := repo.ListForAdmin(ctx, attraction.AdminFilter{},
			attraction.AdminSort{Field: "slides", Desc: true}, 1, 20)
		if err != nil {
			t.Fatalf("запрос: %v", err)
		}
		if len(rows) < 2 || rows[0].Slug != "gorky-park" {
			t.Fatalf("первым ждали gorky-park (6 слайдов), получили %q", rows[0].Slug)
		}
		for i := 1; i < len(rows); i++ {
			if rows[i-1].SlidesCount < rows[i].SlidesCount {
				t.Fatalf("порядок по слайдам нарушен: %d перед %d", rows[i-1].SlidesCount, rows[i].SlidesCount)
			}
		}
	})

	t.Run("общее число не ограничено страницей", func(t *testing.T) {
		rows, total, err := repo.ListForAdmin(ctx, attraction.AdminFilter{}, attraction.AdminSort{}, 1, 2)
		if err != nil {
			t.Fatalf("запрос: %v", err)
		}
		if len(rows) != 2 {
			t.Fatalf("на странице %d строк, ждали 2", len(rows))
		}
		if total != 6 {
			t.Fatalf("total = %d, ждали 6 — счёт не должен зависеть от LIMIT", total)
		}
	})

	t.Run("неизвестное поле сортировки отвергается", func(t *testing.T) {
		_, _, err := repo.ListForAdmin(ctx, attraction.AdminFilter{},
			attraction.AdminSort{Field: "; DROP TABLE attractions"}, 1, 20)
		if err == nil {
			t.Fatal("ждали ошибку на неизвестное поле сортировки")
		}
	})
}
