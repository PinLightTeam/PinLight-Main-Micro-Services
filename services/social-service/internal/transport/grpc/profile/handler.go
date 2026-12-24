package profile

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/model"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/service/profile"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Handler struct {
	pnlpb.UnimplementedProfileServiceServer

	service *profile.Service
	logger  *zap.Logger
}

func NewHandler(service *profile.Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) GetUserProfileByID(ctx context.Context, req *pnlpb.ProfileRequest) (*pnlpb.ProfileResponse, error) {
	p, err := h.service.GetProfile(ctx, uint(req.GetId()))
	if err != nil {
		var notFound *pnlapperror.NotFoundError
		if errors.As(err, &notFound) {
			return nil, status.Errorf(codes.NotFound, "profile %d not found", req.GetId())
		}
		h.logger.Error("GetUserProfileByID failed", zap.Error(err), zap.Uint64("id", req.GetId()))
		return nil, status.Error(codes.Internal, "internal error")
	}
	return toResponse(p), nil
}

func (h *Handler) GetUserProfileByIDs(ctx context.Context, req *pnlpb.MultipleProfileRequest) (*pnlpb.MultipleProfileResponse, error) {
	ids := make([]uint, 0, len(req.GetIds()))
	for _, r := range req.GetIds() {
		ids = append(ids, uint(r.GetId()))
	}

	profiles, err := h.service.GetProfilesByIDs(ctx, ids)
	if err != nil {
		h.logger.Error("GetUserProfileByIDs failed", zap.Error(err), zap.Int("ids_count", len(ids)))
		return nil, status.Error(codes.Internal, "internal error")
	}

	out := make([]*pnlpb.ProfileResponse, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, toResponse(p))
	}
	return &pnlpb.MultipleProfileResponse{Profiles: out}, nil
}

func (h *Handler) UpdateUserProfile(ctx context.Context, req *pnlpb.AdminUpdateProfileRequest) (*pnlpb.ProfileResponse, error) {
	name, tag := strings.TrimSpace(req.GetUsername()), strings.TrimSpace(req.GetTag())
	if req.GetId() == 0 || name == "" || utf8.RuneCountInString(name) > 64 || tag == "" || utf8.RuneCountInString(tag) > 64 {
		return nil, status.Error(codes.InvalidArgument, "invalid profile data")
	}
	p, err := h.service.UpdateProfile(ctx, profile.UpdateProfileInput{UserID: uint(req.GetId()), Username: &name, Tag: &tag})
	if err != nil {
		var notFound *pnlapperror.NotFoundError
		if errors.As(err, &notFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		var conflict *pnlapperror.ConflictError
		if errors.As(err, &conflict) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}
		var domainErr pnlapperror.DomainError
		if errors.As(err, &domainErr) && domainErr.HTTPStatus() == 422 {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		h.logger.Error("UpdateUserProfile failed", zap.Error(err), zap.Uint64("id", req.GetId()))
		return nil, status.Error(codes.Internal, "internal error")
	}
	return toResponse(p), nil
}

func toResponse(p *model.Profile) *pnlpb.ProfileResponse {
	return &pnlpb.ProfileResponse{
		Id:       uint64(p.UserID),
		Username: p.Username,
		Tag:      p.Tag,
		Avatar:   p.Avatar.URL,
		IsAdmin:  p.IsAdmin,
	}
}
