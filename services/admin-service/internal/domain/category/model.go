// Package category — категории меток в админ-панели.
package category

// Category — категория меток. Источник данных — mark-service,
// admin-service только оркестрирует запросы панели.
type Category struct {
	ID           uint
	CategoryName string
	Color        string
	Icon         string
	// Выключенная категория не предлагается при создании метки,
	// но остаётся у уже созданных.
	IsActive bool
}

// CreateParams — создание категории.
type CreateParams struct {
	CategoryName string
	Color        string
	Icon         string
}

// UpdateParams — изменение. nil означает «не трогать поле».
type UpdateParams struct {
	CategoryName *string
	Color        *string
	Icon         *string
	IsActive     *bool
}
