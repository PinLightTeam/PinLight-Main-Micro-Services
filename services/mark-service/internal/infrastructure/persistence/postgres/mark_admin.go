package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	pnllog "github.com/PinLightTeam/pnl-pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"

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
		// Завершённость считается по сроку показа, а не по колонке
		// is_ended: её никто не пересчитывает, поэтому метка с истёкшим
		// end_at остаётся в ней действующей. Колонка значит «погашена
		// досрочно» и входит в условие как одно из двух оснований.
		//
		// Нулевой end_at (значения нет) завершением не считается — иначе
		// такая метка попадала бы в завершённые за компанию с истёкшими.
		if filter.IsEnded != nil {
			const expired = "(marks.is_ended OR (marks.end_at IS NOT NULL AND marks.end_at <> ? AND marks.end_at < ?))"
			now := time.Now().UTC()
			if *filter.IsEnded {
				db = db.Where(expired, zeroTime, now)
			} else {
				db = db.Where("NOT "+expired, zeroTime, now)
			}
		}
		if filter.IsHidden != nil {
			db = db.Where("marks.is_hidden = ?", *filter.IsHidden)
		}
		return db
	}
}

// zeroTime — нулевое время Go в том виде, в каком его пишет gorm. Метки
// без срока показа хранят именно его, а не NULL, и сравнение с ним
// отделяет «срока нет» от «срок истёк».
var zeroTime = time.Time{}

// deletedScope решает, попадают ли в выборку удалённые метки. Soft delete
// gorm отсекает их сам, поэтому «показать удалённые» требует Unscoped —
// и тогда условие на deleted_at приходится ставить руками.
func deletedScope(filter mark.AdminFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		switch {
		case filter.OnlyDeleted:
			return db.Unscoped().Where("marks.deleted_at IS NOT NULL")
		case filter.IncludeDeleted:
			return db.Unscoped()
		default:
			return db.Where("marks.deleted_at IS NULL")
		}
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
	r.log.Info("list_marks_for_admin", pnllog.String("layer", r.layer))

	// Сначала общее число — оно считается по фильтру без LIMIT,
	// иначе панель увидит размер страницы вместо количества меток.
	var total int64
	if err := r.db.WithContext(ctx).
		Model(&mark.Mark{}).
		Scopes(r.scope(filter), deletedScope(filter)).
		Count(&total).Error; err != nil {
		r.log.Error("list_marks_for_admin count", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, 0, err
	}

	if total == 0 {
		return []*mark.AdminMark{}, 0, nil
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	column, desc, ok := sort.SortExpression()
	if !ok {
		return nil, 0, mark.ErrUnknownSortField(sort.Field)
	}

	direction := "ASC"
	if desc {
		direction = "DESC"
	}

	// Лайки подтягиваются подзапросом: JOIN с группировкой заставил бы
	// перечислять в GROUP BY все колонки метки.
	query := r.db.WithContext(ctx).
		Model(&mark.Mark{}).
		Select("marks.*, (SELECT COUNT(*) FROM reactions WHERE reactions.mark_id = marks.id) AS likes_total").
		Scopes(r.scope(filter), deletedScope(filter)).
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
		r.log.Error("list_marks_for_admin", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, 0, err
	}

	return rows, total, nil
}

func (r *MarkAdminRepository) GetForAdmin(ctx context.Context, id uint) (*mark.AdminMark, error) {
	r.log.Info("get_mark_for_admin", pnllog.String("layer", r.layer), zap.Uint("mark_id", id))

	// Unscoped: удалённую метку карточка тоже должна показать — иначе
	// после удаления в панели не видно, что можно восстановить.
	var row mark.AdminMark
	err := r.db.WithContext(ctx).
		Unscoped().
		Model(&mark.Mark{}).
		Select("marks.*, (SELECT COUNT(*) FROM reactions WHERE reactions.mark_id = marks.id) AS likes_total").
		Where("marks.id = ?", id).
		Preload("Category").
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, mark.ErrMarkNotFound(id)
		}
		r.log.Error("get_mark_for_admin", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}

	return &row, nil
}

// SetHidden снимает метку с карты или возвращает обратно.
//
// Пишется одна колонка через Update, а не Save целой модели: иначе
// пришлось бы сначала вычитать метку, и параллельная правка автора
// затёрлась бы значениями, прочитанными до неё.
func (r *MarkAdminRepository) UpdateContent(ctx context.Context, id uint, name, description string) error {
	result := r.db.WithContext(ctx).Model(&mark.Mark{}).Where("id = ?", id).
		Updates(map[string]any{"mark_name": name, "additional_info": description})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		item, err := r.GetForAdmin(ctx, id)
		if err != nil {
			return err
		}
		if item.IsDeleted() {
			return mark.ErrMarkDeleted(id)
		}
	}
	return nil
}

func (r *MarkAdminRepository) SetHidden(ctx context.Context, id uint, hidden bool) error {
	r.log.Info("set_mark_hidden",
		pnllog.String("layer", r.layer), zap.Uint("mark_id", id), zap.Bool("hidden", hidden))

	return r.updateOne(ctx, id, map[string]any{"is_hidden": hidden}, "set_mark_hidden")
}

// SoftDelete убирает метку из выборок, сохраняя данные.
//
// deleted_at ставится явным Update, а не Delete: Delete на уже удалённой
// метке не находит строку (soft delete отсекает её сам) и сообщил бы
// «метки нет» вместо «уже удалена».
func (r *MarkAdminRepository) SoftDelete(ctx context.Context, id uint) error {
	r.log.Info("soft_delete_mark", pnllog.String("layer", r.layer), zap.Uint("mark_id", id))

	return r.updateOne(ctx, id, map[string]any{"deleted_at": time.Now().UTC()}, "soft_delete_mark")
}

// Restore возвращает удалённую метку. Повторный вызов на неудалённой
// метке ничего не меняет и ошибкой не считается: результат тот же.
func (r *MarkAdminRepository) Restore(ctx context.Context, id uint) error {
	r.log.Info("restore_mark", pnllog.String("layer", r.layer), zap.Uint("mark_id", id))

	return r.updateOne(ctx, id, map[string]any{"deleted_at": nil}, "restore_mark")
}

// updateOne пишет колонки одной метки, удалённую в том числе.
//
// Unscoped обязателен: без него soft delete отсекает удалённые строки,
// и восстановить метку стало бы нечем. UpdatedAt обновляется вместе с
// колонками — map обходит хуки gorm, которые сделали бы это сами.
func (r *MarkAdminRepository) updateOne(ctx context.Context, id uint, columns map[string]any, op string) error {
	values := make(map[string]any, len(columns)+1)
	for key, value := range columns {
		values[key] = value
	}
	values["updated_at"] = time.Now().UTC()

	result := r.db.WithContext(ctx).
		Unscoped().
		Model(&mark.Mark{}).
		Where("id = ?", id).
		Updates(values)
	if result.Error != nil {
		r.log.Error(op, pnllog.String("layer", r.layer), zap.Error(result.Error))
		return result.Error
	}
	if result.RowsAffected == 0 {
		return mark.ErrMarkNotFound(id)
	}
	return nil
}
