package handlers

import (
	"encoding/json"
	"time"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	usercases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/comment"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
)

type UserResponse struct {
	ID             int64     `json:"id"`
	Username       string    `json:"username"`
	Email          string    `json:"email"`
	Phone          *string   `json:"phone"`
	Avatar         *string   `json:"avatar"`
	IsActive       bool      `json:"isActive"`
	IsSuperuser    bool      `json:"isSuperuser"`
	IsVerified     bool      `json:"isVerified"`
	Level          int       `json:"level"`
	CurrentExp     int       `json:"currentExp"`
	TotalExp       int       `json:"totalExp"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
	OAuthProviders []string  `json:"oauthProviders"`
}

type BanResponse struct {
	ID          int64      `json:"id"`
	Reason      string     `json:"reason"`
	ReasonText  *string    `json:"reasonText"`
	BannedAt    time.Time  `json:"bannedAt"`
	BannedUntil *time.Time `json:"bannedUntil"`
	IsPermanent bool       `json:"isPermanent"`
	ModeratorID *int64     `json:"moderatorId"`
}

type SessionResponse struct {
	ID         string    `json:"id"`
	DeviceName *string   `json:"deviceName"`
	UserAgent  *string   `json:"userAgent"`
	IPAddress  *string   `json:"ipAddress"`
	CreatedAt  time.Time `json:"createdAt"`
	LastUsedAt time.Time `json:"lastUsedAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
}

type UserListItemResponse struct {
	UserResponse
	Ban *BanResponse `json:"ban"`
}

type UserDetailResponse struct {
	User     UserResponse      `json:"user"`
	Ban      *BanResponse      `json:"ban"`
	Sessions []SessionResponse `json:"sessions"`
}

func mapListItems(items []usercases.ListItem) []UserListItemResponse {
	out := make([]UserListItemResponse, len(items))
	for idx, item := range items {
		out[idx] = UserListItemResponse{UserResponse: mapUser(item.User), Ban: mapBan(item.Ban)}
	}
	return out
}

func mapDetail(r usercases.DetailResult) UserDetailResponse {
	sessions := make([]SessionResponse, len(r.Sessions))
	for i, session := range r.Sessions {
		sessions[i] = mapSession(session)
	}
	return UserDetailResponse{
		User:     mapUser(r.User),
		Ban:      mapBan(r.Ban),
		Sessions: sessions,
	}
}

func mapUser(u user.User) UserResponse {
	providers := u.OAuthProviders
	if providers == nil {
		providers = []string{}
	}
	return UserResponse{
		ID:             u.ID,
		Username:       u.Username,
		Email:          u.Email,
		Phone:          nullable(u.Phone),
		Avatar:         nullable(u.Avatar),
		IsActive:       u.IsActive,
		IsSuperuser:    u.IsSuperuser,
		IsVerified:     u.IsVerified,
		Level:          u.Level,
		CurrentExp:     u.CurrentExp,
		TotalExp:       u.TotalExp,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
		OAuthProviders: providers,
	}
}

func mapBan(b *user.Ban) *BanResponse {
	if b == nil {
		return nil
	}
	return &BanResponse{
		ID:          b.ID,
		Reason:      b.Reason,
		ReasonText:  nullable(b.ReasonText),
		BannedAt:    b.BannedAt,
		BannedUntil: b.BannedUntil,
		IsPermanent: b.IsPermanent,
		ModeratorID: b.ModeratorID,
	}
}

func mapSession(s user.Session) SessionResponse {
	return SessionResponse{
		ID:         s.ID,
		DeviceName: nullable(s.DeviceName),
		UserAgent:  nullable(s.UserAgent),
		IPAddress:  nullable(s.IPAddress),
		CreatedAt:  s.CreatedAt,
		LastUsedAt: s.LastUsedAt,
		ExpiresAt:  s.ExpiresAt,
	}
}

// nullable превращает пустую строку proto3 в null в JSON.
func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// --- Карточка пользователя ---

type CardStatsResponse struct {
	PublicMarks  int64 `json:"publicMarks"`
	Achievements int64 `json:"achievements"`
	Likes        int64 `json:"likes"`
	Shares       int64 `json:"shares"`
	Reports      int64 `json:"reports"`
	Groups       int64 `json:"groups"`
	DaysInApp    int64 `json:"daysInApp"`
	// Поля без источника данных: панель показывает их как «нет данных»,
	// а не как ноль.
	Stubbed []string `json:"stubbed"`
}

