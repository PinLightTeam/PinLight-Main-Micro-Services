package comment_admin

import (
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
)

// AuthorResult — автор комментария в представлении панели.
type AuthorResult struct {
	ID       uint
	Username string
	Tag      string
	Avatar   string
	IsAdmin  bool
}

// CommentResult — комментарий для панели.
//
// Содержимое отдаётся как есть, вместе с заглушкой удалённого: модератор
// должен видеть то же, что видит читатель. Исходный текст снятого
// комментария лежит отдельно в OriginalContent — он нужен, чтобы решить,
// возвращать комментарий или нет.
type CommentResult struct {
	EntityType string
	EntityID   uint
	ID         uint
	Content    string
	Author     AuthorResult

	// ParentID — ответ на другой комментарий; nil у корневого.
	ParentID *uint
	Depth    uint

	Status comment.CommentStatus
	// IsDeleted — убран кем угодно, IsRemovedByModerator — именно
	// администрацией. Два поля, а не одно: читателю они выглядят
	// одинаково, но панели нужно отличать решение администрации.
	IsDeleted            bool
	IsRemovedByModerator bool

	// OriginalContent — текст до удаления. Пусто, если комментарий жив
	// или удалён до того, как сервис начал сохранять копию.
	OriginalContent string
	// Кто и когда снял. Заполнены только у снятых модератором.
	RemovedByUserID uint
	RemovedAt       time.Time

	LikesCount   int64
	RepliesCount int64

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ListResult — страница комментариев вместе со сводкой по сущности.
type ListResult struct {
	Items    []CommentResult
	Total    int64
	Page     int
	PageSize int

	// TotalForEntity и RemovedForEntity считаются по всей сущности,
	// а не по странице и не по фильтру: шапка раздела показывает,
	// сколько всего комментариев у метки и сколько из них снято.
	TotalForEntity   int64
	RemovedForEntity int64
}

func toCommentResult(src *comment.AdminComment) CommentResult {
	res := CommentResult{
		EntityType: string(src.EntityType),
		EntityID:   src.EntityID,
		ID:         src.ID,
		Content:    src.Content,

		ParentID: src.ParentID,
		Depth:    src.Depth,

		Status:               src.Status,
		IsDeleted:            src.IsDeleted(),
		IsRemovedByModerator: src.IsRemovedByModerator(),

		LikesCount:   src.LikesTotal,
		RepliesCount: src.RepliesTotal,

		CreatedAt: src.CreatedAt,
		UpdatedAt: src.UpdatedAt,
	}

	if src.OriginalContent != nil {
		res.OriginalContent = *src.OriginalContent
	}
	if src.RemovedByUserID != nil {
		res.RemovedByUserID = *src.RemovedByUserID
	}
	if src.RemovedAt != nil {
		res.RemovedAt = *src.RemovedAt
	}

	// Автор подставляется attachAuthors; если профиль не поднялся,
	// остаются пустые поля, а не паника на nil.
	if src.Author != nil {
		res.Author = AuthorResult{
			ID:       src.Author.ID,
			Username: src.Author.Username,
			Tag:      src.Author.Tag,
			Avatar:   src.Author.Avatar,
			IsAdmin:  src.Author.IsAdmin,
		}
	} else {
		res.Author = AuthorResult{ID: src.UserID, Username: src.Username}
	}

	return res
}

func toCommentResults(src []*comment.AdminComment) []CommentResult {
	out := make([]CommentResult, 0, len(src))
	for _, item := range src {
		if item == nil {
			continue
		}
		out = append(out, toCommentResult(item))
	}
	return out
}

// toDomainResult приводит доменный комментарий к ответу панели.
// Счётчиков у него нет: операции модерации их не считают, и показывать
// ноль честнее, чем пересчитывать ради одного ответа.
func toDomainResult(src *comment.Comment) CommentResult {
	return toCommentResult(&comment.AdminComment{Comment: *src})
}
