package post

type Application struct {
	List       *ListHandler
	Get        *GetHandler
	Create     *CreateHandler
	Update     *UpdateHandler
	Publish    *PublishHandler
	Unschedule *UnscheduleHandler
	Delete     *DeleteHandler
	// PublishDue вызывает планировщик, а не HTTP.
	PublishDue *PublishDueHandler
	// ReportDelivery вызывает бот по gRPC.
	ReportDelivery *ReportDeliveryHandler
	RetryDelivery  *RetryDeliveryHandler
}
