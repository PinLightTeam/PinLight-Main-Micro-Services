package mark

import (
	"time"

	pnls3 "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlimagevalidator "github.com/PinLightTeam/pnl-pkg/media/validator"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark/category"
)

const (
	maxPhotosPerMark = 10  // Максимум 10 фото
	maxMarksPerDay   = 100 // Лимит на создание меток для пользователя TODO уменьшить для production версии
)

type CreateMarkParams struct {
	MarkName       string
	AdditionalInfo *string
	CategoryId     uint
	StartAt        time.Time
	EndAt          *time.Time
	Geom           pnltypes.Point
	Geohash        string
	Photos         []pnlimagevalidator.PhotoInput // Чистые данные: []byte + filename
}

type UpdateMarkParams struct {
	MarkName       string
	AdditionalInfo *string
	EndAt          *time.Time

	PhotosToDelete []string
	Photos         []pnlimagevalidator.PhotoInput
}

type Service struct {
	markRepo     Repository
	categoryRepo category.Repository

	store  pnls3.Storage
	logger *zap.Logger
}

func NewService(
	markRepo Repository, categoryRepo category.Repository,
	store pnls3.Storage, logger *zap.Logger,
) *Service {
	return &Service{
		markRepo:     markRepo,
		categoryRepo: categoryRepo,
		store:        store,
		logger:       logger,
	}
}
