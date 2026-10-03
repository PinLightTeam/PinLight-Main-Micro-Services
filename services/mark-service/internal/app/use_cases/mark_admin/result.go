package mark_admin

import (
	"time"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

// MarkResult — метка в том виде, в каком её ждёт панель.
//
// Доменная модель наружу не отдаётся: в ней геометрия, gorm-служебные
// поля и методы прогресса, которым в транспорте делать нечего.
type MarkResult struct {
	ID             uint
	MarkName       string
	AdditionalInfo string

	UserID   uint
	UserName string

	CategoryID    uint
	CategoryName  string
	CategoryColor string
	CategoryIcon  string

	CreatedAt time.Time
	StartAt   time.Time
	EndAt     time.Time

	IsTemp  bool
	IsEnded bool

	Latitude  float64
	Longitude float64

	LikesCount  int64
	SharedCount int64
	PhotosCount uint
}

// ListResult — страница меток вместе с общим числом по фильтру.
type ListResult struct {
	Items    []MarkResult
	Total    int64
	Page     int
	PageSize int
}

func toMarkResult(src *mark.AdminMark) MarkResult {
	res := MarkResult{
		ID:          src.ID,
		MarkName:    src.MarkName,
		UserID:      src.UserID,
		UserName:    src.UserName,
		CategoryID:  src.CategoryID,
		CreatedAt:   src.CreatedAt,
		StartAt:     src.StartAt,
		EndAt:       src.EndAt,
		IsTemp:      src.IsTemp,
		IsEnded:     src.IsEnded,
		LikesCount:  src.LikesTotal,
		SharedCount: src.SharedCount,
		PhotosCount: uint(len(src.Photos)),
	}

	if src.AdditionalInfo != nil {
		res.AdditionalInfo = *src.AdditionalInfo
	}

	// Категория подгружается Preload-ом; если связь не поднялась,
	// остаются пустые поля, а не паника на nil.
	res.CategoryName = src.Category.CategoryName
	res.CategoryColor = src.Category.Color
	res.CategoryIcon = src.Category.Icon

	// Point хранится как [долгота, широта], по соглашению GeoJSON и PostGIS.
	res.Longitude = src.Geom.Lon()
	res.Latitude = src.Geom.Lat()

	return res
}

func toMarkResults(src []*mark.AdminMark) []MarkResult {
	out := make([]MarkResult, 0, len(src))
	for _, item := range src {
		if item == nil {
			continue
		}
		out = append(out, toMarkResult(item))
	}
	return out
}
