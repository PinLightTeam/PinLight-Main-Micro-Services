package mark

type Application struct {
	List *ListHandler
	Get  *GetHandler
	Edit *EditHandler

	// Модерация: снятие метки с карты и удаление с возможностью вернуть.
	SetHidden *SetHiddenHandler
	Delete    *DeleteHandler
	Restore   *RestoreHandler
}
