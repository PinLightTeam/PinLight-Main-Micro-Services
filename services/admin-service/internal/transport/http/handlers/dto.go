package handlers

import (
	"encoding/json"
	"time"

	transport "github.com/RealTimeMap/RealTimeMap-backend/pkg/transport/http"
	usercases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/user"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/category"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/mark"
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
	return transport.Map(items, func(i usercases.ListItem) UserListItemResponse {
		return UserListItemResponse{UserResponse: mapUser(i.User), Ban: mapBan(i.Ban)}
	})
}

func mapDetail(r usercases.DetailResult) UserDetailResponse {
	return UserDetailResponse{
		User:     mapUser(r.User),
		Ban:      mapBan(r.Ban),
		Sessions: transport.Map(r.Sessions, mapSession),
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
		Sessions: transport.Map(c.Sessions, mapSession),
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
	return transport.Map(items, mapCategory)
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

	IsTemp  bool `json:"isTemp"`
	IsEnded bool `json:"isEnded"`

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`

	LikesCount  int64 `json:"likesCount"`
	SharedCount int64 `json:"sharedCount"`
	PhotosCount uint  `json:"photosCount"`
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

		IsTemp:  m.IsTemp,
		IsEnded: m.IsEnded,

		Latitude:  m.Latitude,
		Longitude: m.Longitude,

		LikesCount:  m.LikesCount,
		SharedCount: m.SharedCount,
		PhotosCount: m.PhotosCount,
	}
}

func mapMarks(items []mark.Mark) []MarkResponse {
	return transport.Map(items, mapMark)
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
	return transport.Map(items, mapAttraction)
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
