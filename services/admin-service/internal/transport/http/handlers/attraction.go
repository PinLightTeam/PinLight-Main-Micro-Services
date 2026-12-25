package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlvalidation "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	attractioncases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/attraction"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

type AttractionHandlerDeps struct {
	UseCase *attractioncases.Application

	Logger *zap.Logger
}

type AttractionHandler struct {
	useCase *attractioncases.Application

	logger *zap.Logger
}

// NewAttractionHandler регистрирует справочник достопримечательностей.
//
// Чтение и запись разведены по правам: список нужен всем, кто вообще
// видит раздел, а правка — только тем, кому доверено наполнение карты.
func NewAttractionHandler(g *gin.RouterGroup, deps AttractionHandlerDeps) {
	h := &AttractionHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/attractions")
	{
		r.GET("", pnlauth.RequirePermission(permission.AttractionRead), h.List)
		r.GET("/:id", pnlauth.RequirePermission(permission.AttractionRead), h.Get)
		r.POST("", pnlauth.RequirePermission(permission.AttractionManage), h.Create)
		r.PATCH("/:id", pnlauth.RequirePermission(permission.AttractionManage), h.Update)
		r.DELETE("/:id", pnlauth.RequirePermission(permission.AttractionManage), h.Delete)
	}
}

// uuid4 в binding: негодный идентификатор отсекается здесь и не доходит
// до mark-service.
type attractionURI struct {
	ID string `uri:"id" binding:"required,uuid4"`
}

type listAttractionsQuery struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
	Search   string `form:"search" binding:"omitempty,max=128"`
	City     string `form:"city" binding:"omitempty,max=128"`
	Category string `form:"category" binding:"omitempty,max=128"`
	// oneof перечисляет статусы явно: опечатка иначе молча вернула бы
	// пустой список вместо ошибки.
	Status string `form:"status" binding:"omitempty,oneof=draft published archived"`
	// oneof перечисляет поля явно: неизвестное значение отвергается здесь,
	// не доходя до mark-service.
	SortBy   string `form:"sortBy" binding:"omitempty,oneof=name city category status slides createdAt updatedAt"`
	SortDesc bool   `form:"sortDesc"`
}

// slideBlockBody — блок слайда. Content остаётся сырым JSON: его устройство
// зависит от типа блока и решается приложением, поэтому схему здесь не
// описываем, но требуем именно объект (см. validateSlides).
type slideBlockBody struct {
	Position  uint            `json:"position"`
	BlockType string          `json:"blockType" binding:"required,oneof=attribute static"`
	Content   json.RawMessage `json:"content" binding:"required"`
}

type slideBody struct {
	Position   uint             `json:"position"`
	DurationMs uint             `json:"durationMs" binding:"required,min=1"`
	Blocks     []slideBlockBody `json:"blocks" binding:"dive"`
}

// Границы длин совпадают с size у колонок в mark-service: ловим здесь,
// чтобы не ходить по сети за отказом.
type createAttractionBody struct {
	Slug     string `json:"slug" binding:"required,max=255"`
	Name     string `json:"name" binding:"required,max=255"`
	City     string `json:"city" binding:"required,max=128"`
	Category string `json:"category" binding:"required,max=128"`
	Publish  bool   `json:"publish"`

	// required на координатах не поставить: 0 — допустимое значение,
	// и required отвергло бы точку на нулевом меридиане.
	Latitude  float64 `json:"latitude" binding:"min=-90,max=90"`
	Longitude float64 `json:"longitude" binding:"min=-180,max=180"`

	Slides []slideBody `json:"slides" binding:"dive"`
}

// Указатели: не присланное поле не меняется. Иначе правка одного статуса
// затирала бы имя и город пустыми строками.
type updateAttractionBody struct {
	Slug     *string `json:"slug" binding:"omitempty,max=255"`
	Name     *string `json:"name" binding:"omitempty,max=255"`
	City     *string `json:"city" binding:"omitempty,max=128"`
	Category *string `json:"category" binding:"omitempty,max=128"`
	Status   *string `json:"status" binding:"omitempty,oneof=draft published archived"`

	Latitude  *float64 `json:"latitude" binding:"omitempty,min=-90,max=90"`
	Longitude *float64 `json:"longitude" binding:"omitempty,min=-180,max=180"`

	// replaceSlides отделяет «слайды не трогать» от «удалить все слайды»:
	// по пустому списку это не различить.
	ReplaceSlides bool        `json:"replaceSlides"`
	Slides        []slideBody `json:"slides" binding:"dive"`
}

