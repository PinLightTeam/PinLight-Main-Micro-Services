// Package permission — коды прав admin-service. Каждый новый эндпоинт панели добавляет свой код сюда.
package permission

import "github.com/RealTimeMap/RealTimeMap-backend/pkg/rbac"

const Service = "admin-service"

const (
	UserRead = "admin.user.read"
	// Категории меток: чтение отдельно от управления, потому что
	// список нужен и для фильтров, а правка — только администратору.
	CategoryRead   = "admin.category.read"
	CategoryManage = "admin.category.manage"
	// Метки: только чтение — модерации меток в панели нет.
	MarkRead = "admin.mark.read"
	// Достопримечательности: чтение отдельно от управления — справочник
	// виден всем, кто открывает раздел, а наполнять карту доверено не всем.
	AttractionRead   = "admin.attraction.read"
	AttractionManage = "admin.attraction.manage"
)

var All = []rbac.Permission{
	{Code: UserRead, Description: "Админ-панель: список и карточка пользователей (данные, бан, сессии)"},
	{Code: CategoryRead, Description: "Админ-панель: просмотр категорий меток"},
	{Code: CategoryManage, Description: "Админ-панель: создание, изменение и удаление категорий меток"},
	{Code: MarkRead, Description: "Админ-панель: список и карточка публичных меток"},
	{Code: AttractionRead, Description: "Админ-панель: справочник достопримечательностей"},
	{Code: AttractionManage, Description: "Админ-панель: создание, изменение и удаление достопримечательностей"},
}
