package mark_admin

import (
	"time"

	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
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

	IsTemp bool
	// IsEnded — завершена на момент ответа: либо погашена досрочно,
	// либо истёк срок показа. Колонке is_ended не равно — её никто
	// не пересчитывает, см. mark.Mark.IsEndedAt.
	IsEnded bool
	// IsHidden — снята модератором, IsDeleted — удалена и живёт только
	// для восстановления.
	IsHidden  bool
	IsDeleted bool
	// Status — "active" | "ended" | "not_started": то же, что IsEnded,
	// но отличает ещё не начавшуюся метку от действующей.
	Status string

	Latitude  float64
	Longitude float64

	LikesCount  int64
	SharedCount int64
	PhotosCount uint
	// Photos — снимки метки для ручной модерации. Заполняются только
	// в карточке: списку нужна их численность, а не ссылки на всю
	// страницу.
	Photos []PhotoResult
}

// PhotoResult — снимок метки. Только то, что нужно показать и опознать
// файл: хеши, ключи хранилища и размер в байтах модерации ни о чём
// не говорят, а наружу из панели уходить им незачем.
type PhotoResult struct {
	URL    string
	Width  uint
	Height uint
	// MimeType вида image/jpeg.
	MimeType string
}

// ListResult — страница меток вместе с общим числом по фильтру.
type ListResult struct {
	Items    []MarkResult
	Total    int64
	Page     int
	PageSize int
}

// toMarkResult — карточка: со снимками, их показывает модератор.
func toMarkResult(src *mark.AdminMark) MarkResult {
	res := toMarkResultAt(src, time.Now())
	res.Photos = toPhotoResults(src.Photos)
	return res
}

func toPhotoResults(src pnltypes.Photos) []PhotoResult {
	if len(src) == 0 {
		return nil
	}

	out := make([]PhotoResult, 0, len(src))
	for _, photo := range src {
		// Снимок без ссылки показать нечем: такая запись в jsonb — мусор,
		// и плитка по ней вышла бы битой.
		if photo.URL == "" {
			continue
		}
		out = append(out, PhotoResult{
			URL:      photo.URL,
			Width:    uint(photo.Width),
			Height:   uint(photo.Height),
			MimeType: photo.MimeType,
		})
	}
	return out
}

// toMarkResultAt принимает момент снаружи: иначе строки одной страницы
// считались бы каждая по своему «сейчас», и метка, истёкшая между двумя
// вызовами, попадала бы в ответ с разным статусом.
func toMarkResultAt(src *mark.AdminMark, now time.Time) MarkResult {
	res := MarkResult{
		ID:         src.ID,
		MarkName:   src.MarkName,
		UserID:     src.UserID,
		UserName:   src.UserName,
		CategoryID: src.CategoryID,
		CreatedAt:  src.CreatedAt,
		StartAt:    src.StartAt,
		EndAt:      src.EndAt,
		IsTemp:     src.IsTemp,
		// Статус считается в момент ответа, а не берётся из колонки:
		// иначе метка с истёкшим сроком числится действующей.
		IsEnded:     src.IsEndedAt(now),
		Status:      statusCode(&src.Mark, now),
		IsHidden:    src.IsHidden,
		IsDeleted:   src.IsDeleted(),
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
	// Одно «сейчас» на всю страницу: статусы строк должны быть
	// посчитаны на один момент, иначе список внутренне противоречив.
	now := time.Now()

	out := make([]MarkResult, 0, len(src))
	for _, item := range src {
		if item == nil {
			continue
		}
		out = append(out, toMarkResultAt(item, now))
	}
	return out
}

// Коды статуса для панели. Строки, а не числа: они уходят в HTTP-ответ,
// и в логах запроса их видно без сверки со справочником.
const (
	StatusActive     = "active"
	StatusEnded      = "ended"
	StatusNotStarted = "not_started"
)

// statusCode переводит доменный статус метки в код для панели.
func statusCode(m *mark.Mark, now time.Time) string {
	switch {
	case m.IsEndedAt(now):
		return StatusEnded
	case now.Before(m.StartAt):
		return StatusNotStarted
	default:
		return StatusActive
	}
}
