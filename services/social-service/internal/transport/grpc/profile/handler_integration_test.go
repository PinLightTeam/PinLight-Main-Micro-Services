package profile

import (
	"context"
	"math/rand/v2"
	"testing"

	pnldbtest "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/model"
	domain "github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/domain/service/profile"
	"github.com/RealTimeMap/RealTimeMap-backend/services/social-service/internal/infrastructure/persistence/postgres"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type profilePublisher struct{ calls int }

func (p *profilePublisher) PublishProfileUpdated(context.Context, *model.Profile) error {
	p.calls++
	return nil
}

func TestIntegrationUpdateUserProfile(t *testing.T) {
	db := pnldbtest.Open(t, "rtm_social")
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	id := uint(900000000 + rand.IntN(100000000))
	tag := uuid.NewString()
	require.NoError(t, tx.Create(&model.Profile{UserID: id, Username: "before", Tag: tag}).Error)
	publisher := &profilePublisher{}
	svc := domain.NewProfileService(postgres.NewPgProfileRepository(tx, zap.NewNop()), nil, nil, nil, publisher, zap.NewNop())
	handler := NewHandler(svc, zap.NewNop())
	req := &pnlpb.AdminUpdateProfileRequest{Id: uint64(id), Username: "after", Tag: tag}
	resp, err := handler.UpdateUserProfile(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, "after", resp.GetUsername())
	require.Equal(t, 1, publisher.calls)
	req.Tag = "invalid tag!"
	_, err = handler.UpdateUserProfile(context.Background(), req)
	require.Equal(t, codes.InvalidArgument, status.Code(err))
	require.Equal(t, 1, publisher.calls)
	otherTag := uuid.NewString()
	require.NoError(t, tx.Create(&model.Profile{UserID: id + 1, Username: "other", Tag: otherTag}).Error)
	req.Tag = otherTag
	_, err = handler.UpdateUserProfile(context.Background(), req)
	require.Equal(t, codes.AlreadyExists, status.Code(err))
	require.Equal(t, 1, publisher.calls)
}