func (h *AttractionHandler) List(c *gin.Context) {
	var query listAttractionsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	page, err := h.useCase.List.Handle(c.Request.Context(), attraction.ListParams{
		Page:     query.Page,
		PageSize: query.PageSize,
		Search:   query.Search,
		City:     query.City,
		Category: query.Category,
		Status:   query.Status,
		SortBy:   query.SortBy,
		SortDesc: query.SortDesc,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	// Страница берётся из ответа mark-service, а не из запроса: там
	// значения приведены к допустимым границам, и панель должна видеть
	// те же, по которым реально сделана выборка.
	params := pnlpagination.Params{Page: page.Page, PageSize: page.PageSize}
	c.JSON(http.StatusOK, pnlpagination.NewResponse(mapAttractions(page.Items), params, page.Total))
}

func (h *AttractionHandler) Get(c *gin.Context) {
	var uri attractionURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapAttractionDetail(item))
}

func (h *AttractionHandler) Create(c *gin.Context) {
	var body createAttractionBody
	if err := c.ShouldBindJSON(&body); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if err := validateSlides(body.Slides); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	item, err := h.useCase.Create.Handle(c.Request.Context(), attraction.CreateParams{
		Slug:      body.Slug,
		Name:      body.Name,
		City:      body.City,
		Category:  body.Category,
		Publish:   body.Publish,
		Latitude:  body.Latitude,
		Longitude: body.Longitude,
		Slides:    toDomainSlides(body.Slides),
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, mapAttractionDetail(item))
}

func (h *AttractionHandler) Update(c *gin.Context) {
	var uri attractionURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	var body updateAttractionBody
	if err := c.ShouldBindJSON(&body); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}
	if body.ReplaceSlides {
		if err := validateSlides(body.Slides); err != nil {
			pnlvalidation.AbortWithBindingError(c, err)
			return
		}
	}

	item, err := h.useCase.Update.Handle(c.Request.Context(), uri.ID, attraction.UpdateParams{
		Slug:     body.Slug,
		Name:     body.Name,
		City:     body.City,
		Category: body.Category,
		Status:   body.Status,

		Latitude:  body.Latitude,
		Longitude: body.Longitude,

		ReplaceSlides: body.ReplaceSlides,
		Slides:        toDomainSlides(body.Slides),
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapAttractionDetail(item))
}

func (h *AttractionHandler) Delete(c *gin.Context) {
	var uri attractionURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlvalidation.AbortWithBindingError(c, err)
		return
	}

	if err := h.useCase.Delete.Handle(c.Request.Context(), uri.ID); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	// 204: тело здесь ничего не добавит, удалять уже нечего.
	c.Status(http.StatusNoContent)
}

// validateSlides требует, чтобы content каждого блока был JSON-объектом.
// binding этого не умеет: для него RawMessage — просто байты, и массив или
// строка прошли бы проверку, а в jsonb-колонку легли бы не тем, чего ждёт
// приложение.
func validateSlides(slides []slideBody) error {
	for i := range slides {
		for j := range slides[i].Blocks {
			var probe map[string]any
			if err := json.Unmarshal(slides[i].Blocks[j].Content, &probe); err != nil {
				return err
			}
		}
	}
	return nil
}

func toDomainSlides(slides []slideBody) []attraction.SlideInput {
	out := make([]attraction.SlideInput, 0, len(slides))
	for _, slide := range slides {
		blocks := make([]attraction.SlideBlockInput, 0, len(slide.Blocks))
		for _, block := range slide.Blocks {
			blocks = append(blocks, attraction.SlideBlockInput{
				Position:  block.Position,
				BlockType: block.BlockType,
				Content:   string(block.Content),
			})
		}
		out = append(out, attraction.SlideInput{
			Position:   slide.Position,
			DurationMs: slide.DurationMs,
			Blocks:     blocks,
		})
	}
	return out
}
