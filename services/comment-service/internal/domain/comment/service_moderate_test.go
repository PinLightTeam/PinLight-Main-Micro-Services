package comment

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Модерация комментариев: снятие администрацией и возврат.
//
// Главное здесь — след решения. Удаление автором и снятие модератором
// читателю выглядят одинаково, но панель обязана их различать: иначе
// по жалобе на саму модерацию не с кого спросить.

// fakeCommentRepo — Repository под тесты. Хранит один комментарий,
// запоминает, что в него записали.
type fakeCommentRepo struct {
	item *Comment
	err  error

	updates int
}

func (f *fakeCommentRepo) Create(_ context.Context, c *Comment) (*Comment, error) {
	return c, nil
}

func (f *fakeCommentRepo) GetByID(_ context.Context, _ uint) (*Comment, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.item, nil
}

func (f *fakeCommentRepo) GetComments(_ context.Context, _ CommentFilter) ([]*Comment, bool, error) {
	return nil, false, nil
}

func (f *fakeCommentRepo) Update(_ context.Context, c *Comment) (*Comment, error) {
	f.updates++
	f.item = c
	return c, nil
}

func newService(item *Comment) (*Service, *fakeCommentRepo) {
	repo := &fakeCommentRepo{item: item}
	return NewService(repo, nil, zap.NewNop()), repo
}

func activeComment() *Comment {
	return &Comment{
		Model:    gorm.Model{ID: 7},
		UserID:   42,
		Username: "author",
		Content:  "исходный текст",
		Status:   CommentActive,
	}
}

func TestRemoveByModerator(t *testing.T) {
	t.Run("снимает комментарий и оставляет след", func(t *testing.T) {
		svc, repo := newService(activeComment())

		res, err := svc.RemoveByModerator(context.Background(), 93, 7)

		require.NoError(t, err)
		assert.Equal(t, CommentRemoved, res.Status)
		assert.Equal(t, ModeratorDeletedContent, res.Content)
		// Кто и когда — иначе по жалобе на модерацию спросить не с кого.
		require.NotNil(t, res.RemovedByUserID)
		assert.Equal(t, uint(93), *res.RemovedByUserID)
		require.NotNil(t, res.RemovedAt)
		assert.Equal(t, 1, repo.updates)
	})

	t.Run("исходный текст сохраняется для возврата", func(t *testing.T) {
		svc, _ := newService(activeComment())

		res, err := svc.RemoveByModerator(context.Background(), 93, 7)

		require.NoError(t, err)
		require.NotNil(t, res.OriginalContent)
		// Без копии вернуть комментарий было бы нечем: Content затёрт.
		assert.Equal(t, "исходный текст", *res.OriginalContent)
	})

	t.Run("владение не проверяется: право даёт роль, а не авторство", func(t *testing.T) {
		item := activeComment()
		item.UserID = 42
		svc, _ := newService(item)

		// Модератор 93 — не автор комментария, и это не препятствие.
		_, err := svc.RemoveByModerator(context.Background(), 93, 7)

		require.NoError(t, err)
	})

	t.Run("уже снятый повторно не снимается", func(t *testing.T) {
		item := activeComment()
		item.Status = CommentRemoved
		svc, repo := newService(item)

		_, err := svc.RemoveByModerator(context.Background(), 93, 7)

		require.Error(t, err)
		assert.Zero(t, repo.updates)
	})

	t.Run("удалённый автором тоже не снимается повторно", func(t *testing.T) {
		item := activeComment()
		item.Status = CommentDeleted
		svc, _ := newService(item)

		// Убирать нечего: читатель уже не видит содержимого.
		_, err := svc.RemoveByModerator(context.Background(), 93, 7)

		require.Error(t, err)
	})
}

func TestSoftDeleteKeepsOriginal(t *testing.T) {
	svc, _ := newService(activeComment())

	res, err := svc.SoftDelete(context.Background(), 42, 7)

	require.NoError(t, err)
	assert.Equal(t, CommentDeleted, res.Status)
	assert.Equal(t, OwnerDeletedContent, res.Content)
	// Автор тоже может ошибиться, поэтому копию храним и здесь.
	require.NotNil(t, res.OriginalContent)
	assert.Equal(t, "исходный текст", *res.OriginalContent)
	// След модератора при авторском удалении не ставится: спрашивать
	// не с кого.
	assert.Nil(t, res.RemovedByUserID)
}

func TestRestoreByModerator(t *testing.T) {
	t.Run("возвращает текст и снимает след модератора", func(t *testing.T) {
		svc, _ := newService(activeComment())
		_, err := svc.RemoveByModerator(context.Background(), 93, 7)
		require.NoError(t, err)

		res, err := svc.RestoreByModerator(context.Background(), 7)

		require.NoError(t, err)
		assert.Equal(t, CommentActive, res.Status)
		assert.Equal(t, "исходный текст", res.Content)
		assert.Nil(t, res.OriginalContent)
		assert.Nil(t, res.RemovedByUserID)
		assert.Nil(t, res.RemovedAt)
	})

	t.Run("возвращает и удалённый автором", func(t *testing.T) {
		svc, _ := newService(activeComment())
		_, err := svc.SoftDelete(context.Background(), 42, 7)
		require.NoError(t, err)

		// Ошибиться можно и автору: восстановление доступно для обоих
		// видов удаления.
		res, err := svc.RestoreByModerator(context.Background(), 7)

		require.NoError(t, err)
		assert.Equal(t, CommentActive, res.Status)
		assert.Equal(t, "исходный текст", res.Content)
	})

	t.Run("живой комментарий не трогается", func(t *testing.T) {
		svc, repo := newService(activeComment())

		res, err := svc.RestoreByModerator(context.Background(), 7)

		// Состояние уже такое, какое просили: ошибки нет, записи тоже.
		require.NoError(t, err)
		assert.Equal(t, CommentActive, res.Status)
		assert.Zero(t, repo.updates)
	})

	t.Run("без сохранённого текста восстанавливать нечего", func(t *testing.T) {
		item := activeComment()
		item.Status = CommentRemoved
		item.Content = ModeratorDeletedContent
		item.OriginalContent = nil
		svc, repo := newService(item)

		_, err := svc.RestoreByModerator(context.Background(), 7)

		// Комментарий удалили до появления копии: честнее сказать прямо,
		// чем оставить заглушку как содержимое.
		require.Error(t, err)
		assert.Zero(t, repo.updates)
	})
}

func TestIsRemovedByModerator(t *testing.T) {
	cases := []struct {
		name        string
		status      CommentStatus
		deleted     bool
		byModerator bool
	}{
		{name: "живой", status: CommentActive, deleted: false, byModerator: false},
		{name: "удалён автором", status: CommentDeleted, deleted: true, byModerator: false},
		{name: "снят модератором", status: CommentRemoved, deleted: true, byModerator: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &Comment{Status: tc.status}
			assert.Equal(t, tc.deleted, c.IsDeleted())
			assert.Equal(t, tc.byModerator, c.IsRemovedByModerator())
		})
	}
}
