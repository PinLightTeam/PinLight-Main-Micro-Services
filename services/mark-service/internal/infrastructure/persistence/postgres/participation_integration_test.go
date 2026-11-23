package postgres

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/database/dbtest"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/types"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/participation"
)

func TestIntegrationParticipationSchema(t *testing.T) {
	db := dbtest.Open(t, "rtm_marks")
	require.NoError(t, db.AutoMigrate(&mark.Mark{}, &category.Category{},
		&participation.Participation{}, &participation.Participant{}))

	// Все данные, включая собственную категорию, удаляются даже при падении subtest.
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { assert.NoError(t, tx.Rollback().Error) })

	cat := category.Category{CategoryName: "participation-test-" + uuid.NewString(), Color: "#123456"}
	require.NoError(t, tx.Create(&cat).Error)
	owner := uint(900_000_000 + rand.IntN(1_000_000))
	now := time.Now().UTC().Truncate(time.Second)
	newMark := func(kind mark.Kind) *mark.Mark {
		m := &mark.Mark{
			MarkName: "participation schema test", UserID: owner, UserName: "test",
			CategoryID: cat.ID, Kind: kind, StartAt: now, EndAt: now.Add(time.Hour),
			Geom: types.Point{Point: orb.Point{37.6, 55.7}}, Geohash: "ucfv0",
		}
		require.NoError(t, tx.Create(m).Error)
		return m
	}
	place, event, otherEvent := newMark(""), newMark(mark.KindParticipation), newMark(mark.KindParticipation)
	settings := participation.Participation{MarkID: event.ID, Capacity: 8, MeetingAt: now.Add(time.Hour)}
	otherSettings := participation.Participation{MarkID: otherEvent.ID, Capacity: 2, MeetingAt: now.Add(time.Hour)}
	// Omit проверяет именно DEFAULT в PostgreSQL, а не только подстановку GORM.
	require.NoError(t, tx.Omit("Status").Create(&settings).Error)
	require.NoError(t, tx.Create(&otherSettings).Error)
	people := []participation.Participant{
		{MarkID: event.ID, UserID: owner + 1, Status: participation.ParticipantPending},
		{MarkID: event.ID, UserID: owner + 2, Status: participation.ParticipantConfirmed},
		{MarkID: otherEvent.ID, UserID: owner + 1, Status: participation.ParticipantConfirmed},
	}
	require.NoError(t, tx.Create(&people).Error)

	count := func(t *testing.T, model any, markID uint) int64 {
		t.Helper()
		var n int64
		require.NoError(t, tx.Unscoped().Model(model).Where("mark_id = ?", markID).Count(&n).Error)
		return n
	}
	reject := func(t *testing.T, write func() error) error {
		t.Helper()
		// PostgreSQL после ошибки требует rollback; откатываем и неожиданно успешную запись.
		require.NoError(t, tx.SavePoint("invalid_participation").Error)
		err := write()
		require.NoError(t, tx.RollbackTo("invalid_participation").Error)
		require.NoError(t, tx.Exec("RELEASE SAVEPOINT invalid_participation").Error)
		require.Error(t, err)
		return err
	}

	t.Run("defaults and GORM associations", func(t *testing.T) {
		var stored mark.Mark
		require.NoError(t, tx.First(&stored, place.ID).Error)
		assert.Equal(t, mark.KindPlace, stored.Kind)
		assert.Zero(t, count(t, &participation.Participation{}, place.ID))

		// При исключении поля из INSERT default place должен применить сам PostgreSQL.
		defaultMark := *place
		defaultMark.Model = gorm.Model{}
		require.NoError(t, tx.Omit("Kind").Create(&defaultMark).Error)
		var storedDefault mark.Mark
		require.NoError(t, tx.First(&storedDefault, defaultMark.ID).Error)
		assert.Equal(t, mark.KindPlace, storedDefault.Kind)

		var loaded participation.Participation
		require.NoError(t, tx.Preload("Mark").Preload("Participants").First(&loaded, "mark_id = ?", event.ID).Error)
		assert.Equal(t, participation.StatusOpen, loaded.Status)
		assert.Equal(t, event.ID, loaded.Mark.ID)
		assert.Equal(t, mark.KindParticipation, loaded.Mark.Kind)
		assert.Len(t, loaded.Participants, 2)
	})

	t.Run("one settings row per mark", func(t *testing.T) {
		err := reject(t, func() error {
			duplicate := participation.Participation{MarkID: event.ID, Capacity: 3, MeetingAt: now}
			return tx.Create(&duplicate).Error
		})
		assert.ErrorIs(t, err, gorm.ErrDuplicatedKey)
		assert.EqualValues(t, 1, count(t, &participation.Participation{}, event.ID))
		assert.EqualValues(t, 1, count(t, &participation.Participation{}, otherEvent.ID))
	})

	t.Run("unique participant per mark and user", func(t *testing.T) {
		err := reject(t, func() error {
			duplicate := participation.Participant{MarkID: event.ID, UserID: owner + 1, Status: participation.ParticipantConfirmed}
			return tx.Create(&duplicate).Error
		})
		assert.ErrorIs(t, err, gorm.ErrDuplicatedKey)
		assert.EqualValues(t, 2, count(t, &participation.Participant{}, event.ID))
		assert.EqualValues(t, 1, count(t, &participation.Participant{}, otherEvent.ID), "тот же пользователь в другом наборе допустим")
	})

	t.Run("mark kind check", func(t *testing.T) {
		for _, kind := range []string{"unknown", ""} {
			err := reject(t, func() error {
				return tx.Model(&mark.Mark{}).Where("id = ?", place.ID).UpdateColumn("kind", kind).Error
			})
			assert.ErrorIs(t, err, gorm.ErrCheckConstraintViolated)
		}
	})

	t.Run("positive capacity check", func(t *testing.T) {
		for _, capacity := range []int{0, -1} {
			err := reject(t, func() error {
				return tx.Model(&participation.Participation{}).Where("mark_id = ?", event.ID).
					UpdateColumn("capacity", capacity).Error
			})
			assert.ErrorIs(t, err, gorm.ErrCheckConstraintViolated)
		}
	})

	t.Run("settings status check", func(t *testing.T) {
		for _, status := range []participation.Status{participation.StatusOpen, participation.StatusClosed} {
			require.NoError(t, tx.Model(&participation.Participation{}).Where("mark_id = ?", event.ID).
				UpdateColumn("status", status).Error)
			var stored participation.Participation
			require.NoError(t, tx.First(&stored, "mark_id = ?", event.ID).Error)
			assert.Equal(t, status, stored.Status)
		}
		for _, status := range []string{"full", "unknown", ""} {
			err := reject(t, func() error {
				return tx.Model(&participation.Participation{}).Where("mark_id = ?", event.ID).
					UpdateColumn("status", status).Error
			})
			assert.ErrorIs(t, err, gorm.ErrCheckConstraintViolated)
		}
	})

	t.Run("participant status check", func(t *testing.T) {
		for _, status := range []participation.ParticipantStatus{
			participation.ParticipantPending, participation.ParticipantConfirmed,
			participation.ParticipantRejected, participation.ParticipantCancelled,
		} {
			require.NoError(t, tx.Model(&participation.Participant{}).
				Where("mark_id = ? AND user_id = ?", event.ID, owner+1).UpdateColumn("status", status).Error)
			var stored participation.Participant
			require.NoError(t, tx.First(&stored, "mark_id = ? AND user_id = ?", event.ID, owner+1).Error)
			assert.Equal(t, status, stored.Status)
		}
		for _, status := range []participation.ParticipantStatus{"full", "open", ""} {
			err := reject(t, func() error {
				person := participation.Participant{MarkID: event.ID, UserID: owner + 3, Status: status}
				return tx.Create(&person).Error
			})
			assert.ErrorIs(t, err, gorm.ErrCheckConstraintViolated)
		}
		err := reject(t, func() error {
			person := participation.Participant{MarkID: event.ID, UserID: owner + 3}
			return tx.Omit("Status").Create(&person).Error
		})
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "23502", pgErr.Code, "статус обязателен и не имеет DEFAULT")
	})

	t.Run("participant requires settings", func(t *testing.T) {
		err := reject(t, func() error {
			person := participation.Participant{MarkID: place.ID, UserID: owner + 1, Status: participation.ParticipantPending}
			return tx.Create(&person).Error
		})
		assert.ErrorIs(t, err, gorm.ErrForeignKeyViolated)
	})

	t.Run("settings require mark", func(t *testing.T) {
		// Используем выданный PostgreSQL ID, а не потенциально существующий случайный.
		missing := newMark(mark.KindParticipation)
		require.NoError(t, tx.Unscoped().Delete(missing).Error)
		err := reject(t, func() error {
			orphan := participation.Participation{MarkID: missing.ID, Capacity: 2, MeetingAt: now}
			return tx.Create(&orphan).Error
		})
		assert.ErrorIs(t, err, gorm.ErrForeignKeyViolated)
	})

	t.Run("soft delete preserves and hard delete cascades", func(t *testing.T) {
		require.NoError(t, tx.Delete(event).Error)
		var deleted mark.Mark
		assert.ErrorIs(t, tx.First(&deleted, event.ID).Error, gorm.ErrRecordNotFound)
		require.NoError(t, tx.Unscoped().First(&deleted, event.ID).Error)
		assert.True(t, deleted.DeletedAt.Valid)
		assert.EqualValues(t, 1, count(t, &participation.Participation{}, event.ID))
		assert.EqualValues(t, 2, count(t, &participation.Participant{}, event.ID))

		require.NoError(t, tx.Unscoped().Delete(event).Error)
		assert.ErrorIs(t, tx.Unscoped().First(&mark.Mark{}, event.ID).Error, gorm.ErrRecordNotFound)
		assert.Zero(t, count(t, &participation.Participation{}, event.ID))
		assert.Zero(t, count(t, &participation.Participant{}, event.ID))
		assert.EqualValues(t, 1, count(t, &participation.Participation{}, otherEvent.ID))
		assert.EqualValues(t, 1, count(t, &participation.Participant{}, otherEvent.ID))
	})

	t.Run("deleting settings cascades only participants", func(t *testing.T) {
		require.NoError(t, tx.Delete(&otherSettings).Error)
		assert.Zero(t, count(t, &participation.Participation{}, otherEvent.ID))
		assert.Zero(t, count(t, &participation.Participant{}, otherEvent.ID))
		require.NoError(t, tx.First(&mark.Mark{}, otherEvent.ID).Error)
	})
}