type ProgressResponse struct {
	Level       int     `json:"level"`
	LevelName   string  `json:"levelName"`
	CurrentExp  int     `json:"currentExp"`
	ExpToNext   int     `json:"expToNext"`
	ProgressPct float64 `json:"progressPct"`
}

type MarkActivityPointResponse struct {
	Day   time.Time `json:"day"`
	Count int64     `json:"count"`
}

type UserCardResponse struct {
	User     UserResponse      `json:"user"`
	Ban      *BanResponse      `json:"ban"`
	Sessions []SessionResponse `json:"sessions"`
	Stats    CardStatsResponse `json:"stats"`
	// null, если gamification недоступен.
	Progress     *ProgressResponse           `json:"progress"`
	MarkActivity []MarkActivityPointResponse `json:"markActivity"`
}

func mapCard(c user.Card) UserCardResponse {
	sessions := make([]SessionResponse, len(c.Sessions))
	for i, session := range c.Sessions {
		sessions[i] = mapSession(session)
	}
	stubbed := c.Stats.Stubbed
	if stubbed == nil {
		stubbed = []string{}
	}

	activity := make([]MarkActivityPointResponse, 0, len(c.MarkActivity))
	for _, p := range c.MarkActivity {
		activity = append(activity, MarkActivityPointResponse{Day: p.Day, Count: p.Count})
	}

	return UserCardResponse{
		User:     mapUser(c.User),
		Ban:      mapBan(c.Ban),
		Sessions: sessions,
		Stats: CardStatsResponse{
			PublicMarks:  c.Stats.PublicMarks,
			Achievements: c.Stats.Achievements,
			Likes:        c.Stats.Likes,
			Shares:       c.Stats.Shares,
			Reports:      c.Stats.Reports,
			Groups:       c.Stats.Groups,
			DaysInApp:    c.Stats.DaysInApp,
			Stubbed:      stubbed,
		},
		Progress:     mapProgress(c.Progress),
		MarkActivity: activity,
	}
}

func mapProgress(p *user.Progress) *ProgressResponse {
	if p == nil {
		return nil
	}
	return &ProgressResponse{
		Level:       p.Level,
		LevelName:   p.LevelName,
		CurrentExp:  p.CurrentExp,
		ExpToNext:   p.ExpToNext,
		ProgressPct: p.ProgressPct,
	}
}

// --- Категории меток ---

type CategoryResponse struct {
	ID           uint   `json:"id"`
	CategoryName string `json:"categoryName"`
	Color        string `json:"color"`
	Icon         string `json:"icon"`
	IsActive     bool   `json:"isActive"`
}

func mapCategory(c category.Category) CategoryResponse {
	return CategoryResponse{
		ID:           c.ID,
		CategoryName: c.CategoryName,
		Color:        c.Color,
		Icon:         c.Icon,
		IsActive:     c.IsActive,
	}
}

func mapCategories(items []category.Category) []CategoryResponse {
	out := make([]CategoryResponse, len(items))
	for i, item := range items {
		out[i] = mapCategory(item)
	}
	return out
}

// --- Метки ---

// MarkResponse — метка в ответе панели.
type MarkResponse struct {
	ID             uint   `json:"id"`
	MarkName       string `json:"markName"`
	AdditionalInfo string `json:"additionalInfo,omitempty"`

	UserID   uint   `json:"userId"`
	UserName string `json:"userName"`

	CategoryID    uint   `json:"categoryId"`
	CategoryName  string `json:"categoryName,omitempty"`
	CategoryColor string `json:"categoryColor,omitempty"`
	CategoryIcon  string `json:"categoryIcon,omitempty"`

	CreatedAt string `json:"createdAt,omitempty"`
	StartAt   string `json:"startAt,omitempty"`
	EndAt     string `json:"endAt,omitempty"`

	IsTemp bool `json:"isTemp"`
	// isEnded считается в момент ответа по сроку показа, в базе этого
	// значения нет: колонку is_ended никто не пересчитывает.
	IsEnded bool `json:"isEnded"`
	// isHidden — метку снял модератор: с карты убрана, в панели видна.
	IsHidden bool `json:"isHidden"`
	// isDeleted — удалена и живёт только для восстановления.
	IsDeleted bool `json:"isDeleted"`
	// status — active | ended | not_started. Отдельно от isEnded:
	// отличает ещё не начавшуюся метку от действующей.
	Status string `json:"status"`

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	LikesCount  int64 `json:"likesCount"`
	SharedCount int64 `json:"sharedCount"`
	PhotosCount uint  `json:"photosCount"`
	// photos — снимки метки для ручной модерации. В списке их нет:
	// там нужна только их численность.
	Photos []PhotoResponse `json:"photos,omitempty"`
}

