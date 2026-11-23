package user

type Application struct {
	List          *ListUsersHandler
	Get           *GetUserHandler
	Card          *GetCardHandler
	UpdateProfile *UpdateProfileHandler
}
