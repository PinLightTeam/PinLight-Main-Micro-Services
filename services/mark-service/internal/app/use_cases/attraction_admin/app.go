// Package attraction_admin — сценарии справочника достопримечательностей
// для админ-панели.
//
// Чтение идёт через свой репозиторий (страница со счётчиком слайдов),
// запись — через доменный сервис attraction.Service: он уже проверяет
// slug, координаты, позиции слайдов и типы блоков и пишет слайды
// ассоциациями в одной транзакции. Своих проверок здесь нет намеренно,
// иначе они разъезжались бы с публичным REST при каждой правке.
package attraction_admin

type Application struct {
	List   *ListAttractionsHandler
	Get    *GetAttractionHandler
	Create *CreateHandler
	Update *UpdateHandler
	Delete *DeleteHandler
}
