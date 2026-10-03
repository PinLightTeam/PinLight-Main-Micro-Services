package category

type Application struct {
	Create *CreateCategoryHandler
	Get    *GetterCategoryHandler

	// Управление из админ-панели.
	ListAll *ListAllCategoriesHandler
	GetByID *GetCategoryHandler
	Update  *UpdateCategoryHandler
	Delete  *DeleteCategoryHandler
}
