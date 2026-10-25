package fcm

import (
	"context"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/notification-service/internal/domain/notification"
)

type FirebaseSender struct {
	cli *messaging.Client

	logger *zap.Logger
}

var androidTTL = 1 * time.Hour

const webIcon = "/pwa-192x192.png"

func NewFirebaseSender(ctx context.Context, projectID string, logger *zap.Logger) (notification.Sender, error) {
	config := &firebase.Config{ProjectID: projectID}

	sdk, err := firebase.NewApp(ctx, config)
	if err != nil {
		return nil, err
	}

	cli, err := sdk.Messaging(ctx)
	if err != nil {
		return nil, err
	}

	return &FirebaseSender{
		cli:    cli,
		logger: logger,
	}, nil
}

func (s *FirebaseSender) Send(ctx context.Context, mess notification.Message) error {
	response, err := s.cli.Send(ctx, toMessage(mess))
	if err != nil {
		err = classify(err)
		s.logger.Error("firebase sending via error", zap.Error(err))
		return err
	}

	s.logger.Info("send notification", zap.String("result", response))
	return nil
}

func (s *FirebaseSender) SendEach(ctx context.Context, msgs []notification.Message) ([]error, error) {
	if len(msgs) == 0 {
		return nil, nil
	}

	batch := make([]*messaging.Message, 0, len(msgs))
	for _, m := range msgs {
		batch = append(batch, toMessage(m))
	}

	response, err := s.cli.SendEach(ctx, batch)
	if err != nil {
		err = classify(err)
		s.logger.Error("firebase batch sending error", zap.Int("size", len(msgs)), zap.Error(err))
		return nil, err
	}

	errs := make([]error, len(msgs))
	for i, r := range response.Responses {
		if !r.Success {
			errs[i] = classify(r.Error)
			s.logger.Warn("firebase message rejected", zap.Int("index", i), zap.Error(errs[i]))
		}
	}

	s.logger.Info("send notification batch",
		zap.Int("success", response.SuccessCount), zap.Int("failure", response.FailureCount))
	return errs, nil
}

func toMessage(mess notification.Message) *messaging.Message {
	return &messaging.Message{
		Data: mess.Data,
		Notification: &messaging.Notification{
			Title: mess.Title,
			Body:  mess.Content,
		},
		Android: &messaging.AndroidConfig{
			TTL: &androidTTL,
			Notification: &messaging.AndroidNotification{
				Color: "#973bff",
			},
		},
		// Web-уведомление показывает Firebase SDK в service worker, иконка — отсюда
		Webpush: &messaging.WebpushConfig{
			Notification: &messaging.WebpushNotification{
				Icon: webIcon,
			},
		},
		Token: mess.Token,
	}
}
