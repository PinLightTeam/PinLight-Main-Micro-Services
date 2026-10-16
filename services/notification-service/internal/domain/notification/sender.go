package notification

import "context"

type Message struct {
	Token   string
	Title   string
	Content string
	Data    map[string]string
}

// MaxBatch — потолок FCM на одну пачку SendEach.
const MaxBatch = 500

type Sender interface {
	Send(ctx context.Context, mess Message) error

	// SendEach отправляет пачку до MaxBatch сообщений за один запрос.
	// Ошибки по сообщениям лежат в срезе по индексу (nil — доставлено),
	// а error — отказ всей пачки.
	SendEach(ctx context.Context, msgs []Message) ([]error, error)
}
