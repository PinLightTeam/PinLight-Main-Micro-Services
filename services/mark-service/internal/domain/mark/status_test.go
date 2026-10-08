package mark

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Статус метки считается по сроку показа, а не по колонке is_ended.
//
// Почему это важно: колонку никто не пересчитывает — ни джоб, ни триггер,
// ни код сервиса. Метка создаётся с is_ended = false и остаётся такой
// навсегда, даже когда её end_at давно прошёл. Пока админ-панель читала
// колонку напрямую, завершённые метки показывались действующими.

func TestIsEndedAt(t *testing.T) {
	now := time.Date(2026, 10, 7, 12, 0, 0, 0, time.UTC)
	hour := time.Hour

	cases := []struct {
		name    string
		mark    Mark
		want    bool
		comment string
	}{
		{
			name: "срок показа истёк, колонка не обновлена",
			mark: Mark{StartAt: now.Add(-3 * hour), EndAt: now.Add(-hour)},
			want: true,
			// Ровно тот случай, из-за которого панель врала.
			comment: "колонка is_ended осталась false, но метка завершена",
		},
		{
			name:    "срок показа идёт",
			mark:    Mark{StartAt: now.Add(-hour), EndAt: now.Add(hour)},
			want:    false,
			comment: "метка действует",
		},
		{
			name:    "погашена досрочно",
			mark:    Mark{StartAt: now.Add(-hour), EndAt: now.Add(hour), IsEnded: true},
			want:    true,
			comment: "колонка значит «погашена досрочно» и перебивает срок",
		},
		{
			name:    "показ ещё не начался",
			mark:    Mark{StartAt: now.Add(hour), EndAt: now.Add(2 * hour)},
			want:    false,
			comment: "будущая метка не завершена",
		},
		{
			name: "срока показа нет",
			mark: Mark{StartAt: now.Add(-hour)},
			want: false,
			// Нулевой EndAt — «значения нет», а не «истёк в первом году»:
			// иначе такая метка выглядела бы завершённой всегда.
			comment: "нулевой EndAt завершением не считается",
		},
		{
			name:    "граница: сейчас ровно конец показа",
			mark:    Mark{StartAt: now.Add(-hour), EndAt: now},
			want:    false,
			comment: "последняя секунда показа ещё принадлежит метке",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.mark.IsEndedAt(now), tc.comment)
		})
	}
}

func TestStatus(t *testing.T) {
	hour := time.Hour

	cases := []struct {
		name string
		mark Mark
		want string
	}{
		{
			name: "истёкшая метка завершена, хотя колонка это не отражает",
			mark: Mark{StartAt: time.Now().Add(-3 * hour), EndAt: time.Now().Add(-hour)},
			want: ended,
		},
		{
			name: "действующая",
			mark: Mark{StartAt: time.Now().Add(-hour), EndAt: time.Now().Add(hour)},
			want: active,
		},
		{
			name: "ещё не начата",
			mark: Mark{StartAt: time.Now().Add(hour), EndAt: time.Now().Add(2 * hour)},
			want: notStarted,
		},
		{
			name: "погашенная досрочно считается завершённой, а не будущей",
			mark: Mark{StartAt: time.Now().Add(hour), EndAt: time.Now().Add(2 * hour), IsEnded: true},
			want: ended,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.mark.Status())
		})
	}
}
