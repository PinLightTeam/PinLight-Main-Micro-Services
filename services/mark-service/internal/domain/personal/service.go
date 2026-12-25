package personal

import (
	"context"

	pnldbtx "github.com/PinLightTeam/pnl-pkg/infrastructure/database/txmanager"
	pnls3 "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnlimagevalidator "github.com/PinLightTeam/pnl-pkg/media/validator"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"go.uber.org/zap"
)

type Service struct {
	repo         Repository
	groupRepo    GroupRepository
	revisionRepo RevisionRepository
	store        pnls3.Storage
	tx           pnldbtx.TxManager
	logger       *zap.Logger
}

func NewService(repo Repository, groupRepo GroupRepository, revisionRepo RevisionRepository, tx pnldbtx.TxManager, store pnls3.Storage, logger *zap.Logger) *Service {
	return &Service{
		repo:         repo,
		groupRepo:    groupRepo,
		revisionRepo: revisionRepo,
		tx:           tx,
		store:        store,
		logger:       logger,
	}
}

const maxPhotos int = 3

func (s *Service) uploadPhotos(ctx context.Context, photos []pnlimagevalidator.PhotoInput) (pnltypes.Photos, error) {
	// Подготовка файлов для загрузки
	fileUploads := make([]pnls3.FileUpload, 0, len(photos))

	for _, photo := range photos {
		fileUploads = append(fileUploads, pnls3.FileUpload{
			Data: photo.Data,
			Options: pnls3.UploadOptions{
				FileName: photo.FileName,
				Category: pnls3.CategoryMarkPhoto,
				MaxSize:  5 * 1024 * 1024, // 5MB
				Optimize: false,           // Отключаем оптимизацию для ускорения
			},
		})
	}

	// Загрузка всех фото
	uploadedPhotos, err := s.store.UploadMultiple(ctx, fileUploads)
	if err != nil {
		return nil, err
	}

	return uploadedPhotos, nil
}
