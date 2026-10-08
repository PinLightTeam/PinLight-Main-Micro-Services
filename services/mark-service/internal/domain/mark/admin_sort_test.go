package mark

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Порядок строк в списке панели.
//
// Направление отдаёт SortExpression, а не вычисляется из Desc: у пустого
// поля порядок «новые сверху», а нулевое значение Desc — это false, то
// есть ASC. Пока направление считали по Desc, список по умолчанию
// начинался с самых старых меток.
func TestSortExpression(t *testing.T) {
	cases := []struct {
		name       string
		sort       AdminSort
		wantColumn string
		wantDesc   bool
		wantOK     bool
	}{
		{
			name:       "по умолчанию новые сверху",
			sort:       AdminSort{},
			wantColumn: "marks.created_at",
			wantDesc:   true,
			wantOK:     true,
		},
		{
			name:       "явный выбор поля: направление берётся у запроса",
			sort:       AdminSort{Field: "likes"},
			wantColumn: "likes_total",
			wantDesc:   false,
			wantOK:     true,
		},
		{
			name:       "по убыванию, когда попросили",
			sort:       AdminSort{Field: "likes", Desc: true},
			wantColumn: "likes_total",
			wantDesc:   true,
			wantOK:     true,
		},
		{
			name: "сортировка по дате создания по возрастанию остаётся возможной",
			// Пустое поле значит «порядок по умолчанию», а явный createdAt —
			// выбор пользователя, и переворачивать его нельзя.
			sort:       AdminSort{Field: "createdAt"},
			wantColumn: "marks.created_at",
			wantDesc:   false,
			wantOK:     true,
		},
		{
			name:   "неизвестное поле отвергается",
			sort:   AdminSort{Field: "whatever"},
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			column, desc, ok := tc.sort.SortExpression()

			assert.Equal(t, tc.wantOK, ok)
			if !tc.wantOK {
				return
			}
			assert.Equal(t, tc.wantColumn, column)
			assert.Equal(t, tc.wantDesc, desc)
		})
	}
}
