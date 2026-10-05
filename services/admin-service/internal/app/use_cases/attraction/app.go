package attraction

type Application struct {
	List   *ListHandler
	Get    *GetHandler
	Create *CreateHandler
	Update *UpdateHandler
	Delete *DeleteHandler
}
