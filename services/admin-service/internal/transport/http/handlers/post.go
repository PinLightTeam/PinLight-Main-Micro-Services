package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	pnlhttperror "github.com/PinLightTeam/pnl-pkg/transport/http/httperror"
	pnlauth "github.com/PinLightTeam/pnl-pkg/transport/http/middleware/auth"
	pnlctxhelper "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"

	postcases "github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/app/use_cases/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/permission"
)

const (
	// maxPostRequestSize — полный альбом из видео плюс запас на текст.
	// Без потолка один запрос мог бы забить диск временными файлами.
	maxPostRequestSize = post.MaxAttachments*post.MaxVideoSize + 1<<20
	// Сверх этого multipart кладёт файлы во временные файлы, а не в память.
	multipartMemory = 8 << 20
)

type PostHandlerDeps struct {
	UseCase *postcases.Application

	Logger *zap.Logger
}

type PostHandler struct {
	useCase *postcases.Application

	logger *zap.Logger
}

// NewPostHandler регистрирует посты Telegram-канала.
//
// Создание и правка — multipart: текст и файлы уходят одним запросом,
// и одна правка даёт одно событие боту, а не по событию на файл.
// Расписание и снятие с него — под тем же правом, что и публикация:
// и то и другое решает, что и когда уйдёт в канал.
func NewPostHandler(g *gin.RouterGroup, deps PostHandlerDeps) {
	h := &PostHandler{useCase: deps.UseCase, logger: deps.Logger}

	r := g.Group("/posts")
	{
		r.GET("", pnlauth.RequirePermission(permission.PostRead), h.List)
		r.GET("/:id", pnlauth.RequirePermission(permission.PostRead), h.Get)
		r.POST("", pnlauth.RequirePermission(permission.PostManage), h.Create)
		r.PATCH("/:id", pnlauth.RequirePermission(permission.PostManage), h.Update)
		r.DELETE("/:id", pnlauth.RequirePermission(permission.PostManage), h.Delete)
		r.POST("/:id/publish", pnlauth.RequirePermission(permission.PostPublish), h.Publish)
		r.POST("/:id/unschedule", pnlauth.RequirePermission(permission.PostPublish), h.Unschedule)
		r.POST("/:id/retry-delivery", pnlauth.RequirePermission(permission.PostPublish), h.RetryDelivery)
	}
}

type postURI struct {
	ID uint `uri:"id" binding:"required,min=1"`
}

type listPostsQuery struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize" binding:"omitempty,min=1,max=100"`
	Status   string `form:"status" binding:"omitempty,oneof=draft scheduled published"`
	Search   string `form:"search" binding:"omitempty,max=128"`
}

// publishPostBody — без scheduledAt пост уходит сейчас.
type publishPostBody struct {
	Version     uint       `json:"version"`
	ScheduledAt *time.Time `json:"scheduledAt"`
}

type versionBody struct {
	Version uint `json:"version"`
}

type deletePostQuery struct {
	Version uint `form:"version"`
}

func (h *PostHandler) List(c *gin.Context) {
	var query listPostsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}

	params := pnlpagination.Params{Page: query.Page, PageSize: query.PageSize}
	params.ApplyDefaults(pnlpagination.NewConfig(25, 1, 100))

	page, err := h.useCase.List.Handle(c.Request.Context(), post.ListParams{
		Page:     params.Page,
		PageSize: params.PageSize,
		Status:   post.Status(query.Status),
		Search:   query.Search,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, PostsPageResponse{
		Response: pnlpagination.NewResponse(mapPosts(page.Items), params, page.Total),
		Counts:   mapCounts(page.Counts),
	})
}

func (h *PostHandler) Get(c *gin.Context) {
	var uri postURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}

	p, err := h.useCase.Get.Handle(c.Request.Context(), uri.ID)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapPost(*p))
}

