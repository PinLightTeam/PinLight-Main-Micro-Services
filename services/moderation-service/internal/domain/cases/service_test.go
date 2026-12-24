package cases

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type memoryRepository struct {
	record *Model
}

func (r *memoryRepository) Create(_ context.Context, obj *Model) error {
	obj.ID = 1
	r.record = obj
	return nil
}

func (r *memoryRepository) GetByID(_ context.Context, id uint) (*Model, error) {
	if r.record == nil || r.record.ID != id {
		return nil, ErrCaseNotFound(id)
	}
	return r.record, nil
}

func (r *memoryRepository) GetList(_ context.Context, filter Filter) ([]Model, int64, error) {
	if r.record == nil || (filter.Status != nil && r.record.Status != *filter.Status) {
		return []Model{}, 0, nil
	}
	return []Model{*r.record}, 1, nil
}

func (r *memoryRepository) Update(_ context.Context, obj *Model) error {
	if r.record == nil || r.record.ID != obj.ID {
		return ErrCaseNotFound(obj.ID)
	}
	r.record = obj
	return nil
}

func (r *memoryRepository) Review(_ context.Context, id uint, status Status, moderatorID uint, verdict string) error {
	if r.record == nil || r.record.ID != id {
		return ErrCaseNotFound(id)
	}
	if r.record.Status == Pending &&
		r.record.ModeratorID != nil && *r.record.ModeratorID != moderatorID {
		return ErrCaseAlreadyReviewed(id, r.record.Status)
	}
	if r.record.Status != New && r.record.Status != Pending {
		return ErrCaseAlreadyReviewed(id, r.record.Status)
	}
	r.record.Status = status
	r.record.ModeratorID = &moderatorID
	r.record.Type = Moderator
	r.record.Verdict = verdict
	return nil
}

func (r *memoryRepository) Reject(ctx context.Context, id uint, moderatorID uint, verdict string, deactivate func(*Model) error) (*Model, error) {
	obj, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if obj.Status != New && obj.Status != Pending ||
		(obj.Status == Pending && obj.ModeratorID != nil && *obj.ModeratorID != moderatorID) {
		return nil, ErrCaseAlreadyReviewed(id, obj.Status)
	}
	if err := deactivate(obj); err != nil {
		return nil, err
	}
	if err := r.Review(ctx, id, Rejected, moderatorID, verdict); err != nil {
		return nil, err
	}
	return obj, nil
}

func (r *memoryRepository) Assign(_ context.Context, id uint, moderatorID uint, expectedModeratorID *uint) error {
	if r.record == nil || r.record.ID != id {
		return ErrCaseNotFound(id)
	}
	if r.record.Status != New && r.record.Status != Pending {
		return ErrCaseAlreadyReviewed(id, r.record.Status)
	}
	if (r.record.ModeratorID == nil) != (expectedModeratorID == nil) ||
		(r.record.ModeratorID != nil && *r.record.ModeratorID != *expectedModeratorID) {
		return ErrCaseAlreadyReviewed(id, r.record.Status)
	}
	r.record.Status = Pending
	r.record.ModeratorID = &moderatorID
	r.record.Type = Moderator
	return nil
}

func (r *memoryRepository) Delete(_ context.Context, id uint) error {
	if r.record == nil || r.record.ID != id {
		return ErrCaseNotFound(id)
	}
	r.record = nil
	return nil
}

func TestServicesCaseCRUD(t *testing.T) {
	repo := &memoryRepository{}
	service := NewServices(repo, noopContent{}, zap.NewNop())
	ctx := context.Background()

	created, err := service.CreateCase(ctx, CreateCaseParams{
		EntityType: "mark",
		EntityID:   42,
		AuthorID:   7,
		Snapshot:   map[string]interface{}{"title": "Original"},
	})
	require.NoError(t, err)
	require.Equal(t, uint(1), created.ID)
	require.Equal(t, uint(42), created.EntityID)

	var snapshot map[string]interface{}
	require.NoError(t, json.Unmarshal(created.Snapshot, &snapshot))
	require.Equal(t, "Original", snapshot["title"])

	got, err := service.GetCase(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, created, got)

	created.Status = Rejected
	updated, err := service.UpdateCase(ctx, created)
	require.NoError(t, err)
	require.Equal(t, Rejected, updated.Status)

	require.NoError(t, service.DeleteCase(ctx, created.ID))
	_, err = service.GetCase(ctx, created.ID)
	require.Error(t, err)
}

func TestUpdateCaseRejectsNil(t *testing.T) {
	service := NewServices(&memoryRepository{}, noopContent{}, zap.NewNop())

	_, err := service.UpdateCase(context.Background(), nil)
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 422, domainErr.HTTPStatus())
	require.Equal(t, "case", domainErr.ToValidation()[0].Loc[1])
}

func TestCaseErrorsAreDomainErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		httpStatus int
	}{
		{name: "not found", err: ErrCaseNotFound(1), httpStatus: 404},
		{name: "database failure", err: ErrCaseDatabase("create", errors.New("db down")), httpStatus: 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var domainErr pnlapperror.DomainError
			require.ErrorAs(t, tt.err, &domainErr)
			require.Equal(t, tt.httpStatus, domainErr.HTTPStatus())
		})
	}
}

