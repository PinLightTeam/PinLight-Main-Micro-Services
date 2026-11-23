package postgres

import (
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(734920157)").Error; err != nil {
			return err
		}
		if tx.Migrator().HasTable("moderator_cases") && !tx.Migrator().HasTable("moderation_cases") {
			if err := tx.Migrator().RenameTable("moderator_cases", "moderation_cases"); err != nil {
				return err
			}
		}
		if err := tx.AutoMigrate(&cases.Model{}, &cases.QueueItem{}, &cases.Report{}); err != nil {
			return err
		}
		if err := tx.Model(&cases.Model{}).Where("entity_type = ?", "mark_action").Update("entity_type", cases.EntityMark).Error; err != nil {
			return err
		}
		// Preserve legacy IDs and snapshots; only unassigned intake leaves the live case list.
		if err := tx.Exec(`INSERT INTO moderation_queue (created_at, updated_at, entity_type, entity_id, author_id, snapshot, reports_count, case_id)
			SELECT DISTINCT ON (entity_type, entity_id) created_at, updated_at, entity_type, entity_id, author_id, snapshot, 0,
			CASE WHEN status = 'new' AND moderator_id IS NULL THEN NULL ELSE id END
			FROM moderation_cases WHERE deleted_at IS NULL
			ORDER BY entity_type, entity_id, (status = 'pending') DESC, created_at DESC, id DESC
			ON CONFLICT (entity_type, entity_id) DO NOTHING`).Error; err != nil {
			return err
		}
		return tx.Where("status = ? AND moderator_id IS NULL", cases.New).Delete(&cases.Model{}).Error
	})
}
