package moderation

type Application struct {
	List       *ListHandler
	Queue      *QueueHandler
	Get        *GetHandler
	Assign     *AssignHandler
	Review     *ReviewHandler
	Candidates *CandidatesHandler
}
