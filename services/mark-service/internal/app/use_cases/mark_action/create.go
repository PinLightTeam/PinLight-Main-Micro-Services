package mark_action

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	pnlerror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlimagevalidator "github.com/PinLightTeam/pnl-pkg/media/validator"
	pnlrequest "github.com/PinLightTeam/pnl-pkg/transport/http/requestctx"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	pnlproducer "github.com/PinLightTeam/pnl-pkg/transport/kafka/producer"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
	"go.uber.org/zap"
)

type MarkCreateCommand struct {
	User           pnlrequest.UserInput
	MarkName       string
	AdditionalInfo *string
	CategoryId     uint
	StartAt        time.Time
	EndAt          *time.Time
	Geom           pnltypes.Point
	Geohash        string
	Photos         []pnlimagevalidator.PhotoInput
}

func (c MarkCreateCommand) Validate() error {
	if c.MarkName == "" {
		return pnlerror.NewRequiredError("markName")
	}
	if c.CategoryId < 0 {
		return pnlerror.NewFieldValidationError("category_id", "categoryID must be greater than 0", "value_error", c.CategoryId)
	}
	return nil
}

type MarkCreator interface {
	Create(ctx context.Context, user pnlrequest.UserInput, cmd mark.CreateMarkParams) (*mark.Mark, error)
}

type CreateMarkHandler struct {
	marks     MarkCreator
	publisher EventPublisher

	logger *zap.Logger
}

func NewCreateMarkHandler(marks MarkCreator, publisher EventPublisher, logger *zap.Logger) *CreateMarkHandler {
	return &CreateMarkHandler{
		marks:     marks,
		publisher: publisher,
		logger:    logger,
	}
}

func (h *CreateMarkHandler) Handle(ctx context.Context, cmd MarkCreateCommand) (MarkResult, error) {
	h.logger.Info("start create mark UseCase")
	if err := cmd.Validate(); err != nil {
		return MarkResult{}, err
	}

	obj, err := h.marks.Create(ctx, cmd.User, mark.CreateMarkParams{
		MarkName:       cmd.MarkName,
		AdditionalInfo: cmd.AdditionalInfo,
		CategoryId:     cmd.CategoryId,
		StartAt:        cmd.StartAt,
		EndAt:          cmd.EndAt,
		Geom:           cmd.Geom,
		Geohash:        cmd.Geohash,
		Photos:         cmd.Photos,
	})
	if err != nil {
		return MarkResult{}, err
	}

	h.publishCreated(ctx, obj, cmd.User.UserID)

	photos := make([]string, 0, len(obj.Photos))
	for _, photo := range obj.Photos {
		photos = append(photos, photo.URL)
	}

	return MarkResult{
		ID:       obj.ID,
		MarkName: obj.MarkName,
		Geom:     obj.Geom,
		Photos:   photos,
	}, nil
}

// publishCreated публикует событие создания метки.
// Ошибка публикации не влияет на результат операции — метка уже создана,
// поэтому сбой шины только логируется.
func (h *CreateMarkHandler) publishCreated(ctx context.Context, obj *mark.Mark, userID int) {
	if h.publisher == nil {
		return
	}

	payload := pnlevents.MarkPayload{
		MarkID:         int(obj.ID),
		CategoryID:     int(obj.CategoryID),
		OwnerID:        userID,
		MarkName:       obj.MarkName,
		AdditionalInfo: obj.AdditionalInfo,
		IsEnded:        obj.IsEnded,
	}
	snapshot, err := json.Marshal(struct {
		MarkName       string      `json:"markName"`
		AdditionalInfo *string     `json:"additionalInfo,omitempty"`
		Kind           mark.Kind   `json:"kind"`
		CategoryID     uint        `json:"categoryId"`
		CategoryName   string      `json:"categoryName"`
		Coordinates    []float64   `json:"coordinates"`
		Geohash        string      `json:"geohash"`
		StartAt        time.Time   `json:"startAt"`
		EndAt          time.Time   `json:"endAt"`
		Photos         interface{} `json:"photos"`
		IsEnded        bool        `json:"isEnded"`
	}{
		MarkName:       obj.MarkName,
		AdditionalInfo: obj.AdditionalInfo,
		Kind:           obj.Kind,
		CategoryID:     obj.CategoryID,
		CategoryName:   obj.Category.CategoryName,
		Coordinates:    []float64{obj.Geom.X(), obj.Geom.Y()},
		Geohash:        obj.Geohash,
		StartAt:        obj.StartAt,
		EndAt:          obj.EndAt,
		Photos:         obj.Photos,
		IsEnded:        obj.IsEnded,
	})
	if err != nil {
		h.logger.Error("marshal mark moderation snapshot failed", zap.Uint("mark_id", obj.ID), zap.Error(err))
	} else {
		payload.ModerationSnapshot = snapshot
	}

	now := time.Now()

	event := pnlevents.NewMarkCreate(payload)

	// key = ownerId для партиционирования: события одной метки/владельца в одну партицию.
	if err := h.publisher.PublishWithMeta(ctx, pnlproducer.EventMeta{
		EventType: "mark.created",
		UserID:    strconv.Itoa(int(obj.UserID)),
		SourceID:  strconv.Itoa(int(obj.ID)),
		Timestamp: now.Format(time.RFC3339),
	},
		event); err != nil {
		h.logger.Error("publish markCreated event failed", zap.Error(err))
	}

	h.publishTimeOfDay(ctx, obj, payload, now)
}

// publishTimeOfDay досылает событие о метке, созданной в ночные или ранние
// утренние часы — на них завязаны отдельные достижения.
func (h *CreateMarkHandler) publishTimeOfDay(
	ctx context.Context,
	obj *mark.Mark,
	payload pnlevents.MarkPayload,
	now time.Time,
) {
	eventType := pnlevents.MarkTimeOfDayEvent(now.Hour())
	if eventType == "" {
		return
	}

	// UserID в meta обязателен: gamification-service читает владельца метки
	// только из заголовка — в теле события он приходит как ownerId, а его
	// разбор там не предусмотрен.
	if err := h.publisher.PublishWithMeta(ctx, pnlproducer.EventMeta{
		EventType: eventType,
		UserID:    strconv.Itoa(int(obj.UserID)),
		SourceID:  strconv.Itoa(int(obj.ID)),
		Timestamp: now.Format(time.RFC3339),
	},
		pnlevents.NewMarkTimeOfDayEvent(eventType, payload)); err != nil {
		// Сбой досылки не трогает основное событие: метка создана, опыт за
		// неё начислится по markCreated, потеряется только достижение.
		h.logger.Error("publish mark time-of-day event failed",
			zap.String("event_type", eventType),
			zap.Error(err))
	}
}
