package push

type Application struct {
	SendToUser *SendToUserHandler
	Broadcast  *BroadcastHandler
}
