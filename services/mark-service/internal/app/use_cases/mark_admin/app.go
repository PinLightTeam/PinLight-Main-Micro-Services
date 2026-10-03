// Package mark_admin — сценарии просмотра меток для админ-панели.
//
// Только чтение: модерации меток в панели нет — решение по продукту.
package mark_admin

type Application struct {
	List *ListMarksHandler
	Get  *GetMarkHandler
}