// Create — новый черновик, multipart: title, text, format, buttons,
// layout, files[], urls[], order[].
func (h *PostHandler) Create(c *gin.Context) {
	form, err := h.parseForm(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	author, err := actor(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	order, err := parseOrder(form)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	title, _ := formValue(form, "title")
	text, _ := formValue(form, "text")
	layout, err := formLayout(form)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	format, err := formFormat(form)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	buttons, _, err := formButtons(form)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	p, err := h.useCase.Create.Handle(c.Request.Context(), post.CreateParams{
		Author:  author,
		Title:   strings.TrimSpace(title),
		Text:    text,
		Format:  format,
		Buttons: buttons,
		Files:   formFiles(form),
		URLs:    formURLs(form),
		Order:   order,
		Layout:  layout,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusCreated, mapPost(*p))
}

// Update — правка multipart-формой:
//
//	title, text,
//	format, buttons    — новые значения; не присланы — не меняются;
//	version            — версия, которую видел редактор (409 при расхождении);
//	replaceAttachments — true: вложения заменяются на альбом из order;
//	order              — итоговый альбом (повторяемое поле): "<id>" —
//	                     оставить вложение, "new:<n>" — n-й файл из files,
//	                     "url:<n>" — n-я ссылка из urls;
//	files, urls        — новые файлы и ссылки на фото.
func (h *PostHandler) Update(c *gin.Context) {
	var uri postURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	form, err := h.parseForm(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	params := post.UpdateParams{ID: uri.ID, Files: formFiles(form), URLs: formURLs(form)}
	if v, ok := formValue(form, "title"); ok {
		v = strings.TrimSpace(v)
		params.Title = &v
	}
	if v, ok := formValue(form, "text"); ok {
		params.Text = &v
	}
	if layout, err := formLayout(form); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	} else if layout != "" {
		params.Layout = &layout
	}
	if format, err := formFormat(form); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	} else if format != "" {
		params.Format = &format
	}
	if buttons, ok, err := formButtons(form); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	} else if ok {
		params.Buttons = &buttons
	}
	if params.Version, err = formUint(form, "version"); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	if v, ok := formValue(form, "replaceAttachments"); ok {
		params.ReplaceAttachments, err = strconv.ParseBool(v)
		if err != nil {
			pnlhttperror.HandleError(c, invalidField("replaceAttachments", v), h.logger)
			return
		}
	}
	if params.Order, err = parseOrder(form); err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	// Новые вложения без replaceAttachments потерялись бы молча.
	if (len(params.Files) > 0 || len(params.URLs) > 0) && !params.ReplaceAttachments {
		pnlhttperror.HandleError(c, invalidField("replaceAttachments", "new attachments require replaceAttachments=true"), h.logger)
		return
	}

	p, err := h.useCase.Update.Handle(c.Request.Context(), params)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapPost(*p))
}

// Publish отдаёт пост боту сейчас или, с scheduledAt, ставит в расписание.
func (h *PostHandler) Publish(c *gin.Context) {
	var uri postURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	// Тело необязательное: без version публикуется текущая версия.
	var body publishPostBody
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			pnlapperror.AbortWithBindingError(c, err)
			return
		}
	}
	by, err := actor(c)
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}

	p, err := h.useCase.Publish.Handle(c.Request.Context(), post.PublishParams{
		ID:          uri.ID,
		Version:     body.Version,
		By:          by,
		ScheduledAt: body.ScheduledAt,
	})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapPost(*p))
}

func (h *PostHandler) Unschedule(c *gin.Context) {
	var uri postURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	var body versionBody
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			pnlapperror.AbortWithBindingError(c, err)
			return
		}
	}

	p, err := h.useCase.Unschedule.Handle(c.Request.Context(), post.VersionedParams{ID: uri.ID, Version: body.Version})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapPost(*p))
}

// RetryDelivery отдаёт боту ещё раз пост, который отверг Telegram.
func (h *PostHandler) RetryDelivery(c *gin.Context) {
	var uri postURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	var body versionBody
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&body); err != nil {
			pnlapperror.AbortWithBindingError(c, err)
			return
		}
	}

	p, err := h.useCase.RetryDelivery.Handle(c.Request.Context(), post.VersionedParams{ID: uri.ID, Version: body.Version})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.JSON(http.StatusOK, mapPost(*p))
}

// Delete — version в query: тело у DELETE передают не все клиенты.
func (h *PostHandler) Delete(c *gin.Context) {
	var uri postURI
	if err := c.ShouldBindUri(&uri); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}
	var query deletePostQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		pnlapperror.AbortWithBindingError(c, err)
		return
	}

	err := h.useCase.Delete.Handle(c.Request.Context(), post.VersionedParams{ID: uri.ID, Version: query.Version})
	if err != nil {
		pnlhttperror.HandleError(c, err, h.logger)
		return
	}
	c.Status(http.StatusNoContent)
}

// actor — кто действует: id из токена, имя из заголовка gateway. Имя
// хранится в посте, чтобы список показывал автора без похода в pnlauth.
func actor(c *gin.Context) (post.Actor, error) {
	id, err := pnlctxhelper.GetUserID(c)
	if err != nil {
		return post.Actor{}, err
	}
	return post.Actor{ID: uint(id), Name: c.GetHeader("X-User-Name")}, nil
}

