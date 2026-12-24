package postgres

import (
	"context"
	"errors"
	"strings"

	pnllog "github.com/PinLightTeam/pnl-pkg/logger"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db    *gorm.DB
	log   *zap.Logger
	layer string
}

func NewCategoryRepository(db *gorm.DB, log *zap.Logger) category.Repository {
	return &CategoryRepository{db: db, log: log, layer: "category_repository"}
}

func (r *CategoryRepository) Create(ctx context.Context, data *category.Category) (*category.Category, error) {
	r.log.Info("create_category in: ", pnllog.String("layer", r.layer))
	err := r.db.WithContext(ctx).Create(&data).Error
	if err != nil {
		r.log.Error("create_category err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}
	return data, nil
}

func (r *CategoryRepository) GetByName(ctx context.Context, name string) (*category.Category, error) {
	r.log.Info("get_category_by_name in: ", pnllog.String("layer", r.layer), pnllog.String("name", name))

	var obj category.Category
	err := r.db.WithContext(ctx).Where("category_name = ?", name).First(&obj).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, category.ErrCategoryNotFound(name)
		}
		r.log.Error("get_category_by_name err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}

	return &obj, nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, id uint) (*category.Category, error) {
	r.log.Info("get_category_by_id in: ", pnllog.String("layer", r.layer), zap.Uint("id", id))

	var obj category.Category
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&obj).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, category.ErrCategoryNotFound(id)
		}
		r.log.Error("get_category_by_id err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}

	return &obj, nil
}

func (r *CategoryRepository) Exist(ctx context.Context, id int) (bool, error) {
	r.log.Info("check_exist_category_by_id", pnllog.String("layer", r.layer))
	var exists bool
	err := r.db.WithContext(ctx).
		Model(&category.Category{}).
		Select("1").
		Where("id = ? AND is_active = ?", id, true).
		Limit(1).
		Find(&exists).
		Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, category.ErrCategoryNotFound(id)
		}
		r.log.Error("check_exist_category_by_id err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return false, err
	}
	return exists, nil
}

func (r *CategoryRepository) GetAll(ctx context.Context) ([]*category.Category, error) {
	r.log.Info("get_category_by_name in: ", pnllog.String("layer", r.layer))
	var objs []*category.Category
	err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&objs).Error
	if err != nil {
		r.log.Error("get_category_by_name err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}
	return objs, nil
}

// ListAll — все категории, включая выключенные: это запрос админки.
func (r *CategoryRepository) ListAll(ctx context.Context) ([]*category.Category, error) {
	r.log.Info("list_all_categories in: ", pnllog.String("layer", r.layer))

	var objs []*category.Category
	err := r.db.WithContext(ctx).Order("id").Find(&objs).Error
	if err != nil {
		r.log.Error("list_all_categories err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}
	return objs, nil
}

// Search — категории по части названия. Регистр не важен; служебные
// символы ввода экранируются, иначе '%' превратит поиск в «всё подряд».
func (r *CategoryRepository) Search(ctx context.Context, query string, limit int) ([]*category.Category, error) {
	r.log.Info("search_categories in: ", pnllog.String("layer", r.layer))

	db := r.db.WithContext(ctx).Order("category_name")

	if trimmed := strings.TrimSpace(query); trimmed != "" {
		replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
		db = db.Where(`category_name ILIKE ? ESCAPE '\'`, "%"+replacer.Replace(trimmed)+"%")
	}
	if limit > 0 {
		db = db.Limit(limit)
	}

	var objs []*category.Category
	if err := db.Find(&objs).Error; err != nil {
		r.log.Error("search_categories err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}
	return objs, nil
}

func (r *CategoryRepository) Update(ctx context.Context, data *category.Category) (*category.Category, error) {
	r.log.Info("update_category in: ", pnllog.String("layer", r.layer), zap.Uint("id", data.ID))

	// Select по полям: иначе GORM пропустит false в is_active как нулевое значение.
	err := r.db.WithContext(ctx).
		Model(&category.Category{}).
		Where("id = ?", data.ID).
		Select("category_name", "color", "icon", "is_active").
		Updates(data).Error
	if err != nil {
		r.log.Error("update_category err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return nil, err
	}

	return r.GetByID(ctx, data.ID)
}

func (r *CategoryRepository) Delete(ctx context.Context, id uint) error {
	r.log.Info("delete_category in: ", pnllog.String("layer", r.layer), zap.Uint("id", id))

	result := r.db.WithContext(ctx).Delete(&category.Category{}, id)
	if result.Error != nil {
		r.log.Error("delete_category err: ", pnllog.String("layer", r.layer), zap.Error(result.Error))
		return result.Error
	}
	if result.RowsAffected == 0 {
		return category.ErrCategoryNotFound(id)
	}
	return nil
}

// CountMarks считает метки категории, включая удалённые мягко: ссылка
// на категорию у них остаётся, и внешний ключ удалить не даст.
func (r *CategoryRepository) CountMarks(ctx context.Context, id uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Unscoped().
		Model(&mark.Mark{}).
		Where("category_id = ?", id).
		Count(&count).Error
	if err != nil {
		r.log.Error("count_marks_by_category err: ", pnllog.String("layer", r.layer), zap.Error(err))
		return 0, err
	}
	return count, nil
}
