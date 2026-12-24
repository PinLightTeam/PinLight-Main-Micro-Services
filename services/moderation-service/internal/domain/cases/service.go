package cases

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	pnlpagination "github.com/PinLightTeam/pnl-pkg/pagination"
	"go.uber.org/zap"
)

type Services struct {
	repo    Repository
	content ContentGateway
	access  AccessGateway

	logger *zap.Logger
}

// Option настраивает необязательные зависимости сервиса.
type Option func(*Services)

// WithAccess подключает auth-сервис: без него назначать тикеты нельзя,
// потому что роль исполнителя проверить не по чему.
func WithAccess(access AccessGateway) Option {
	return func(s *Services) { s.access = access }
}

func NewServices(repo Repository, content ContentGateway, logger *zap.Logger, opts ...Option) *Services {
	s := &Services{
		repo:    repo,
		content: content,
		logger:  logger,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

type CreateCaseParams struct {
	EntityType    string
	EntityID      uint
	AuthorID      uint
	Snapshot      any
	SourceEventID string
}

func (s *Services) CreateCase(ctx context.Context, params CreateCaseParams) (*Model, error) {
	raw, err := json.Marshal(params.Snapshot)
	if err != nil {
		return nil, ErrCaseSnapshotInvalid()
	}
	obj := &Model{
		EntityType: params.EntityType,
		EntityID:   params.EntityID,
		AuthorID:   params.AuthorID,
		Snapshot:   raw,
	}
	if params.SourceEventID != "" {
		obj.SourceEventID = &params.SourceEventID
	}

	if err := s.repo.Create(ctx, obj); err != nil {
		return nil, err
	}

	return obj, nil
}

func (s *Services) GetCase(ctx context.Context, id uint) (*Model, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Services) GetCases(ctx context.Context, params GetCasesParams) (pnlpagination.Response[Model], error) {
	params.Pagination.Defaults()
	records, total, err := s.repo.GetList(ctx, Filter{
		Pagination: params.Pagination,
		Status:     params.Status,
		EntityType: params.EntityType,
	})
	if err != nil {
		return pnlpagination.Response[Model]{}, err
	}
	return pnlpagination.NewResponse(records, params.Pagination, total), nil
}

type GetCasesParams struct {
	Pagination pnlpagination.Params
	Status     *Status
	EntityType *string
}

func (s *Services) UpdateCase(ctx context.Context, obj *Model) (*Model, error) {
	if obj == nil {
		return nil, ErrCaseRequired()
	}
	if err := s.repo.Update(ctx, obj); err != nil {
		return nil, err
	}
	return obj, nil
}

func (s *Services) ReviewCase(ctx context.Context, id uint, status Status, moderatorID uint, verdict string) (*Model, error) {
	if status != Pending && status != Confirmed && status != Rejected {
		return nil, ErrCaseStatusUnavailable(string(status))
	}
	verdict = strings.TrimSpace(verdict)
	if (status == Rejected && verdict == "") ||
		((status == Confirmed || status == Rejected) && utf8.RuneCountInString(verdict) > 2000) {
		return nil, ErrCaseVerdictInvalid()
	}
	if status == Pending {
		verdict = ""
	}

	if status == Rejected {
		return s.repo.Reject(ctx, id, moderatorID, verdict, func(obj *Model) error {
			if err := s.content.Deactivate(ctx, obj.EntityType, obj.EntityID, moderatorID); err != nil {
				s.logger.Error("failed to deactivate rejected content",
					zap.Uint("case_id", id),
					zap.String("entity_type", obj.EntityType),
					zap.Uint("entity_id", obj.EntityID),
					zap.Error(err),
				)
				return err
			}
			return nil
		})
	}

	obj, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if obj.Status != New && obj.Status != Pending {
		return nil, ErrCaseAlreadyReviewed(id, obj.Status)
	}
	// Взятый в работу тикет закрепляется за взявшим модератором.
	if obj.Status == Pending && obj.ModeratorID != nil && *obj.ModeratorID != moderatorID {
		return nil, ErrCaseAlreadyReviewed(id, obj.Status)
	}

	if err := s.repo.Review(ctx, id, status, moderatorID, verdict); err != nil {
		return nil, err
	}
	obj.Status = status
	obj.ModeratorID = &moderatorID
	obj.Type = Moderator
	obj.Verdict = verdict
	return obj, nil
}

// ReviewAdminCase verifies the actor using the authorization service.
func (s *Services) ReviewAdminCase(ctx context.Context, id uint, status Status, moderatorID uint, verdict string) (*Model, error) {
	if moderatorID == 0 {
		return nil, ErrCaseModeratorRequired()
	}
	if s.access == nil {
		return nil, ErrAccessUnavailable(errors.New("auth-service client is not configured"))
	}
	ok, err := s.access.IsModerator(ctx, moderatorID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrModeratorRequired()
	}
	return s.ReviewCase(ctx, id, status, moderatorID, verdict)
}

// AssignCase назначает незакрытый тикет модератору: тикет уходит в pending
// и закрепляется за ним, решить его может только он. Назначить можно
// и уже взятый тикет — это переназначение. assignedBy нужен только логу.
func (s *Services) AssignCase(ctx context.Context, id, moderatorID, assignedBy uint) (*Model, error) {
	if moderatorID == 0 {
		return nil, ErrCaseModeratorRequired()
	}
	if s.access == nil {
		return nil, ErrAccessUnavailable(errors.New("auth-service client is not configured"))
	}

	obj, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if obj.Status != New && obj.Status != Pending {
		return nil, ErrCaseAlreadyReviewed(id, obj.Status)
	}

	ok, err := s.access.IsModerator(ctx, moderatorID)
	if err != nil {
		s.logger.Error("failed to check assignee role",
			zap.Uint("case_id", id), zap.Uint("moderator_id", moderatorID), zap.Error(err))
		return nil, err
	}
	if !ok {
		return nil, ErrAssigneeNotModerator(moderatorID)
	}

	if obj.ModeratorID != nil && *obj.ModeratorID != moderatorID {
		allowed, err := s.access.CanReassign(ctx, assignedBy, *obj.ModeratorID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, ErrReassignmentForbidden()
		}
	}

	if err := s.repo.Assign(ctx, id, moderatorID, obj.ModeratorID); err != nil {
		return nil, err
	}
	s.logger.Info("moderation case assigned",
		zap.Uint("case_id", id),
		zap.Uint("moderator_id", moderatorID),
		zap.Uint("assigned_by", assignedBy),
	)

	obj.Status = Pending
	obj.ModeratorID = &moderatorID
	obj.Type = Moderator
	return obj, nil
}

func (s *Services) DeleteCase(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
