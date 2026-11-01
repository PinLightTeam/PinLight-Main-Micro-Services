// Package post — посты Telegram-канала. В отличие от остальных разделов
// панели данные живут здесь, в базе rtm_admin: у постов нет другого
// сервиса-владельца, а в канал их отправляет бот по событиям из Kafka.
package post

import (
	"fmt"
	"html"
	"io"
	"strings"
	"time"
	"unicode/utf8"
)

type Status string

// Черновик виден только в панели. Запланированный опубликует планировщик
// admin-service, когда подойдёт время. Опубликованный ушёл боту: бот
// выкладывает его в канал по post.published и правит по post.updated.
const (
	StatusDraft     Status = "draft"
	StatusScheduled Status = "scheduled"
	StatusPublished Status = "published"
)

type Kind string

const (
	KindPhoto Kind = "photo"
	KindVideo Kind = "video"
)

// Layout — как бот отправит альбом. Выбор есть только у поста с тремя и
// более вложениями: при двух и меньше пост всегда уходит группой.
type Layout string

const (
	// LayoutGroup — альбом Telegram (media group): плитка из всех вложений.
	LayoutGroup Layout = "group"
	// LayoutSlider — слайдшоу Telegram: одно rich-сообщение с <tg-slideshow>,
	// медиа листаются в самом посте, текст под ними.
	LayoutSlider Layout = "slider"
)

// MinSliderAttachments — слайдшоу из одного кадра — просто фото. С двух
// оно нужно хотя бы ради кнопок: к альбому Telegram их не прикрепляет.
const MinSliderAttachments = 2

func (l Layout) Valid() bool { return l == LayoutGroup || l == LayoutSlider }

// OrGroup — пустой режим означает группу: так записаны посты, созданные до
// появления поля.
func (l Layout) OrGroup() Layout {
	if l == "" {
		return LayoutGroup
	}
	return l
}

// Format — разметка Text. Пустой — HTML: так записаны посты, созданные до
// появления поля.
type Format string

const (
	// FormatHTML — Telegram-HTML как есть.
	FormatHTML Format = "html"
	// FormatMarkdown — Markdown, переводится в Telegram-HTML при отправке.
	FormatMarkdown Format = "markdown"
)

func (f Format) Valid() bool { return f == FormatHTML || f == FormatMarkdown }

func (f Format) OrHTML() Format {
	if f == "" {
		return FormatHTML
	}
	return f
}

// Button — кнопка-ссылка под постом.
type Button struct {
	Text string
	URL  string
}

// Source — откуда вложение: залито в S3 или указано ссылкой.
type Source string

const (
	SourceUpload Source = "upload"
	// SourceURL — внешняя ссылка: Telegram скачивает файл по ней сам.
	SourceURL Source = "url"
)

// Лимиты Telegram Bot API: альбом — до 10 элементов, подпись к медиа —
// до 1024 символов, текст без медиа — до 4096 (считаются видимые символы,
// без разметки). Размеры — для отправки по URL (фото 5 МБ, прочее 20 МБ):
// бот передаёт ссылку из события, не перекачивая файл.
const (
	MaxAttachments   = 10
	MaxTextLength    = 4096
	MaxCaptionLength = 1024
	MaxTitleLength   = 255
	MaxURLLength     = 2048

	// Кнопки: в ряду Telegram показывает до 8, рядов больше 10 в канале
	// никто не листает. Подпись длиннее 64 символов не влезет в кнопку.
	MaxButtonRows       = 10
	MaxButtonsPerRow    = 8
	MaxButtonTextLength = 64

	MaxPhotoSize = 5 << 20
	MaxVideoSize = 20 << 20

	// MaxScheduleAhead — дальше планировать незачем: такой пост скорее
	// забытый черновик, чем план.
	MaxScheduleAhead = 365 * 24 * time.Hour
)

// AllowedMimeTypes — что Telegram принимает в альбом как фото и видео.
// GIF сюда не входит: в канале это анимация, в альбом её не положить.
var AllowedMimeTypes = map[string]Kind{
	"image/jpeg": KindPhoto,
	"image/png":  KindPhoto,
	"image/webp": KindPhoto,
	"video/mp4":  KindVideo,
}

type Attachment struct {
	ID       uint
	Position uint
	Kind     Kind
	Source   Source
	URL      string
	// StorageKey — ключ объекта в S3, пустой у ссылок. Объекты
	// content-addressed и разделяются между сущностями, поэтому при снятии
	// вложения их не удаляем.
	StorageKey string
	MimeType   string
	FileName   string
	Size       int64
	Width      int
	Height     int
}