// PhotoResponse — снимок метки в ответе панели.
type PhotoResponse struct {
	URL string `json:"url"`
	// Пиксельные размеры: по ним панель верстает плитку, не дожидаясь
	// загрузки самого файла. 0 означает «неизвестно».
	Width  uint `json:"width,omitempty"`
	Height uint `json:"height,omitempty"`
	// MimeType вида image/jpeg.
	MimeType string `json:"mimeType,omitempty"`
}

func mapMark(m mark.Mark) MarkResponse {
	return MarkResponse{
		ID:             m.ID,
		MarkName:       m.MarkName,
		AdditionalInfo: m.AdditionalInfo,

		UserID:   m.UserID,
		UserName: m.UserName,

		CategoryID:    m.CategoryID,
		CategoryName:  m.CategoryName,
		CategoryColor: m.CategoryColor,
		CategoryIcon:  m.CategoryIcon,

		CreatedAt: m.CreatedAt,
		StartAt:   m.StartAt,
		EndAt:     m.EndAt,

		IsTemp:    m.IsTemp,
		IsEnded:   m.IsEnded,
		IsHidden:  m.IsHidden,
		IsDeleted: m.IsDeleted,
		Status:    m.Status,

		Latitude:  m.Latitude,
		Longitude: m.Longitude,

		LikesCount:  m.LikesCount,
		SharedCount: m.SharedCount,
		PhotosCount: m.PhotosCount,
		Photos:      mapPhotos(m.Photos),
	}
}

func mapPhotos(items []mark.Photo) []PhotoResponse {
	if len(items) == 0 {
		return nil
	}
	out := make([]PhotoResponse, len(items))
	for i, p := range items {
		out[i] = PhotoResponse{
			URL:      p.URL,
			Width:    p.Width,
			Height:   p.Height,
			MimeType: p.MimeType,
		}
	}
	return out
}

func mapMarks(items []mark.Mark) []MarkResponse {
	out := make([]MarkResponse, len(items))
	for i, item := range items {
		out[i] = mapMark(item)
	}
	return out
}

// AttractionResponse — достопримечательность для панели.
//
// Слайдов здесь нет, только их число: список показывает наполненность,
// а не содержимое.
type AttractionResponse struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	City     string `json:"city"`
	Category string `json:"category"`
	Status   string `json:"status"`

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	SlidesCount uint `json:"slidesCount"`

	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

func mapAttraction(a attraction.Attraction) AttractionResponse {
	return AttractionResponse{
		ID:       a.ID,
		Slug:     a.Slug,
		Name:     a.Name,
		City:     a.City,
		Category: a.Category,
		Status:   a.Status,

		Latitude:  a.Latitude,
		Longitude: a.Longitude,

		SlidesCount: a.SlidesCount,

		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}

func mapAttractions(items []attraction.Attraction) []AttractionResponse {
	out := make([]AttractionResponse, len(items))
	for i, item := range items {
		out[i] = mapAttraction(item)
	}
	return out
}

// SlideBlockResponse — блок слайда. Content отдаётся сырым JSON
// (json.RawMessage), а не строкой: иначе панель получила бы объект,
// экранированный внутрь строки, и разбирала бы его вторым json.parse.
type SlideBlockResponse struct {
	ID        string          `json:"id"`
	Position  uint            `json:"position"`
	BlockType string          `json:"blockType"`
	Content   json.RawMessage `json:"content"`
}

type SlideResponse struct {
	ID         string               `json:"id"`
	Position   uint                 `json:"position"`
	DurationMs uint                 `json:"durationMs"`
	Blocks     []SlideBlockResponse `json:"blocks"`
}

// AttractionDetailResponse — карточка вместе со слайдами. Поля самого
// объекта подняты наверх, а не вложены: панели удобнее читать плоско,
// и это тот же вид, что у строки списка.
type AttractionDetailResponse struct {
	AttractionResponse
	Slides []SlideResponse `json:"slides"`
}

func mapAttractionDetail(d attraction.Detail) AttractionDetailResponse {
	slides := make([]SlideResponse, 0, len(d.Slides))
	for _, slide := range d.Slides {
		blocks := make([]SlideBlockResponse, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, SlideBlockResponse{
				ID:        block.ID,
				Position:  block.Position,
				BlockType: block.BlockType,
				Content:   rawJSON(block.Content),
			})
		}
		slides = append(slides, SlideResponse{
			ID:         slide.ID,
			Position:   slide.Position,
			DurationMs: slide.DurationMs,
			Blocks:     blocks,
		})
	}

	return AttractionDetailResponse{
		AttractionResponse: mapAttraction(d.Attraction),
		Slides:             slides,
	}
}

