package post

import (
	"context"

	"go.uber.org/zap"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

type ListHandler struct {
	repo   Repository
	logger *zap.Logger
}

func NewListHandler(repo Repository, logger *zap.Logger) *ListHandler {
	return &ListHandler{repo: repo, logger: logger}
}

func (h *ListHandler) Handle(ctx context.Context, params post.ListParams) (post.Page, error) {
	return h.repo.List(ctx, params)
}

type GetHandler struct {
	repo   Repository
	logger *zap.Logger
}

func NewGetHandler(repo Repository, logger *zap.Logger) *GetHandler {
	return &GetHandler{repo: repo, logger: logger}
}

func (h *GetHandler) Handle(ctx context.Context, id uint) (*post.Post, error) {
	return h.repo.Get(ctx, id)
}
