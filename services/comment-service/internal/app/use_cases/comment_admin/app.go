// Package comment_admin — сценарии просмотра и модерации комментариев
// для админ-панели.
//
// Отдельно от comment_action: там лента приложения, где действует автор
// и проверяется владение. Здесь действует администрация, владение не
// проверяется, а удалённые комментарии входят в выдачу наравне с живыми.
package comment_admin

type Application struct {
	List *ListHandler
	Get  *GetHandler

	// Модерация: снятие комментария и возврат ошибочно снятого.
	Remove  *RemoveHandler
	Restore *RestoreHandler
}