// rawJSON отдаёт содержимое блока как есть. Пустое или испорченное
// значение подменяем на {}, иначе ответ целиком перестанет быть
// валидным JSON из-за одного блока.
func rawJSON(value string) json.RawMessage {
	if value == "" || !json.Valid([]byte(value)) {
		return json.RawMessage(`{}`)
	}
	return json.RawMessage(value)
}

// --- Комментарии ---

// CommentAuthorResponse — автор комментария.
type CommentAuthorResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Tag      string `json:"tag,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	IsAdmin  bool   `json:"isAdmin"`
}

// CommentResponse — комментарий в ответе панели.
type CommentResponse struct {
	ID uint `json:"id"`
	// content — то, что видит читатель: у снятого это заглушка.
	Content string                `json:"content"`
	Author  CommentAuthorResponse `json:"author"`

	// parentId — ответ на другой комментарий; 0 у корневого.
	ParentID uint `json:"parentId"`
	Depth    uint `json:"depth"`

	// status: active | deleted | removed_by_moderator.
	Status string `json:"status"`
	// isDeleted — убран кем угодно, isRemovedByModerator — именно
	// администрацией: читателю они выглядят одинаково, но панель
	// должна отличать решение администрации от решения автора.
	IsDeleted            bool `json:"isDeleted"`
	IsRemovedByModerator bool `json:"isRemovedByModerator"`

	// originalContent — текст до удаления: по нему решают, возвращать
	// комментарий или нет. Пусто у живого.
	OriginalContent string `json:"originalContent,omitempty"`
	RemovedByUserID uint   `json:"removedByUserId,omitempty"`
	RemovedAt       string `json:"removedAt,omitempty"`

	LikesCount int64 `json:"likesCount"`
	// repliesCount — прямые ответы, вместе с удалёнными.
	RepliesCount int64 `json:"repliesCount"`

	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// CommentsPageResponse — страница комментариев со сводкой по метке.
//
// Своя обёртка, а не pnlpagination.NewResponse: к странице добавлены два
// числа по всей сущности, которых в общем формате нет.
type CommentsPageResponse struct {
	Items    []CommentResponse `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	// Считаются по метке целиком, без учёта фильтра.
	TotalForEntity   int64 `json:"totalForEntity"`
	RemovedForEntity int64 `json:"removedForEntity"`
}

