package postgres

import (
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
)

// PgCommentAdminRepository — чтение комментариев для админ-панели.
//
// Отдельно от PgCommentRepository: тот отдаёт ленту приложения — одну
// ветку по курсору и только живые ответы в счётчике. Панели нужна
// постраничность и удалённые наравне с живыми, и смешивать это в одном
// типе значило бы тянуть ветвления в каждый публичный запрос.
type PgCommentAdminRepository struct {
	db  *gorm.DB
	log *zap.Logger
}

func NewPgCommentAdminRepository(db *gorm.DB, logger *zap.Logger) comment.AdminRepository {
	return &PgCommentAdminRepository{db: db, log: logger}
}

// scope собирает условия фильтра. Вынесено, чтобы выборка и COUNT
// считались по одним условиям — иначе пагинация разъедется.
func (r *PgCommentAdminRepository) scope(filter comment.AdminFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		db = db.Where("entity_type = ? AND entity_id = ?", filter.Entity, filter.EntityID)

		// OnlyRemoved сильнее Status: он спрашивает про решения
		// администрации, а не про состояние комментария вообще.
		switch {
		case filter.OnlyRemoved:
			db = db.Where("status = ?", comment.CommentRemoved)
		case filter.Status != "":
			db = db.Where("status = ?", filter.Status)
		}
		return db
	}
}

func (r *PgCommentAdminRepository) ListForAdmin(
	ctx context.Context,
	filter comment.AdminFilter,
	page, pageSize int,
) ([]*comment.AdminComment, int64, error) {
	r.log.Info("start PgCommentAdminRepository.ListForAdmin")

	// Сначала общее число — по фильтру и без LIMIT, иначе панель увидит
	// размер страницы вместо количества комментариев.
	var total int64
	if err := DBFromCtx(ctx, r.db).
		Model(&comment.Comment{}).
		Scopes(r.scope(filter)).
		Count(&total).Error; err != nil {
		r.log.Error("ListForAdmin count", zap.Error(err))
		return nil, 0, err
	}

	if total == 0 {
		return []*comment.AdminComment{}, 0, nil
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	// Счётчики подзапросами: JOIN с группировкой заставил бы перечислять
	// в GROUP BY все колонки комментария.
	//
	// В replies_total удалённые ответы входят намеренно — ветку панель
	// показывает целиком, иначе непонятно, на что отвечали.
	var rows []*comment.AdminComment
	err := DBFromCtx(ctx, r.db).
		Model(&comment.Comment{}).
		Select(`comments.*,
			(SELECT COUNT(*) FROM comments r WHERE r.parent_id = comments.id AND r.deleted_at IS NULL) AS replies_total,
			(SELECT COUNT(*) FROM reactions rc WHERE rc.comment_id = comments.id) AS likes_total`).
		Scopes(r.scope(filter)).
		// Старые сверху: ветка читается сверху вниз, и переворачивать
		// её здесь незачем — ответы идут за своим родителем.
		Order("comments.id ASC").
		Limit(pageSize).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		r.log.Error("ListForAdmin", zap.Error(err))
		return nil, 0, err
	}

	return rows, total, nil
}

func (r *PgCommentAdminRepository) CountForEntity(
	ctx context.Context,
	entity string,
	entityID uint,
) (int64, int64, error) {
	// Два числа одним запросом: отдельный COUNT на каждое читал бы
	// таблицу дважды ради шапки раздела.
	var row struct {
		Total   int64
		Removed int64
	}

	err := DBFromCtx(ctx, r.db).
		Model(&comment.Comment{}).
		Select("COUNT(*) AS total, COUNT(*) FILTER (WHERE status = ?) AS removed", comment.CommentRemoved).
		Where("entity_type = ? AND entity_id = ?", entity, entityID).
		Scan(&row).Error
	if err != nil {
		r.log.Error("CountForEntity", zap.Error(err))
		return 0, 0, err
	}

	return row.Total, row.Removed, nil
}
