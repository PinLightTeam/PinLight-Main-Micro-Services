// Package mark_admin — сценарии просмотра и модерации меток
// для админ-панели.
package mark_admin

type Application struct {
	List *ListMarksHandler
	Get  *GetMarkHandler
	Edit *EditHandler

	// Модерация: снятие метки с карты и удаление с возможностью вернуть.
	SetHidden *SetHiddenHandler
	Delete    *DeleteHandler
	Restore   *RestoreHandler
}
