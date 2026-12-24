// Package content — gRPC-шлюз moderation-service к сервисам, которым
// принадлежит модерируемый контент: метки (mark-service) и комментарии
// (comment-service).
package content

import (
	"context"
	"errors"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlcommentclient "github.com/PinLightTeam/pnl-pkg/grpcclients/commentadmin"
	pnlmarkclient "github.com/PinLightTeam/pnl-pkg/grpcclients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
)

type MarkAPI interface {
	GetMark(ctx context.Context, id uint) (pnlmarkclient.Mark, error)
	SetMarkHidden(ctx context.Context, id uint, hidden bool) (pnlmarkclient.Mark, error)
}

type CommentAPI interface {
	GetComment(ctx context.Context, id uint) (pnlcommentclient.Comment, error)
	RemoveComment(ctx context.Context, id, moderatorID uint) (pnlcommentclient.Comment, error)
}

// Gateway реализует cases.ContentGateway. Клиент может быть nil, если адрес
// сервиса не задан: отклонение такого типа объекта тогда вернёт 503.
type Gateway struct {
	marks    MarkAPI
	comments CommentAPI
}

func NewGateway(marks MarkAPI, comments CommentAPI) *Gateway {
	return &Gateway{marks: marks, comments: comments}
}

func (g *Gateway) Get(ctx context.Context, entityType string, entityID uint) (uint, any, error) {
	switch entityType {
	case cases.EntityMark:
		if g.marks == nil {
			return 0, nil, cases.ErrContentUnavailable(entityType, errors.New("mark-service address is not configured"))
		}
		item, err := g.marks.GetMark(ctx, entityID)
		if errors.Is(err, pnlmarkclient.ErrMarkNotFound) || errors.Is(err, pnlmarkclient.ErrMarkDeleted) || (err == nil && (item.IsDeleted || item.IsHidden)) {
			return 0, nil, pnlapperror.NewNotFoundErrorByID("mark", entityID)
		}
		if err != nil {
			return 0, nil, cases.ErrContentUnavailable(entityType, err)
		}
		photos := make([]string, 0, len(item.Photos))
		for _, photo := range item.Photos {
			photos = append(photos, photo.URL)
		}
		return item.UserID, map[string]any{
			"markId": item.ID, "markName": item.MarkName, "additionalInfo": item.AdditionalInfo,
			"userId": item.UserID, "username": item.UserName, "categoryId": item.CategoryID, "categoryName": item.CategoryName,
			"coordinates": []float64{item.Longitude, item.Latitude}, "photos": photos,
			"startAt": item.StartAt, "endAt": item.EndAt, "isEnded": item.IsEnded,
		}, nil
	case cases.EntityComment:
		if g.comments == nil {
			return 0, nil, cases.ErrContentUnavailable(entityType, errors.New("comment-service address is not configured"))
		}
		item, err := g.comments.GetComment(ctx, entityID)
		if errors.Is(err, pnlcommentclient.ErrCommentNotFound) || (err == nil && (item.IsDeleted || item.IsRemovedByModerator || item.Status != "active")) {
			return 0, nil, pnlapperror.NewNotFoundErrorByID("comment", entityID)
		}
		if err != nil {
			return 0, nil, cases.ErrContentUnavailable(entityType, err)
		}
		return item.Author.ID, map[string]any{
			"commentId": item.ID, "content": item.Content, "userId": item.Author.ID, "username": item.Author.Username,
			"entityType": item.EntityType, "entityId": item.EntityID, "parentId": item.ParentID,
		}, nil
	default:
		return 0, nil, cases.ErrCaseEntityUnsupported(entityType)
	}
}

func (g *Gateway) Deactivate(ctx context.Context, entityType string, entityID, moderatorID uint) error {
	switch entityType {
	case cases.EntityMark:
		if g.marks == nil {
			return cases.ErrContentUnavailable(entityType, errors.New("mark-service address is not configured"))
		}
		_, err := g.marks.SetMarkHidden(ctx, entityID, true)
		return mapMarkErr(entityType, err)

	case cases.EntityComment:
		if g.comments == nil {
			return cases.ErrContentUnavailable(entityType, errors.New("comment-service address is not configured"))
		}
		_, err := g.comments.RemoveComment(ctx, entityID, moderatorID)
		return mapCommentErr(entityType, err)

	default:
		return cases.ErrCaseEntityUnsupported(entityType)
	}
}

// Удалённая или уже скрытая метка и уже снятый комментарий — это итог,
// которого и добивается отклонение, поэтому ошибкой не считаются.
func mapMarkErr(entityType string, err error) error {
	switch {
	case err == nil,
		errors.Is(err, pnlmarkclient.ErrMarkNotFound),
		errors.Is(err, pnlmarkclient.ErrMarkDeleted):
		return nil
	case errors.Is(err, pnlmarkclient.ErrServiceUnavailable):
		return cases.ErrContentUnavailable(entityType, err)
	default:
		return err
	}
}

func mapCommentErr(entityType string, err error) error {
	switch {
	case err == nil,
		errors.Is(err, pnlcommentclient.ErrCommentNotFound),
		errors.Is(err, pnlcommentclient.ErrCommentConflict):
		return nil
	case errors.Is(err, pnlcommentclient.ErrServiceUnavailable):
		return cases.ErrContentUnavailable(entityType, err)
	default:
		return err
	}
}
