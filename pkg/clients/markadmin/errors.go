package markadmin

import "errors"

var (
	ErrServiceUnavailable = errors.New("mark-service unavailable")
	ErrNotFound           = errors.New("category not found")
	ErrMarkNotFound       = errors.New("mark not found")
	ErrAttractionNotFound = errors.New("attraction not found")
	// Slug уникален среди неудалённых: он попадает в публичные ссылки.
	ErrAttractionSlugTaken = errors.New("attraction slug already taken")
	// Категорию с метками удалить нельзя — её нужно выключить.
	ErrCategoryInUse  = errors.New("category is in use")
	ErrAlreadyExists  = errors.New("category already exists")
	ErrInvalidRequest = errors.New("invalid category data")
)