func TestReviewCaseTracksModeratorAndRejectsSecondDecision(t *testing.T) {
	repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, Status: New, Type: System}}
	service := NewServices(repo, noopContent{}, zap.NewNop())

	reviewed, err := service.ReviewCase(context.Background(), 1, Pending, 7, "")
	require.NoError(t, err)
	require.Equal(t, Pending, reviewed.Status)
	require.Equal(t, Moderator, reviewed.Type)
	require.Equal(t, uint(7), *reviewed.ModeratorID)

	reviewed, err = service.ReviewCase(context.Background(), 1, Confirmed, 7, "  Допустимо  ")
	require.NoError(t, err)
	require.Equal(t, Confirmed, reviewed.Status)
	require.Equal(t, "Допустимо", reviewed.Verdict)

	_, err = service.ReviewCase(context.Background(), 1, Rejected, 9, "Причина")
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 409, domainErr.HTTPStatus())
}

type noopContent struct{}

func (noopContent) Deactivate(context.Context, string, uint, uint) error { return nil }

type fakeContent struct {
	calls       int
	entityType  string
	entityID    uint
	moderatorID uint
	err         error
}

func (f *fakeContent) Deactivate(_ context.Context, entityType string, entityID, moderatorID uint) error {
	f.calls++
	f.entityType, f.entityID, f.moderatorID = entityType, entityID, moderatorID
	return f.err
}

func TestReviewCaseRejectDeactivatesContentBeforeSaving(t *testing.T) {
	repo := &memoryRepository{record: &Model{
		Model: gorm.Model{ID: 1}, EntityType: EntityMark, EntityID: 42, Status: Pending, ModeratorID: ptr(uint(7)),
	}}
	content := &fakeContent{}
	service := NewServices(repo, content, zap.NewNop())

	reviewed, err := service.ReviewCase(context.Background(), 1, Rejected, 7, "Нарушение")
	require.NoError(t, err)
	require.Equal(t, Rejected, reviewed.Status)
	require.Equal(t, "Нарушение", reviewed.Verdict)
	require.Equal(t, 1, content.calls)
	require.Equal(t, EntityMark, content.entityType)
	require.Equal(t, uint(42), content.entityID)
	require.Equal(t, uint(7), content.moderatorID)
}

func TestReviewCaseRejectKeepsCaseOpenWhenContentUnavailable(t *testing.T) {
	repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, EntityType: EntityComment, EntityID: 5, Status: New}}
	content := &fakeContent{err: ErrContentUnavailable(EntityComment, errors.New("down"))}
	service := NewServices(repo, content, zap.NewNop())

	_, err := service.ReviewCase(context.Background(), 1, Rejected, 7, "Нарушение")
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 503, domainErr.HTTPStatus())
	require.Equal(t, New, repo.record.Status)
}

func TestDecisionValidatesVerdict(t *testing.T) {
	for _, status := range []Status{Confirmed, Rejected} {
		invalid := []string{strings.Repeat("а", 2001)}
		if status == Rejected {
			invalid = append(invalid, "", " \n ")
		}
		for _, verdict := range invalid {
			repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, Status: New}}
			content := &fakeContent{}
			service := NewServices(repo, content, zap.NewNop())
			_, err := service.ReviewCase(context.Background(), 1, status, 7, verdict)
			var domainErr pnlapperror.DomainError
			require.ErrorAs(t, err, &domainErr)
			require.Equal(t, 422, domainErr.HTTPStatus())
			require.Equal(t, New, repo.record.Status)
			require.Zero(t, content.calls)
		}
	}
}

func TestConfirmAllowsEmptyVerdict(t *testing.T) {
	for _, verdict := range []string{"", " \n "} {
		repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, Status: New}}
		content := &fakeContent{}
		service := NewServices(repo, content, zap.NewNop())

		reviewed, err := service.ReviewCase(context.Background(), 1, Confirmed, 7, verdict)
		require.NoError(t, err)
		require.Equal(t, Confirmed, reviewed.Status)
		require.Empty(t, reviewed.Verdict)
		require.Zero(t, content.calls)
	}
}

func TestReviewCaseConfirmAndTakeLeaveContentActive(t *testing.T) {
	repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, EntityType: EntityMark, EntityID: 42, Status: New}}
	content := &fakeContent{}
	service := NewServices(repo, content, zap.NewNop())

	_, err := service.ReviewCase(context.Background(), 1, Pending, 7, "")
	require.NoError(t, err)
	_, err = service.ReviewCase(context.Background(), 1, Confirmed, 7, "Допустимо")
	require.NoError(t, err)
	require.Zero(t, content.calls)
}

