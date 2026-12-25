package post

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	pnlstorage "github.com/PinLightTeam/pnl-pkg/media/s3"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

// uploader заливает вложения в S3 по одному: так в памяти лежит не больше
// одного файла, а не весь запрос.
type uploader struct {
	storage FileStorage
}

func (u uploader) uploadAll(ctx context.Context, files []post.NewUpload) ([]post.Attachment, error) {
	out := make([]post.Attachment, 0, len(files))
	for _, f := range files {
		a, err := u.upload(ctx, f)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (u uploader) upload(ctx context.Context, f post.NewUpload) (post.Attachment, error) {
	if f.Size > post.MaxVideoSize {
		return post.Attachment{}, post.ErrFileTooLarge(f.FileName, post.MaxVideoSize)
	}

	data, err := readFile(f)
	if err != nil {
		return post.Attachment{}, err
	}

	// Тип — по содержимому, а не по расширению или заголовку клиента.
	mimeType := http.DetectContentType(data)
	kind, ok := post.AllowedMimeTypes[mimeType]
	if !ok {
		return post.Attachment{}, post.ErrUnsupportedFile(f.FileName, mimeType)
	}
	limit := int64(post.MaxPhotoSize)
	if kind == post.KindVideo {
		limit = post.MaxVideoSize
	}
	if int64(len(data)) > limit {
		return post.Attachment{}, post.ErrFileTooLarge(f.FileName, limit)
	}

	obj, err := u.storage.Upload(ctx, data, pnlstorage.UploadOptions{
		FileName: f.FileName,
		Category: pnlstorage.CategoryPost,
		MimeType: mimeType,
		MaxSize:  limit,
	})
	if err != nil {
		if errors.Is(err, pnlstorage.ErrInvalidMimeType) {
			return post.Attachment{}, post.ErrUnsupportedFile(f.FileName, mimeType)
		}
		return post.Attachment{}, post.ErrStorageUnavailable(err)
	}

	return post.Attachment{
		Kind:       kind,
		Source:     post.SourceUpload,
		URL:        obj.URL,
		StorageKey: obj.StorageKey,
		MimeType:   mimeType,
		FileName:   f.FileName,
		Size:       obj.Size,
		Width:      obj.Width,
		Height:     obj.Height,
	}, nil
}

func readFile(f post.NewUpload) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", f.FileName, err)
	}
	defer r.Close()

	// +1 байт: отличаем файл ровно по лимиту от превышающего.
	data, err := io.ReadAll(io.LimitReader(r, post.MaxVideoSize+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", f.FileName, err)
	}
	if len(data) > post.MaxVideoSize {
		return nil, post.ErrFileTooLarge(f.FileName, post.MaxVideoSize)
	}
	return data, nil
}
