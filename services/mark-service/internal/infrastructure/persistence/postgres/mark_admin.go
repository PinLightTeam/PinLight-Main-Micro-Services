package postgres

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/logger/sl"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

// MarkAdminRepository — чтение меток для админ-панели.
//
// Отдельно от MarkRepository: публичные запросы ходят по географии
// и времени, а панели нужен плоский список с поиском, фильтрами
// и счётчиками. Смешивать их в одном типе значило бы тянуть в каждый
// публичный запрос JOIN, который ему не нужен.
type MarkAdminRepository struct {
	db    *gorm.DB
	log   *zap.Logger
	layer string
}

func NewMarkAdminRepository(db *gorm.DB, logger *zap.Logger) mark.AdminRepository {
	return &MarkAdminRepository{
		db:    db,
		log:   logger,
		layer: "mark_admin_repository",
	}
}

// scope собирает условия фильтра. Вынесено, чтобы выборка и COUNT
// считались по одним и тем же условиям — иначе пагинация разъедется.
func (r *MarkAdminRepository) scope(filter mark.AdminFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if search := strings.TrimSpace(filter.Search); search != "" {
			// ILIKE — регистронезависимо в postgres; экранируем служебные
			// символы, иначе '%' из ввода превратит поиск в «всё подряд».
			pattern := "%" + escapeLike(search) + "%"
			db = db.Where(
				`marks.mark_name ILIKE ? ESCAPE '\' OR marks.additional_info ILIKE ? ESCAPE '\'`,
				pattern, pattern,
			)
		}
		if filter.CategoryID != 0 {
			db = db.Where("marks.category_id = ?", filter.CategoryID)
		}
		if filter.UserID != 0 {
			db = db.Where("marks.user_id = ?", filter.UserID)
		}
		if filter.IsEnded != nil {
			db = db.Where("marks.is_ended = ?", *filter.IsEnded)
		}
		return db
	}
}

// escapeLike обезвреживает подстановочные символы в пользовательском вводе.
//
// Сам backslash тоже удваивается, и это не формальность: при ESCAPE '\'
// одиночный backslash из ввода экранирует следующий символ, поэтому поиск
// «C:\x» не находил текст «C:\x», а ввод, оканчивающийся на
// backslash, давал недопустимый паттерн. NewReplacer не перечитывает
// уже подставленное, поэтому порядок правил на результат не влияет.
func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}

func (r *MarkAdminRepository) ListForAdmin(
	ctx context.Context,
	filter mark.AdminFilter,
	sort mark.AdminSort,
	page, pageSize int,
) ([]*mark.AdminMark, int64, error) {
	r.log.Info("list_marks_for_admin", sl.String("layer", r.layer))

	// Сначала общее число — оно считается по фильтру без LIMIT,
	// иначе панель увидит размер страницы вместо количества меток.
	var total int64
	if err := r.db.WithContext(ctx).
		Model(&mark.Mark{}).
		Scopes(r.scope(filter)).
		Where("marks.deleted_at IS NULL").
		Count(&total).Error; err != nil {
		r.log.Error("list_marks_for_admin count", sl.String("layer", r.layer), zap.Error(err))
		return nil, 0, err
	}

	if total == 0 {
		return []*mark.AdminMark{}, 0, nil
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	column, ok := sort.SortExpression()
	if !ok {
		return nil, 0, mark.ErrUnknownSortField(sort.Field)
	}

	direction := "ASC"
	if sort.Desc {
		direction = "DESC"
	}

	// Лайки подтягиваются подзапросом: JOIN с группировкой заставил бы
	// перечислять в GROUP BY все колонки метки.
	query := r.db.WithContext(ctx).
		Model(&mark.Mark{}).
		Select("marks.*, (SELECT COUNT(*) FROM reactions WHERE reactions.mark_id = marks.id) AS likes_total").
		Scopes(r.scope(filter)).
		Where("marks.deleted_at IS NULL").
		Preload("Category")

	// Сортировка по названию категории живёт в соседней таблице —
	// подключаем её только когда она нужна.
	if column == "category_name" {
		query = query.Joins("LEFT JOIN categories ON categories.id = marks.category_id").
			Select("marks.*, categories.category_name AS category_name, (SELECT COUNT(*) FROM reactions WHERE reactions.mark_id = marks.id) AS likes_total")
	}

	// column пришёл из белого списка, а не из запроса — подставлять его
	// в ORDER BY безопасно; плейсхолдер для имени колонки невозможен.
	var rows []*mark.AdminMark
	err := query.
		Order(column + " " + direction).
		// Вторичный ключ: без него строки с одинаковым значением
		// меняются местами между страницами.
		Order("marks.id DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		r.log.Error("list_marks_for_admin", sl.String("layer", r.layer), zap.Error(err))
		return nil, 0, err
	}

	return rows, total, nil
}

func (r *MarkAdminRepository) GetForAdmin(ctx context.Context, id uint) (*mark.AdminMark, error) {
	r.log.Info("get_mark_for_admin", sl.String("layer", r.layer), zap.Uint("mark_id", id))

	var row mark.AdminMark
	err := r.db.WithContext(ctx).
		Model(&mark.Mark{}).
		Select("marks.*, (SELECT COUNT(*) FROM reactions WHERE reactions.mark_id = marks.id) AS likes_total").
		Where("marks.id = ? AND marks.deleted_at IS NULL", id).
		Preload("Category").
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, mark.ErrMarkNotFound(id)
		}
		r.log.Error("get_mark_for_admin", sl.String("layer", r.layer), zap.Error(err))
		return nil, err
	}

	return &row, nil
}
