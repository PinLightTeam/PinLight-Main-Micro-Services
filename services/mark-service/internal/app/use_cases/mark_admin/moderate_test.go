package mark_admin

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

// Сценарии модерации меток. База не нужна: порт Moderator подменяется
// фейком, а проверять надо правила — какие переходы разрешены и что
// попадает в репозиторий.

// fakeModerator — реализация Moderator под тесты. Поля публичные для
// теста, настраиваются на месте.
type fakeModerator struct {
	item *mark.AdminMark
	err  error

	// Что и сколько раз записали. Нужны, чтобы поймать лишнюю запись:
	// повторный вызов с тем же состоянием не должен доходить до базы.
	hiddenCalls  []bool
	deleteCalls  int
	restoreCalls int
}

func (f *fakeModerator) GetForAdmin(_ context.Context, _ uint) (*mark.AdminMark, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.item, nil
}

func (f *fakeModerator) SetHidden(_ context.Context, _ uint, hidden bool) error {
	f.hiddenCalls = append(f.hiddenCalls, hidden)
	f.item.IsHidden = hidden
	return nil
}

func (f *fakeModerator) SoftDelete(_ context.Context, _ uint) error {
	f.deleteCalls++
	f.item.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
	return nil
}

func (f *fakeModerator) Restore(_ context.Context, _ uint) error {
	f.restoreCalls++
	f.item.DeletedAt = gorm.DeletedAt{}
	return nil
}

// activeMark — действующая метка: срок показа идёт.
func activeMark() *mark.AdminMark {
	now := time.Now()
	return &mark.AdminMark{
		Mark: mark.Mark{
			Model:   gorm.Model{ID: 7},
			StartAt: now.Add(-time.Hour),
			EndAt:   now.Add(time.Hour),
		},
	}
}

func TestSetHidden(t *testing.T) {
	t.Run("снимает метку с карты и отдаёт её в новом состоянии", func(t *testing.T) {
		fake := &fakeModerator{item: activeMark()}

		res, err := NewSetHiddenHandler(fake, zap.NewNop()).Handle(context.Background(), 7, true)

		require.NoError(t, err)
		assert.True(t, res.IsHidden)
		assert.Equal(t, []bool{true}, fake.hiddenCalls)
		// Скрытие не завершает метку: срок показа идёт своим чередом.
		assert.False(t, res.IsEnded)
		assert.Equal(t, StatusActive, res.Status)
	})

	t.Run("возвращает метку на карту", func(t *testing.T) {
		item := activeMark()
		item.IsHidden = true
		fake := &fakeModerator{item: item}

		res, err := NewSetHiddenHandler(fake, zap.NewNop()).Handle(context.Background(), 7, false)

		require.NoError(t, err)
		assert.False(t, res.IsHidden)
		assert.Equal(t, []bool{false}, fake.hiddenCalls)
	})

	t.Run("повторный вызов до базы не доходит", func(t *testing.T) {
		item := activeMark()
		item.IsHidden = true
		fake := &fakeModerator{item: item}

		res, err := NewSetHiddenHandler(fake, zap.NewNop()).Handle(context.Background(), 7, true)

		// Состояние уже такое, какое просили: ошибки нет, результат тот же,
		// но лишней записи в базу быть не должно.
		require.NoError(t, err)
		assert.True(t, res.IsHidden)
		assert.Empty(t, fake.hiddenCalls)
	})

	t.Run("удалённую метку скрыть нельзя", func(t *testing.T) {
		item := activeMark()
		item.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
		fake := &fakeModerator{item: item}

		_, err := NewSetHiddenHandler(fake, zap.NewNop()).Handle(context.Background(), 7, true)

		// Удалённой метки нет ни в одной выборке — скрывать нечего.
		// Молча менять флаг нельзя: она восстановилась бы видимой,
		// хотя панель показала бы её скрытой.
		require.Error(t, err)
		assert.Empty(t, fake.hiddenCalls)
	})

	t.Run("истёкшая метка отдаётся завершённой", func(t *testing.T) {
		now := time.Now()
		fake := &fakeModerator{item: &mark.AdminMark{Mark: mark.Mark{
			Model:   gorm.Model{ID: 7},
			StartAt: now.Add(-3 * time.Hour),
			EndAt:   now.Add(-time.Hour),
		}}}

		res, err := NewSetHiddenHandler(fake, zap.NewNop()).Handle(context.Background(), 7, true)

		// Колонка is_ended осталась false, но статус считается по сроку.
		require.NoError(t, err)
		assert.True(t, res.IsEnded)
		assert.Equal(t, StatusEnded, res.Status)
	})
}

func TestDelete(t *testing.T) {
	t.Run("удаляет метку", func(t *testing.T) {
		fake := &fakeModerator{item: activeMark()}

		require.NoError(t, NewDeleteHandler(fake, zap.NewNop()).Handle(context.Background(), 7))
		assert.Equal(t, 1, fake.deleteCalls)
	})

	t.Run("повторное удаление ошибкой не считается", func(t *testing.T) {
		item := activeMark()
		item.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
		fake := &fakeModerator{item: item}

		// Результат тот же, что и просили, поэтому отвечаем успехом —
		// но второй раз в базу не идём.
		require.NoError(t, NewDeleteHandler(fake, zap.NewNop()).Handle(context.Background(), 7))
		assert.Zero(t, fake.deleteCalls)
	})
}

func TestRestore(t *testing.T) {
	t.Run("возвращает удалённую метку, не снимая скрытие", func(t *testing.T) {
		item := activeMark()
		item.IsHidden = true
		item.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
		fake := &fakeModerator{item: item}

		res, err := NewRestoreHandler(fake, zap.NewNop()).Handle(context.Background(), 7)

		require.NoError(t, err)
		assert.Equal(t, 1, fake.restoreCalls)
		assert.False(t, res.IsDeleted)
		// Скрытие ставили отдельным решением — восстановление его
		// не отменяет.
		assert.True(t, res.IsHidden)
	})

	t.Run("восстановленная метка может оказаться уже завершённой", func(t *testing.T) {
		now := time.Now()
		fake := &fakeModerator{item: &mark.AdminMark{Mark: mark.Mark{
			Model:   gorm.Model{ID: 7, DeletedAt: gorm.DeletedAt{Time: now, Valid: true}},
			StartAt: now.Add(-3 * time.Hour),
			EndAt:   now.Add(-time.Hour),
		}}}

		res, err := NewRestoreHandler(fake, zap.NewNop()).Handle(context.Background(), 7)

		// Поэтому ответ собирается из перечитанной метки, а не из того,
		// что было известно до восстановления.
		require.NoError(t, err)
		assert.True(t, res.IsEnded)
		assert.Equal(t, StatusEnded, res.Status)
	})
}
