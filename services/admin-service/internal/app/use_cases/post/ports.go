package post

import (
	"context"
	"time"

	pnlstorage "github.com/PinLightTeam/pnl-pkg/media/s3"
	pnltypes "github.com/PinLightTeam/pnl-pkg/types"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

// Repository — посты в rtm_admin. Методы работают в транзакции из ctx,
// если она открыта.
type Repository interface {
	List(ctx context.Context, params post.ListParams) (post.Page, error)
	Get(ctx context.Context, id uint) (*post.Post, error)
	// GetForUpdate блокирует строку до конца транзакции: две правки одного
	// поста не должны выпустить два события с одной версией.
	GetForUpdate(ctx context.Context, id uint) (*post.Post, error)
	Create(ctx context.Context, p *post.Post) error
	// Update сохраняет пост. replaceAttachments — заменить вложения
	// на p.Attachments: новые (ID = 0) вставляются, отсутствующие удаляются.
	Update(ctx context.Context, p *post.Post, replaceAttachments bool) error
	// UpdateDelivery пишет только результат отправки, не трогая версию.
	UpdateDelivery(ctx context.Context, id uint, d post.Delivery) error
	Delete(ctx context.Context, id uint) error
	// DueForUpdate — запланированные посты, чьё время пришло, под
	// блокировкой SKIP LOCKED: две реплики не опубликуют один пост дважды.
	DueForUpdate(ctx context.Context, now time.Time, limit int) ([]post.Post, error)
}

// Events кладёт событие в outbox той же транзакцией, что и пост: событие
// уходит в Kafka тогда и только тогда, когда правка сохранена.
type Events interface {
	Enqueue(ctx context.Context, eventType string, p *post.Post) error
}

type TxManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type FileStorage interface {
	Upload(ctx context.Context, data []byte, opts pnlstorage.UploadOptions) (*pnltypes.Photo, error)
}

// UnavailableStorage — заглушка на случай недоступного S3 при старте:
// загрузка файла отвечает 503, остальное в разделе работает.
type UnavailableStorage struct {
	Cause error
}

func (s UnavailableStorage) Upload(context.Context, []byte, pnlstorage.UploadOptions) (*pnltypes.Photo, error) {
	return nil, post.ErrStorageUnavailable(s.Cause)
}
