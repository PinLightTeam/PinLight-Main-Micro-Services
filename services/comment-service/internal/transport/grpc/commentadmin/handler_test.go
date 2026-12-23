package commentadmin

import (
	"context"
	"testing"

	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/commentadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/app/use_cases/comment_admin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/comment-service/internal/domain/comment"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type getterStub struct{}

func (getterStub) GetByID(context.Context, uint) (*comment.Comment, error) {
	return &comment.Comment{Model: gorm.Model{ID: 81}, UserID: 7, Content: "Text", Status: comment.CommentActive, EntityType: comment.EntityMark, EntityID: 42}, nil
}

func TestGetCommentIncludesOwnerAndTarget(t *testing.T) {
	h := NewHandler(&comment_admin.Application{Get: comment_admin.NewGetHandler(getterStub{})}, zap.NewNop())
	item, err := h.GetComment(context.Background(), &pnlpb.GetCommentRequest{Id: 81})
	require.NoError(t, err)
	require.Equal(t, uint32(7), item.GetAuthor().GetId())
	require.Equal(t, uint32(42), item.GetEntityId())
	require.Equal(t, "mark_action", item.GetEntityType())
	require.Equal(t, "Text", item.GetContent())
	_, err = h.GetComment(context.Background(), &pnlpb.GetCommentRequest{})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
