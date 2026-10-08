package comment

import (
	"context"
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/domainerrors"
)

// SoftDelete помечает комментарий владельца как удалённый, заменяя содержимое.
//
// Возвращает удалённый комментарий: вызывающему нужны его поля (автор,
// сущность, к которой он относится) для публикации события — перечитывать
// запись ради этого было бы лишним запросом.
func (s *Service) SoftDelete(ctx context.Context, userID, commentID uint) (*Comment, error) {
	s.logger.Info("start CommentService.SoftDelete")

	comment, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if err := s.checkOwnerShip(userID, comment); err != nil {
		return nil, err
	}
	if err := s.checkIsDeleted(comment); err != nil {
		return nil, err
	}

	// Оригинал сохраняем до затирания: без него комментарий нечем
	// вернуть, если удаление окажется ошибкой.
	if comment.OriginalContent == nil {
		original := comment.Content
		comment.OriginalContent = &original
	}

	comment.Content = OwnerDeletedContent
	comment.Status = CommentDeleted

	return s.commentRepo.Update(ctx, comment)
}

// RemoveByModerator снимает комментарий решением администрации.
//
// Отдельно от SoftDelete: владельца не проверяем — право на это даёт
// не владение комментарием, а роль, и проверяет её транспорт. Сам факт
// и автора решения запоминаем, чтобы потом было с кого спросить.
func (s *Service) RemoveByModerator(ctx context.Context, moderatorID, commentID uint) (*Comment, error) {
	s.logger.Info("start CommentService.RemoveByModerator")

	comment, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if err := s.checkIsDeleted(comment); err != nil {
		return nil, err
	}

	if comment.OriginalContent == nil {
		original := comment.Content
		comment.OriginalContent = &original
	}

	now := time.Now().UTC()
	comment.Content = ModeratorDeletedContent
	comment.Status = CommentRemoved
	comment.RemovedByUserID = &moderatorID
	comment.RemovedAt = &now

	return s.commentRepo.Update(ctx, comment)
}

// RestoreByModerator возвращает снятый комментарий.
//
// Восстановить можно любой удалённый — и снятый модератором, и удалённый
// автором: ошибиться можно и там, и там. Текст берётся из сохранённой
// копии; если её нет (комментарий удалили до появления этого поля),
// вернуть нечего и мы говорим об этом прямо, а не оставляем заглушку
// как содержимое.
func (s *Service) RestoreByModerator(ctx context.Context, commentID uint) (*Comment, error) {
	s.logger.Info("start CommentService.RestoreByModerator")

	comment, err := s.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if !comment.IsDeleted() {
		return comment, nil
	}
	if comment.OriginalContent == nil {
		return nil, domainerrors.CommentContentLost(commentID)
	}

	comment.Content = *comment.OriginalContent
	comment.Status = CommentActive
	comment.OriginalContent = nil
	comment.RemovedByUserID = nil
	comment.RemovedAt = nil

	return s.commentRepo.Update(ctx, comment)
}
