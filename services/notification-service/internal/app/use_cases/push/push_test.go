package push

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/notification"
	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/token"
)

// senderStub отвечает ошибкой на токены из fail.
type senderStub struct {
	fail map[string]error
	sent []string
}

func (s *senderStub) SendEach(_ context.Context, msgs []notification.Message) ([]error, error) {
	errs := make([]error, len(msgs))
	for i, m := range msgs {
		if err, ok := s.fail[m.Token]; ok {
			errs[i] = err
			continue
		}
		s.sent = append(s.sent, m.Token)
	}
	return errs, nil
}

type devicesStub []token.Model

func (d devicesStub) GetUserDevices(context.Context, uint) ([]token.Model, error) {
	return d, nil
}

type cleanerStub struct{ revoked []string }

func (c *cleanerStub) DeleteByTokens(_ context.Context, tokens []string) (int64, error) {
	c.revoked = append(c.revoked, tokens...)
	return int64(len(tokens)), nil
}

func TestSendToUser(t *testing.T) {
	devices := devicesStub{
		// Тип выключен — системному push это не мешает.
		{Token: "muted-chat", Settings: token.Settings{Enabled: true, Muted: map[string]bool{"chat": true}}},
		{Token: "disabled", Settings: token.Settings{Enabled: false}},
		{Token: "dead", Settings: token.DefaultSettings()},
		{Token: "flaky", Settings: token.DefaultSettings()},
	}
	sender := &senderStub{fail: map[string]error{
		"dead":  fmt.Errorf("%w: unregistered", notification.ErrTokenInvalid),
		"flaky": fmt.Errorf("%w: unavailable", notification.ErrTransient),
	}}
	cleaner := &cleanerStub{}

	h := NewSendToUserHandler(devices, sender, cleaner, zap.NewNop())
	res, err := h.Handle(context.Background(), 1, Push{Title: "t", Body: "b"})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}

	want := Result{Devices: 4, Sent: 1, Failed: 2, Skipped: 1}
	if res != want {
		t.Errorf("result = %+v, want %+v", res, want)
	}
	if len(cleaner.revoked) != 1 || cleaner.revoked[0] != "dead" {
		t.Errorf("revoked = %v, want [dead]: отзывать можно только недействительные токены", cleaner.revoked)
	}
}

func TestPushValidate(t *testing.T) {
	tests := []struct {
		name string
		push Push
		ok   bool
	}{
		{"валидный", Push{Title: "t", Body: "b", Data: map[string]string{"link": "x"}}, true},
		{"пустой заголовок", Push{Title: "  ", Body: "b"}, false},
		{"пустой текст", Push{Title: "t"}, false},
		{"зарезервированный ключ FCM", Push{Title: "t", Body: "b", Data: map[string]string{"google.x": "1"}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.push.validate()
			if (err == nil) != tt.ok {
				t.Errorf("validate() = %v, ok = %v", err, tt.ok)
			}
		})
	}
}

// Отказ всей пачки не теряется молча: устройства уходят в failed.
func TestDeliverBatchError(t *testing.T) {
	devices := []token.Model{{Token: "a", Settings: token.DefaultSettings()}}
	res, _, err := deliver(context.Background(), failingSender{}, devices, Push{Title: "t", Body: "b"})
	if err == nil || res.Failed != 1 {
		t.Errorf("res = %+v, err = %v; want failed=1 и ошибку", res, err)
	}
}

type failingSender struct{}

func (failingSender) SendEach(context.Context, []notification.Message) ([]error, error) {
	return nil, errors.New("boom")
}
