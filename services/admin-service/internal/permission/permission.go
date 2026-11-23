// Package permission — коды прав admin-service. Каждый новый эндпоинт панели добавляет свой код сюда.
package permission

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/rbac"

const Service = "admin-service"

const (
	UserRead   = "admin.user.read"
	UserManage = "admin.user.manage"
	// Категории меток: чтение отдельно от управления, потому что
	// список нужен и для фильтров, а правка — только администратору.
	CategoryRead   = "admin.category.read"
	CategoryManage = "admin.category.manage"
	// Метки: чтение отдельно от модерации — список открывают многие,
	// а снимать метки с карты и удалять их доверено не всем.
	MarkRead     = "admin.mark.read"
	MarkModerate = "admin.mark.moderate"
	MarkManage   = "admin.mark.manage"
	// Комментарии: чтение отдельно от модерации — ленту под меткой
	// смотрят многие, а снимать комментарии доверено не всем.
	CommentRead     = "admin.comment.read"
	CommentModerate = "admin.comment.moderate"
	// Модерация: тикеты. Назначение отдельно от просмотра — отдавать тикет
	// конкретному модератору доверено не всем.
	ModerationRead     = "admin.moderation.read"
	ModerationAssign   = "admin.moderation.assign"
	ModerationReassign = "admin.moderation.reassign"
	ModerationTake     = "admin.moderation.take"
	ModerationReview   = "admin.moderation.review"
	// Достопримечательности: чтение отдельно от управления — справочник
	// виден всем, кто открывает раздел, а наполнять карту доверено не всем.
	AttractionRead   = "admin.attraction.read"
	AttractionManage = "admin.attraction.manage"
	// Push: одно право на адресную отправку и рассылку — писать
	// пользователям от имени сервиса доверено не всем.
	NotificationSend = "admin.notification.send"
	// Мониторинг: метрики Prometheus и логи Loki через прокси. Только
	// чтение, но в логах бывают персональные данные — право отдельное.
	MonitoringRead = "admin.monitoring.read"
	// Посты Telegram-канала: публикация отдельно от правки черновиков —
	// писать в канал от имени проекта доверено не всем.
	PostRead    = "admin.post.read"
	PostManage  = "admin.post.manage"
	PostPublish = "admin.post.publish"
	// Интеграции: токен бота даёт писать в канал от имени проекта,
	// поэтому смена отдельно от просмотра.
	IntegrationRead   = "admin.integration.read"
	IntegrationManage = "admin.integration.manage"
)

// Sections — названия разделов панели по ресурсу кода (admin.<ресурс>.<действие>).
// Нужны странице прав: группировать коды без них пришлось бы по сырому ресурсу.
var Sections = map[string]string{
	"user":         "Пользователи",
	"category":     "Категории меток",
	"mark":         "Метки",
	"comment":      "Комментарии",
	"moderation":   "Модерация",
	"attraction":   "Достопримечательности",
	"notification": "Push-уведомления",
	"monitoring":   "Мониторинг",
	"post":         "Посты Telegram-канала",
	"integration":  "Интеграции",
}

var All = []rbac.Permission{
	{Code: UserRead, Description: "Админ-панель: список и карточка пользователей (данные, бан, сессии)"},
	{Code: UserManage, Description: "Админ-панель: изменение данных профиля пользователя"},
	{Code: CategoryRead, Description: "Админ-панель: просмотр категорий меток"},
	{Code: CategoryManage, Description: "Админ-панель: создание, изменение и удаление категорий меток"},
	{Code: MarkRead, Description: "Админ-панель: список и карточка публичных меток"},
	{Code: MarkModerate, Description: "Админ-панель: скрытие, удаление и восстановление меток"},
	{Code: MarkManage, Description: "Админ-панель: изменение названия и описания метки"},
	{Code: CommentRead, Description: "Админ-панель: просмотр комментариев под метками"},
	{Code: CommentModerate, Description: "Админ-панель: снятие и восстановление комментариев"},
	{Code: ModerationRead, Description: "Админ-панель: просмотр тикетов модерации"},
	{Code: ModerationAssign, Description: "Админ-панель: назначение тикета модератору"},
	{Code: ModerationReassign, Description: "Админ-панель: переназначение тикета младшего модератора"},
	{Code: ModerationTake, Description: "Админ-панель: взять тикет в работу"},
	{Code: ModerationReview, Description: "Админ-панель: принятие решения по тикету"},
	{Code: AttractionRead, Description: "Админ-панель: справочник достопримечательностей"},
	{Code: AttractionManage, Description: "Админ-панель: создание, изменение и удаление достопримечательностей"},
	{Code: NotificationSend, Description: "Админ-панель: отправка push-уведомлений пользователю и рассылка всем"},
	{Code: MonitoringRead, Description: "Админ-панель: состояние сервисов — метрики Prometheus и логи Loki"},
	{Code: PostRead, Description: "Админ-панель: просмотр постов Telegram-канала"},
	{Code: PostManage, Description: "Админ-панель: создание и изменение постов Telegram-канала"},
	{Code: PostPublish, Description: "Админ-панель: публикация постов в Telegram-канал"},
	{Code: IntegrationRead, Description: "Админ-панель: просмотр интеграций (токен скрыт маской)"},
	{Code: IntegrationManage, Description: "Админ-панель: подключение и отключение бота Telegram-канала"},
}
