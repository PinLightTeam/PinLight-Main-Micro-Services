// Package push — ручные push-уведомления из админ-панели.
package push

// Push — содержимое уведомления. Источник доставки — notification-service,
// admin-service только проверяет права и передаёт запрос.
type Push struct {
	Title string
	Body  string
	// Data — полезная нагрузка для приложения, например link → deep link.
	Data map[string]string
}

// Result — итог отправки одному пользователю по его устройствам.
type Result struct {
	Devices int
	Sent    int
	Failed  int
	// Skipped — уведомления на устройстве выключены целиком.
	Skipped int
}