func TestReviewCaseOnlyAssigneeCanDecide(t *testing.T) {
	repo := &memoryRepository{record: &Model{
		Model: gorm.Model{ID: 1}, EntityType: EntityMark, EntityID: 42, Status: Pending, ModeratorID: ptr(uint(7)),
	}}
	content := &fakeContent{}
	service := NewServices(repo, content, zap.NewNop())

	for _, status := range []Status{Confirmed, Rejected} {
		_, err := service.ReviewCase(context.Background(), 1, status, 9, "Решение")
		var domainErr pnlapperror.DomainError
		require.ErrorAs(t, err, &domainErr)
		require.Equal(t, 409, domainErr.HTTPStatus())
	}
	require.Zero(t, content.calls)
}

func ptr[T any](v T) *T { return &v }

type fakeAccess struct {
	moderators  map[uint]bool
	err         error
	canReassign bool
}

func (f fakeAccess) CanReassign(_ context.Context, _, _ uint) (bool, error) {
	return f.canReassign, f.err
}

func (f fakeAccess) IsModerator(_ context.Context, userID uint) (bool, error) {
	return f.moderators[userID], f.err
}

func TestReviewAdminCaseRequiresModerator(t *testing.T) {
	repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, Status: New}}
	svc := NewServices(repo, noopContent{}, zap.NewNop(), WithAccess(fakeAccess{
		moderators: map[uint]bool{7: true},
	}))
	_, err := svc.ReviewAdminCase(context.Background(), 1, Pending, 8, "")
	var domainErr pnlapperror.DomainError
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, 403, domainErr.HTTPStatus())
	require.Equal(t, New, repo.record.Status)

	item, err := svc.ReviewAdminCase(context.Background(), 1, Pending, 7, "")
	require.NoError(t, err)
	require.Equal(t, Pending, item.Status)
	require.Equal(t, uint(7), *item.ModeratorID)
}

func TestAssignCase(t *testing.T) {
	ctx := context.Background()
	newService := func(status Status, access AccessGateway) (*Services, *memoryRepository) {
		repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, EntityType: EntityMark, EntityID: 42, Status: status}}
		return NewServices(repo, noopContent{}, zap.NewNop(), WithAccess(access)), repo
	}
	statusOf := func(err error) int {
		var domainErr pnlapperror.DomainError
		require.ErrorAs(t, err, &domainErr)
		return domainErr.HTTPStatus()
	}

	t.Run("assigns moderator and takes the case", func(t *testing.T) {
		service, repo := newService(New, fakeAccess{moderators: map[uint]bool{7: true}})
		got, err := service.AssignCase(ctx, 1, 7, 1)
		require.NoError(t, err)
		require.Equal(t, Pending, got.Status)
		require.Equal(t, uint(7), *repo.record.ModeratorID)
	})

	t.Run("reassigns a taken case", func(t *testing.T) {
		service, repo := newService(Pending, fakeAccess{moderators: map[uint]bool{7: true, 9: true}, canReassign: true})
		repo.record.ModeratorID = ptr(uint(7))
		_, err := service.AssignCase(ctx, 1, 9, 1)
		require.NoError(t, err)
		require.Equal(t, uint(9), *repo.record.ModeratorID)
	})

	t.Run("rejects reassignment without permission or sufficient rank", func(t *testing.T) {
		service, repo := newService(Pending, fakeAccess{moderators: map[uint]bool{9: true}})
		repo.record.ModeratorID = ptr(uint(7))
		_, err := service.AssignCase(ctx, 1, 9, 1)
		require.Equal(t, 403, statusOf(err))
		require.Equal(t, uint(7), *repo.record.ModeratorID)
	})

	t.Run("rejects assignee without moderator role", func(t *testing.T) {
		service, repo := newService(New, fakeAccess{})
		_, err := service.AssignCase(ctx, 1, 7, 1)
		require.Equal(t, 422, statusOf(err))
		require.Nil(t, repo.record.ModeratorID)
	})

	t.Run("rejects closed case", func(t *testing.T) {
		service, _ := newService(Confirmed, fakeAccess{moderators: map[uint]bool{7: true}})
		_, err := service.AssignCase(ctx, 1, 7, 1)
		require.Equal(t, 409, statusOf(err))
	})

	t.Run("fails when auth is unavailable", func(t *testing.T) {
		service, repo := newService(New, fakeAccess{err: ErrAccessUnavailable(errors.New("down"))})
		_, err := service.AssignCase(ctx, 1, 7, 1)
		require.Equal(t, 503, statusOf(err))
		require.Nil(t, repo.record.ModeratorID)
	})

	t.Run("fails closed without access gateway", func(t *testing.T) {
		repo := &memoryRepository{record: &Model{Model: gorm.Model{ID: 1}, Status: New}}
		_, err := NewServices(repo, noopContent{}, zap.NewNop()).AssignCase(ctx, 1, 7, 1)
		require.Equal(t, 503, statusOf(err))
	})

	t.Run("requires moderator id", func(t *testing.T) {
		service, _ := newService(New, fakeAccess{})
		_, err := service.AssignCase(ctx, 1, 0, 1)
		require.Equal(t, 422, statusOf(err))
	})
}
