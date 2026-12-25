package postgres

import (
	"context"
	"strings"

	pnllog "github.com/PinLightTeam/pnl-pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/attraction"
)

// AttractionAdminRepository — чтение достопримечательностей для админ-панели.
//
// Отдельно от PgAttractionRepostiroty: тот отдаёт карте опубликованные
// объекты одного города и подтягивает слайды целиком. Панели нужен плоский
// список всех статусов с поиском, постраничностью и числом слайдов —
// смешивать это в одном типе значило бы тянуть лишний JOIN в каждый
// публичный запрос.
type AttractionAdminRepository struct {
	db    *gorm.DB
	log   *zap.Logger
	layer string
}

func NewAttractionAdminRepository(db *gorm.DB, logger *zap.Logger) attraction.AdminRepository {
	return &AttractionAdminRepository{
		db:    db,
		log:   logger,
		layer: "attraction_admin_repository",
	}
}

// scope собирает условия фильтра. Вынесено, чтобы выборка и COUNT
// считались по одним и тем же условиям — иначе пагинация разъедется.
func (r *AttractionAdminRepository) scope(filter attraction.AdminFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if search := strings.TrimSpace(filter.Search); search != "" {
			// ILIKE — регистронезависимо в postgres; экранируем служебные
			// символы, иначе '%' из ввода превратит поиск в «всё подряд».
			pattern := "%" + escapeLike(search) + "%"
			db = db.Where(
				`attractions.name ILIKE ? ESCAPE '\' OR attractions.slug ILIKE ? ESCAPE '\'`,
				pattern, pattern,
			)
		}
		// Город и категория — значения из справочника, поэтому сравниваются
		// целиком. Регистр при этом не важен: панель присылает то, что
		// выбрал пользователь в списке.
		if city := strings.TrimSpace(filter.City); city != "" {
			db = db.Where("LOWER(attractions.city) = LOWER(?)", city)
		}
		if category := strings.TrimSpace(filter.Category); category != "" {
			db = db.Where("LOWER(attractions.category) = LOWER(?)", category)
		}
		if filter.Status != "" {
			db = db.Where("attractions.status = ?", filter.Status)
		}
		return db
	}
}

func (r *AttractionAdminRepository) ListForAdmin(
	ctx context.Context,
	filter attraction.AdminFilter,
	sort attraction.AdminSort,
	page, pageSize int,
) ([]*attraction.AdminAttraction, int64, error) {
	r.log.Info("list_attractions_for_admin", pnllog.String("layer", r.layer))

	// Сначала общее число — оно считается по фильтру без LIMIT, иначе
	// панель увидит размер страницы вместо количества объектов.
	var total int64
	if err := r.db.WithContext(ctx).
		Model(&attraction.Model{}).
		Scopes(r.scope(filter)).
		Where("attractions.deleted_at IS NULL").
		Count(&total).Error; err != nil {
		r.log.Error("list_attractions_for_admin count", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, 0, err
	}

	if total == 0 {
		return []*attraction.AdminAttraction{}, 0, nil
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	column, ok := sort.SortExpression()
	if !ok {
		return nil, 0, attraction.ErrUnknownSortField(sort.Field)
	}

	direction := "ASC"
	if sort.Desc {
		direction = "DESC"
	}

	// Число слайдов — подзапросом: JOIN с группировкой заставил бы
	// перечислять в GROUP BY все колонки объекта, включая geometry.
	const slidesCount = `(SELECT COUNT(*) FROM attraction_slides
		WHERE attraction_slides.attraction_id = attractions.id) AS slides_count`

	// column пришёл из белого списка, а не из запроса — подставлять его
	// в ORDER BY безопасно; плейсхолдер для имени колонки невозможен.
	var rows []*attraction.AdminAttraction
	err := r.db.WithContext(ctx).
		Model(&attraction.Model{}).
		Select("attractions.*, " + slidesCount).
		Scopes(r.scope(filter)).
		Where("attractions.deleted_at IS NULL").
		Order(column + " " + direction).
		// Вторичный ключ: без него строки с одинаковым значением
		// меняются местами между страницами.
		Order("attractions.id DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		r.log.Error("list_attractions_for_admin", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, 0, err
	}

	return rows, total, nil
}