func (h *PostHandler) parseForm(c *gin.Context) (*multipart.Form, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxPostRequestSize)
	if err := c.Request.ParseMultipartForm(multipartMemory); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, pnlapperror.NewFieldValidationError("files",
				"request is too large", "file_too_large", tooLarge.Limit)
		}
		return nil, pnlapperror.NewInvalidFormatError("body", "multipart/form-data", err.Error())
	}
	return c.Request.MultipartForm, nil
}

func formValue(form *multipart.Form, key string) (string, bool) {
	values, ok := form.Value[key]
	if !ok || len(values) == 0 {
		return "", false
	}
	return values[0], true
}

func formUint(form *multipart.Form, key string) (uint, error) {
	v, ok := formValue(form, key)
	if !ok || v == "" {
		return 0, nil
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil {
		return 0, invalidField(key, v)
	}
	return uint(n), nil
}

func formFiles(form *multipart.Form) []post.NewUpload {
	headers := form.File["files"]
	out := make([]post.NewUpload, 0, len(headers))
	for _, fh := range headers {
		out = append(out, post.NewUpload{
			FileName: fh.Filename,
			Size:     fh.Size,
			Open:     func() (io.ReadCloser, error) { return fh.Open() },
		})
	}
	return out
}

// formLayout — режим отправки альбома; пусто — не прислан.
func formLayout(form *multipart.Form) (post.Layout, error) {
	v, ok := formValue(form, "layout")
	if !ok || v == "" {
		return "", nil
	}
	layout := post.Layout(v)
	if !layout.Valid() {
		return "", post.ErrInvalidLayout(v)
	}
	return layout, nil
}

// formFormat — разметка текста; пусто — не прислана.
func formFormat(form *multipart.Form) (post.Format, error) {
	v, ok := formValue(form, "format")
	if !ok || v == "" {
		return "", nil
	}
	format := post.Format(v)
	if !format.Valid() {
		return "", post.ErrInvalidFormat(v)
	}
	return format, nil
}

// formButtons — ряды кнопок JSON-строкой: [[{"text","url"}]]. Пустая
// строка или [] снимает кнопки; ok=false — поле не прислано.
func formButtons(form *multipart.Form) ([][]post.Button, bool, error) {
	v, ok := formValue(form, "buttons")
	if !ok {
		return nil, false, nil
	}
	if strings.TrimSpace(v) == "" {
		return [][]post.Button{}, true, nil
	}
	var rows [][]PostButtonRequest
	if err := json.Unmarshal([]byte(v), &rows); err != nil {
		return nil, false, invalidField("buttons", "JSON array of button rows expected")
	}
	out := make([][]post.Button, 0, len(rows))
	for _, row := range rows {
		r := make([]post.Button, 0, len(row))
		for _, b := range row {
			r = append(r, post.Button{Text: strings.TrimSpace(b.Text), URL: strings.TrimSpace(b.URL)})
		}
		out = append(out, r)
	}
	return out, true, nil
}

func formURLs(form *multipart.Form) []string {
	out := make([]string, 0, len(form.Value["urls"]))
	for _, v := range form.Value["urls"] {
		out = append(out, strings.TrimSpace(v))
	}
	return out
}

func parseOrder(form *multipart.Form) ([]post.Slot, error) {
	out := make([]post.Slot, 0, len(form.Value["order"]))
	for _, v := range form.Value["order"] {
		slot, err := parseSlot(v)
		if err != nil {
			return nil, err
		}
		out = append(out, slot)
	}
	return out, nil
}

// parseSlot разбирает элемент order: "31", "new:0" или "url:0".
func parseSlot(v string) (post.Slot, error) {
	for prefix, kind := range map[string]post.SlotKind{"new:": post.SlotFile, "url:": post.SlotURL} {
		if rest, ok := strings.CutPrefix(v, prefix); ok {
			n, err := strconv.Atoi(rest)
			if err != nil || n < 0 {
				return post.Slot{}, invalidField("order", v)
			}
			return post.Slot{Kind: kind, Index: n}, nil
		}
	}
	id, err := strconv.ParseUint(v, 10, 32)
	if err != nil || id == 0 {
		return post.Slot{}, invalidField("order", v)
	}
	return post.Slot{Kind: post.SlotExisting, ID: uint(id)}, nil
}

func invalidField(field string, value string) error {
	return pnlapperror.NewInvalidFormatError(field, "valid value", value)
}
