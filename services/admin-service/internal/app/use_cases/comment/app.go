package comment

type Application struct {
	List *ListHandler

	// Модерация: снятие комментария и возврат ошибочно снятого.
	Remove  *RemoveHandler
	Restore *RestoreHandler
}
