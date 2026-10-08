package comment

import (
	"time"

	"gorm.io/gorm"
)

type EntityType string

const (
	EntityMark EntityType = "mark_action"
)

const (
	OwnerDeletedContent     string = "Content removed by owner"
	ModeratorDeletedContent string = "Content removed by moderator"
)

type CommentStatus string

const (
	CommentActive CommentStatus = "active"
	// CommentDeleted — удалил сам автор.
	CommentDeleted CommentStatus = "deleted"
	// CommentRemoved — снял модератор. Отдельно от CommentDeleted:
	// читателю оба выглядят как «комментарий удалён», но панели нужно
	// отличать решение администрации от решения автора — в том числе
	// чтобы разбирать жалобы на саму модерацию.
	CommentRemoved CommentStatus = "removed_by_moderator"
)

const MaxDepth uint = 2 // Константа для обозначения максимальной глубины вложенности комментариев

type Comment struct {
	gorm.Model
	UserID   uint // ID Юзера
	Username string
	Content  string

	ParentID     *uint     `gorm:"index"`
	Parent       *Comment  `gorm:"foreignKey:ParentID"`
	Replies      []Comment `gorm:"foreignKey:ParentID"`
	RepliesCount int64     `gorm:"->" json:"-"`

	EntityType EntityType `gorm:"size:32;not null;index:idx_entity"`
	EntityID   uint       `gorm:"not null;index:idx_entity"`

	// Длина поднята до 32: 'removed_by_moderator' не влезает в 20 символов.
	Status CommentStatus `gorm:"type:varchar(32);not null;default:'active'"`

	// OriginalContent хранит текст, который был до удаления.
	//
	// Нужен для восстановления: удаление затирает Content заглушкой, и
	// без копии вернуть комментарий было бы нечем. Наружу не отдаётся
	// никому, кроме панели, — иначе удаление перестало бы что-либо значить.
	OriginalContent *string
	// Кто и когда снял комментарий. Заполняются только модератором:
	// у автора своё удаление, и спрашивать с него некого.
	RemovedByUserID *uint
	RemovedAt       *time.Time
	// LikesCount вычисляется подзапросом из таблицы reactions при выборке
	// (как и RepliesCount). Колонка в comments не поддерживалась в актуальном
	// состоянии при лайке, поэтому источником истины считаем сами реакции.
	LikesCount uint `gorm:"->"`

	Depth uint `gorm:"not null; default:0"`

	Author *UserProfile `gorm:"-" json:"-"`
}

// IsDeleted — комментарий убран, кем бы то ни было. Проверка для тех,
// кому всё равно, кто именно его снял: повторно удалять нечего.
func (c *Comment) IsDeleted() bool {
	return c.Status == CommentDeleted || c.Status == CommentRemoved
}

// IsRemovedByModerator — снят администрацией, а не автором.
func (c *Comment) IsRemovedByModerator() bool {
	return c.Status == CommentRemoved
}