// Actor — кто совершил действие. Имя хранится рядом с id: списку постов
// нужен автор, а ходить за именами в auth ради каждой страницы незачем.
type Actor struct {
	ID   uint
	Name string
}

type Post struct {
	ID uint
	// Version растёт с каждой правкой: по нему панель ловит одновременное
	// редактирование, а бот — устаревшие снимки.
	Version uint
	Status  Status
	// Title — заголовок: в канале первая строка жирным.
	Title string
	// Text — текст в разметке Format. В канал уходит Rendered().
	Text        string
	Format      Format
	Buttons     [][]Button
	Attachments []Attachment
	Layout      Layout
	// Delivery — чем закончилась отправка в канал. Правит только бот.
	Delivery Delivery

	Author      Actor
	CreatedAt   time.Time
	UpdatedAt   time.Time
	ScheduledAt *time.Time
	ScheduledBy *Actor
	PublishedAt *time.Time
	PublishedBy *Actor
}

// Rendered — сообщение для канала в Telegram-HTML: заголовок жирным,
// под ним текст.
func (p *Post) Rendered() string {
	body := p.Text
	if p.Format == FormatMarkdown {
		body = RenderMarkdown(body)
	}
	body = strings.TrimSpace(body)
	title := strings.TrimSpace(p.Title)
	switch {
	case title == "":
		return body
	case body == "":
		return "<b>" + html.EscapeString(title) + "</b>"
	default:
		return "<b>" + html.EscapeString(title) + "</b>\n\n" + body
	}
}

// Validate проверяет пост на совместимость с каналом.
func (p *Post) Validate() error {
	// Битая кодировка — ошибка клиента: без проверки она дошла бы до
	// Postgres и вернулась как 500.
	if !utf8.ValidString(p.Title) {
		return ErrInvalidEncoding("title")
	}
	if !utf8.ValidString(p.Text) {
		return ErrInvalidEncoding("text")
	}
	if n := utf8.RuneCountInString(p.Title); n > MaxTitleLength {
		return ErrTitleTooLong(n)
	}
	// Пустой режим — группа: так записаны посты, созданные до появления поля.
	if p.Layout != "" && !p.Layout.Valid() {
		return ErrInvalidLayout(string(p.Layout))
	}
	if p.Layout == LayoutSlider && len(p.Attachments) < MinSliderAttachments {
		return ErrSliderTooSmall(len(p.Attachments))
	}
	if len(p.Attachments) > MaxAttachments {
		return ErrTooManyAttachments(len(p.Attachments))
	}
	if p.Format != "" && !p.Format.Valid() {
		return ErrInvalidFormat(string(p.Format))
	}
	if err := validateButtons(p.Buttons); err != nil {
		return err
	}
	if len(p.Buttons) > 0 && len(p.Attachments) > 1 && p.Layout.OrGroup() == LayoutGroup {
		return ErrButtonsInAlbum()
	}

	visible, err := VisibleLength(p.Rendered())
	if err != nil {
		return ErrInvalidMarkup(err.Error())
	}
	limit := MaxTextLength
	if len(p.Attachments) > 0 {
		limit = MaxCaptionLength
	}
	if visible > limit {
		return ErrTextTooLong(limit, visible)
	}
	return nil
}

func validateButtons(rows [][]Button) error {
	if len(rows) > MaxButtonRows {
		return ErrTooManyButtonRows(len(rows))
	}
	for _, row := range rows {
		if len(row) == 0 {
			return ErrInvalidButton("button row is empty")
		}
		if len(row) > MaxButtonsPerRow {
			return ErrInvalidButton(fmt.Sprintf("row has %d buttons, max %d", len(row), MaxButtonsPerRow))
		}
		for _, b := range row {
			if !utf8.ValidString(b.Text) || !utf8.ValidString(b.URL) {
				return ErrInvalidEncoding("buttons")
			}
			if n := utf8.RuneCountInString(b.Text); strings.TrimSpace(b.Text) == "" || n > MaxButtonTextLength {
				return ErrInvalidButton(fmt.Sprintf("button text must be 1-%d characters", MaxButtonTextLength))
			}
			if !IsLinkURL(b.URL) || len(b.URL) > MaxURLLength || strings.ContainsAny(b.URL, " \n") {
				return ErrInvalidButton("button URL must be a public http(s) or tg:// link: " + b.URL)
			}
		}
	}
	return nil
}

// isEmpty: заголовок тоже текст — пост из одного заголовка отправится.
func (p *Post) isEmpty() bool {
	return strings.TrimSpace(p.Rendered()) == "" && len(p.Attachments) == 0
}

