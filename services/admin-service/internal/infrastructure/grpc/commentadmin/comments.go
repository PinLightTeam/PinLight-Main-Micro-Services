// Package commentadmin — клиент комментариев comment-service
// для admin-service.
package commentadmin

import (
	"context"
	"errors"
	"strings"

	client "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/commentadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/comment"
)

// Comments адаптирует общий клиент к порту use case.
type Comments struct {
	client *client.Client
}

func NewComments(c *client.Client) *Comments {
	return &Comments{client: c}
}

func (c *Comments) List(ctx context.Context, params comment.ListParams) (comment.Page, error) {
	page, err := c.client.ListComments(ctx, client.ListParams{
		Page:        params.Page,
		PageSize:    params.PageSize,
		Entity:      params.Entity,
		EntityID:    params.EntityID,
		Status:      params.Status,
		OnlyRemoved: params.OnlyRemoved,
	})
	if err != nil {
		return comment.Page{}, wrapErr(err, 0)
	}

	items := make([]comment.Comment, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, toDomain(item))
	}

	return comment.Page{
		Items:            items,
		Total:            page.Total,
		Page:             page.Page,
		PageSize:         page.PageSize,
		TotalForEntity:   page.TotalForEntity,
		RemovedForEntity: page.RemovedForEntity,
	}, nil
}

func (c *Comments) Remove(ctx context.Context, id, moderatorID uint) (comment.Comment, error) {
	item, err := c.client.RemoveComment(ctx, id, moderatorID)
	if err != nil {
		return comment.Comment{}, wrapErr(err, id)
	}
	return toDomain(item), nil
}

func (c *Comments) Restore(ctx context.Context, id uint) (comment.Comment, error) {
	item, err := c.client.RestoreComment(ctx, id)
	if err != nil {
		return comment.Comment{}, wrapErr(err, id)
	}
	return toDomain(item), nil
}

func toDomain(src client.Comment) comment.Comment {
	return comment.Comment{
		ID:      src.ID,
		Content: src.Content,
		Author: comment.Author{
			ID:       src.Author.ID,
			Username: src.Author.Username,
			Tag:      src.Author.Tag,
			Avatar:   src.Author.Avatar,
			IsAdmin:  src.Author.IsAdmin,
		},

		ParentID: src.ParentID,
		Depth:    src.Depth,

		Status:               src.Status,
		IsDeleted:            src.IsDeleted,
		IsRemovedByModerator: src.IsRemovedByModerator,

		OriginalContent: src.OriginalContent,
		RemovedByUserID: src.RemovedByUserID,
		RemovedAt:       src.RemovedAt,

		LikesCount:   src.LikesCount,
		RepliesCount: src.RepliesCount,

		CreatedAt: src.CreatedAt,
		UpdatedAt: src.UpdatedAt,
	}
}

// wrapErr переводит ошибки клиента в доменные: HandleError в транспорте
// знает только о них и по ним выбирает HTTP-код.
func wrapErr(err error, id uint) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, client.ErrCommentNotFound):
		return comment.ErrNotFound(id)
	case errors.Is(err, client.ErrCommentConflict):
		return comment.ErrConflict(id, detail(err, client.ErrCommentConflict))
	case errors.Is(err, client.ErrServiceUnavailable):
		return comment.ErrCommentUnavailable(err)
	default:
		return err
	}
}

// detail вынимает сообщение comment-service, отбрасывая англоязычный
// префикс сторожевой ошибки: пользователь должен видеть, что именно
// не так, а не «comment state conflict: ...».
func detail(err, sentinel error) string {
	message := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if message == "" {
		return sentinel.Error()
	}
	return message
}
