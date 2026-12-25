// Package push — ручные уведомления из админ-панели: одному пользователю
// и рассылка всем.
//
// Отдельно от notify: там доменные события с отпиской по типам и
// схлопыванием серий, здесь разовое сообщение администрации, на которое
// действует только общий выключатель устройства.
package push

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/notification"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/token"
)

const (
	maxTitle    = 120
	maxBody     = 1000
	maxDataKeys = 10
)

type Application struct {
	SendToUser *SendToUserHandler
	Broadcast  *BroadcastHandler
}

// Push — содержимое уведомления.
type Push struct {
	Title string
	Body  string
	Data  map[string]string
}

// Result — итог отправки по устройствам.
type Result struct {
	Devices int
	Sent    int
	Failed  int
	// Skipped — уведомления на устройстве выключены целиком.
	Skipped int
}

func (r *Result) add(o Result) {
	r.Devices += o.Devices
	r.Sent += o.Sent
	r.Failed += o.Failed
	r.Skipped += o.Skipped
}

// Sender — пакетная отправка FCM.
type Sender interface {
	SendEach(ctx context.Context, msgs []notification.Message) ([]error, error)
}

// Cleaner отзывает мёртвые токены, найденные при отправке.
type Cleaner interface {
	DeleteByTokens(ctx context.Context, tokens []string) (int64, error)
}

func (p Push) validate() error {
	var errs []pnlapperror.DomainError

	switch title := strings.TrimSpace(p.Title); {
	case title == "":
		errs = append(errs, pnlapperror.NewRequiredError("title"))
	case utf8.RuneCountInString(title) > maxTitle:
		errs = append(errs, pnlapperror.NewTooLongError("title", maxTitle, p.Title))
	}

	switch body := strings.TrimSpace(p.Body); {
	case body == "":
		errs = append(errs, pnlapperror.NewRequiredError("body"))
	case utf8.RuneCountInString(body) > maxBody:
		errs = append(errs, pnlapperror.NewTooLongError("body", maxBody, p.Body))
	}

	if len(p.Data) > maxDataKeys {
		errs = append(errs, pnlapperror.NewFieldValidationError(
			"data", "too many keys", "value_error.dict.max_items", len(p.Data)))
	}
	for key := range p.Data {
		// Зарезервированные FCM ключи: с ними отвергается вся пачка.
		if key == "" || key == "from" || key == "message_type" ||
			strings.HasPrefix(key, "google.") || strings.HasPrefix(key, "gcm.") {
			errs = append(errs, pnlapperror.NewInvalidFormatError("data", "non-reserved key", key))
		}
	}

	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		return pnlapperror.NewMultipleErrors(errs...)
	}
}

// deliver отправляет push на устройства пачками FCM и возвращает итог
// вместе с токенами, которые FCM признал недействительными.
func deliver(ctx context.Context, sender Sender, devices []token.Model, p Push) (Result, []string, error) {
	res := Result{Devices: len(devices)}

	targets := make([]notification.Message, 0, len(devices))
	for _, d := range devices {
		// Пустой Kind — системная отправка: отписка по типам не действует.
		if !d.Allows("") {
			res.Skipped++
			continue
		}
		targets = append(targets, notification.Message{
			Token:   d.Token,
			Title:   p.Title,
			Content: p.Body,
			Data:    p.Data,
		})
	}

	var invalid []string
	for start := 0; start < len(targets); start += notification.MaxBatch {
		batch := targets[start:min(start+notification.MaxBatch, len(targets))]

		errs, err := sender.SendEach(ctx, batch)
		if err != nil {
			// Отказ всей пачки: остальные, скорее всего, упадут так же.
			res.Failed += len(targets) - start
			return res, invalid, err
		}

		for i, sendErr := range errs {
			if sendErr == nil {
				res.Sent++
				continue
			}
			res.Failed++
			if errors.Is(sendErr, notification.ErrTokenInvalid) {
				invalid = append(invalid, batch[i].Token)
			}
		}
	}

	return res, invalid, nil
}