// readyToSend — общая проверка перед публикацией и планированием: Telegram
// отвергнет сообщение без текста и медиа.
func (p *Post) readyToSend() error {
	if p.Status == StatusPublished {
		return ErrAlreadyPublished(p.ID)
	}
	if p.isEmpty() {
		return ErrEmptyPost()
	}
	return p.Validate()
}

// Publish отдаёт пост боту сейчас — из черновика или из расписания.
func (p *Post) Publish(by Actor, at time.Time) error {
	if err := p.readyToSend(); err != nil {
		return err
	}
	p.Status = StatusPublished
	p.PublishedBy = &by
	p.PublishedAt = &at
	p.ScheduledAt = nil
	p.ScheduledBy = nil
	p.Version++
	p.AwaitDelivery()
	return nil
}

// Schedule ставит пост в расписание. Повторный вызов переносит время.
func (p *Post) Schedule(by Actor, at, now time.Time) error {
	if err := p.readyToSend(); err != nil {
		return err
	}
	if !at.After(now) {
		return ErrScheduleInPast()
	}
	if at.Sub(now) > MaxScheduleAhead {
		return ErrScheduleTooFar()
	}
	p.Status = StatusScheduled
	p.ScheduledAt = &at
	p.ScheduledBy = &by
	p.Version++
	return nil
}

// Unschedule возвращает запланированный пост в черновики.
func (p *Post) Unschedule() error {
	if p.Status != StatusScheduled {
		return ErrNotScheduled(p.ID)
	}
	p.Status = StatusDraft
	p.ScheduledAt = nil
	p.ScheduledBy = nil
	p.Version++
	return nil
}

// CanDelete: опубликованный пост уже в канале, и удаление из панели
// разошлось бы с тем, что видят подписчики.
func (p *Post) CanDelete() error {
	if p.Status == StatusPublished {
		return ErrDeletePublished(p.ID)
	}
	return nil
}

// NewUpload — файл, который ещё предстоит залить. Open вместо байтов:
// файлы читаются по одному, а не держатся в памяти всем запросом.
type NewUpload struct {
	FileName string
	Size     int64
	Open     func() (io.ReadCloser, error)
}

type SlotKind int

const (
	// SlotExisting — оставить сохранённое вложение по ID.
	SlotExisting SlotKind = iota
	// SlotFile — новый файл по индексу в Files.
	SlotFile
	// SlotURL — ссылка по индексу в URLs.
	SlotURL
)

// Slot — место в итоговом альбоме.
type Slot struct {
	Kind  SlotKind
	ID    uint
	Index int
}

type CreateParams struct {
	Author Actor
	Title  string
	Text   string
	// Format — пусто значит HTML.
	Format  Format
	Buttons [][]Button
	// Layout — пусто значит группа.
	Layout Layout
	Files  []NewUpload
	URLs   []string
	// Order — порядок альбома. Пустой — файлы, затем ссылки.
	Order []Slot
}

// UpdateParams — правка: nil не трогает поле. ReplaceAttachments
// отделяет «вложения не трогать» от «снять все»: по пустому списку это не
// различить. Order — итоговый альбом целиком; пустой Order — новые файлы,
// затем ссылки.
type UpdateParams struct {
	ID uint
	// Version — версия, которую видел редактор. 0 — без проверки.
	Version uint
	Title   *string
	Text    *string
	Format  *Format
	Buttons *[][]Button
	Layout  *Layout

	ReplaceAttachments bool
	Order              []Slot
	Files              []NewUpload
	URLs               []string
}

// PublishParams — публикация сейчас или, с ScheduledAt, по расписанию.
type PublishParams struct {
	ID          uint
	Version     uint
	By          Actor
	ScheduledAt *time.Time
}

// VersionedParams — действие над постом без данных: снять с расписания,
// удалить.
type VersionedParams struct {
	ID      uint
	Version uint
}

// ListParams — отбор постов. Пустой статус — все.
type ListParams struct {
	Page     int
	PageSize int
	Status   Status
	Search   string
}

// Counts — число постов по статусам для вкладок списка. Поиск учитывается,
// статус — нет: вкладки показывают, сколько найдётся в каждой.
type Counts struct {
	Draft     int64
	Scheduled int64
	Published int64
}

func (c Counts) All() int64 { return c.Draft + c.Scheduled + c.Published }

type Page struct {
	Items    []Post
	Total    int64
	Page     int
	PageSize int
	Counts   Counts
}