func mapComment(c comment.Comment) CommentResponse {
	return CommentResponse{
		ID:      c.ID,
		Content: c.Content,
		Author: CommentAuthorResponse{
			ID:       c.Author.ID,
			Username: c.Author.Username,
			Tag:      c.Author.Tag,
			Avatar:   c.Author.Avatar,
			IsAdmin:  c.Author.IsAdmin,
		},

		ParentID: c.ParentID,
		Depth:    c.Depth,

		Status:               c.Status,
		IsDeleted:            c.IsDeleted,
		IsRemovedByModerator: c.IsRemovedByModerator,

		OriginalContent: c.OriginalContent,
		RemovedByUserID: c.RemovedByUserID,
		RemovedAt:       c.RemovedAt,

		LikesCount:   c.LikesCount,
		RepliesCount: c.RepliesCount,

		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func mapComments(items []comment.Comment) []CommentResponse {
	out := make([]CommentResponse, len(items))
	for i, item := range items {
		out[i] = mapComment(item)
	}
	return out
}

// --- Посты Telegram-канала ---

type PostAttachmentResponse struct {
	ID       uint   `json:"id"`
	Position uint   `json:"position"`
	Kind     string `json:"kind"`
	// source: upload — файл в нашем хранилище, url — внешняя ссылка.
	Source   string `json:"source"`
	URL      string `json:"url"`
	MimeType string `json:"mimeType,omitempty"`
	FileName string `json:"fileName,omitempty"`
	Size     int64  `json:"size,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

type PostActorResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type PostResponse struct {
	ID uint `json:"id"`
	// version — передаётся обратно при правке и публикации: по нему
	// сервер отличает правку поверх чужой.
	Version uint   `json:"version"`
	Status  string `json:"status"`
	Title   string `json:"title"`
	// text — в разметке format: html (Telegram-HTML) или markdown.
	Text   string `json:"text"`
	Format string `json:"format"`
	// buttons — ряды кнопок-ссылок под постом.
	Buttons     [][]PostButtonRequest    `json:"buttons"`
	Attachments []PostAttachmentResponse `json:"attachments"`
	// layout: group — альбомом, slider — слайдером.
	Layout string `json:"layout"`
	// delivery — дошёл ли пост до канала; null — данных нет.
	Delivery *PostDeliveryResponse `json:"delivery"`

	Author      PostActorResponse  `json:"author"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	ScheduledAt *time.Time         `json:"scheduledAt"`
	ScheduledBy *PostActorResponse `json:"scheduledBy"`
	PublishedAt *time.Time         `json:"publishedAt"`
	PublishedBy *PostActorResponse `json:"publishedBy"`
}

// PostDeliveryResponse — результат отправки в канал.
type PostDeliveryResponse struct {
	// status: pending — бот ещё не ответил, delivered — пост в канале,
	// failed — Telegram отверг, причина в error.
	Status  string     `json:"status"`
	Version uint       `json:"version"`
	Error   string     `json:"error,omitempty"`
	At      *time.Time `json:"at"`
}

// PostCountsResponse — число постов по статусам для вкладок списка.
type PostCountsResponse struct {
	All       int64 `json:"all"`
	Draft     int64 `json:"draft"`
	Scheduled int64 `json:"scheduled"`
	Published int64 `json:"published"`
}

// PostsPageResponse — страница постов и счётчики вкладок одним ответом:
// иначе панель делала бы второй запрос на каждую смену фильтра.
type PostsPageResponse struct {
	pnlpagination.Response[PostResponse]
	Counts PostCountsResponse `json:"counts"`
}

func mapActor(a *post.Actor) *PostActorResponse {
	if a == nil {
		return nil
	}
	return &PostActorResponse{ID: a.ID, Name: a.Name}
}

// PostButtonRequest — кнопка-ссылка; тот же вид в ответе.
type PostButtonRequest struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

func mapButtons(rows [][]post.Button) [][]PostButtonRequest {
	out := make([][]PostButtonRequest, 0, len(rows))
	for _, row := range rows {
		buttons := make([]PostButtonRequest, len(row))
		for i, button := range row {
			buttons[i] = PostButtonRequest(button)
		}
		out = append(out, buttons)
	}
	return out
}

func mapDelivery(d post.Delivery) *PostDeliveryResponse {
	if d.Status == "" {
		return nil
	}
	return &PostDeliveryResponse{Status: string(d.Status), Version: d.Version, Error: d.Error, At: d.At}
}

func mapPost(p post.Post) PostResponse {
	attachments := make([]PostAttachmentResponse, len(p.Attachments))
	for i, a := range p.Attachments {
		attachments[i] = PostAttachmentResponse{
			ID:       a.ID,
			Position: a.Position,
			Kind:     string(a.Kind),
			Source:   string(a.Source),
			URL:      a.URL,
			MimeType: a.MimeType,
			FileName: a.FileName,
			Size:     a.Size,
			Width:    a.Width,
			Height:   a.Height,
		}
	}
	return PostResponse{
		ID:          p.ID,
		Version:     p.Version,
		Status:      string(p.Status),
		Title:       p.Title,
		Text:        p.Text,
		Format:      string(p.Format.OrHTML()),
		Buttons:     mapButtons(p.Buttons),
		Attachments: attachments,
		Layout:      string(p.Layout.OrGroup()),
		Delivery:    mapDelivery(p.Delivery),
		Author:      PostActorResponse{ID: p.Author.ID, Name: p.Author.Name},
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		ScheduledAt: p.ScheduledAt,
		ScheduledBy: mapActor(p.ScheduledBy),
		PublishedAt: p.PublishedAt,
		PublishedBy: mapActor(p.PublishedBy),
	}
}

func mapPosts(items []post.Post) []PostResponse {
	out := make([]PostResponse, len(items))
	for i, item := range items {
		out[i] = mapPost(item)
	}
	return out
}

func mapCounts(c post.Counts) PostCountsResponse {
	return PostCountsResponse{All: c.All(), Draft: c.Draft, Scheduled: c.Scheduled, Published: c.Published}
}
