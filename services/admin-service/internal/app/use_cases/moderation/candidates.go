package moderation

import (
	"context"
	"errors"

	"github.com/RealTimeMap/RealTimeMap-backend/pkg/apperror"
	profileclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/profile"
	userclient "github.com/RealTimeMap/RealTimeMap-backend/pkg/clients/user"
	"github.com/RealTimeMap/RealTimeMap-backend/pkg/rbac"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
)

type candidateUsers interface {
	ListUsers(context.Context, user.ListFilter) (user.Page, error)
}

type candidateAccess interface {
	GetUserAccess(context.Context, int64) (*userclient.Access, error)
}

type candidateProfiles interface {
	GetUserProfileByIDs(context.Context, []uint) ([]*profileclient.UserProfile, error)
}

type Candidate struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Tag      string `json:"tag"`
	Avatar   string `json:"avatar"`
}

type CandidatePage struct {
	Items    []Candidate `json:"items"`
	NextPage *int        `json:"nextPage"`
}

type CandidatesHandler struct {
	users    candidateUsers
	access   candidateAccess
	profiles candidateProfiles
}

func NewCandidatesHandler(users candidateUsers, access candidateAccess, profiles candidateProfiles) *CandidatesHandler {
	return &CandidatesHandler{users: users, access: access, profiles: profiles}
}

func (h *CandidatesHandler) Handle(ctx context.Context, search string, page int) (CandidatePage, error) {
	if h.profiles == nil {
		return CandidatePage{}, apperror.NewServiceUnavailableError("social-service", errors.New("profile service is not configured"))
	}
	const batchSize = 50
	active := true
	users, err := h.users.ListUsers(ctx, user.ListFilter{Page: page, PageSize: batchSize, Search: search, IsActive: &active})
	if err != nil {
		return CandidatePage{}, err
	}
	ids := make([]uint, 0, len(users.Items))
	for _, u := range users.Items {
		access, err := h.access.GetUserAccess(ctx, u.ID)
		if err != nil {
			return CandidatePage{}, apperror.NewServiceUnavailableError("auth-service", err)
		}
		if rbac.IsModeratorOrHigher(access.Roles, access.IsSuperuser) {
			ids = append(ids, uint(u.ID))
		}
	}
	result := CandidatePage{Items: []Candidate{}}
	if len(ids) > 0 {
		profiles, err := h.profiles.GetUserProfileByIDs(ctx, ids)
		if err != nil {
			return CandidatePage{}, apperror.NewServiceUnavailableError("social-service", err)
		}
		allowed := make(map[uint]bool, len(ids))
		for _, id := range ids {
			allowed[id] = true
		}
		for _, p := range profiles {
			if p != nil && allowed[p.ID] {
				result.Items = append(result.Items, Candidate{ID: p.ID, Username: p.Username, Tag: p.Tag, Avatar: p.Avatar})
			}
		}
	}
	if int64(page*batchSize) < users.Total {
		next := page + 1
		result.NextPage = &next
	}
	return result, nil
}
