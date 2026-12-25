package content

import (
	"context"
	"encoding/json"
	"testing"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
	pnlcommentclient "github.com/PinLightTeam/pnl-pkg/grpcclients/commentadmin"
	pnlmarkclient "github.com/PinLightTeam/pnl-pkg/grpcclients/markadmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/stretchr/testify/require"
)

func TestGetValidatesExistenceWithoutAcceptingGoneContent(t *testing.T) {
	for _, tc := range []struct {
		name, entity string
		marks        MarkAPI
		comments     CommentAPI
		status       int
	}{
		{"mark missing", cases.EntityMark, &fakeMarks{err: pnlmarkclient.ErrMarkNotFound}, nil, 404},
		{"hidden", cases.EntityMark, &fakeMarks{item: &pnlmarkclient.Mark{IsHidden: true}}, nil, 404},
		{"deleted", cases.EntityMark, &fakeMarks{item: &pnlmarkclient.Mark{IsDeleted: true}}, nil, 404},
		{"comment missing", cases.EntityComment, nil, &fakeComments{err: pnlcommentclient.ErrCommentNotFound}, 404},
		{"removed", cases.EntityComment, nil, &fakeComments{item: &pnlcommentclient.Comment{Status: "removed_by_moderator"}}, 404},
		{"disabled", cases.EntityMark, nil, nil, 503},
		{"unavailable", cases.EntityComment, nil, &fakeComments{err: pnlcommentclient.ErrServiceUnavailable}, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := NewGateway(tc.marks, tc.comments).Get(context.Background(), tc.entity, 42)
			var domain pnlapperror.DomainError
			require.ErrorAs(t, err, &domain)
			require.Equal(t, tc.status, domain.HTTPStatus())
		})
	}
}

func TestGetBuildsSnapshotInExistingPanelFormat(t *testing.T) {
	g := NewGateway(&fakeMarks{item: &pnlmarkclient.Mark{ID: 42, UserID: 7, MarkName: "Park"}}, &fakeComments{item: &pnlcommentclient.Comment{ID: 81, Content: "text", Status: "active", EntityType: "mark_action", EntityID: 42, Author: pnlcommentclient.Author{ID: 8}}})
	for _, tc := range []struct {
		entity string
		author uint
		key    string
	}{{cases.EntityMark, 7, "markName"}, {cases.EntityComment, 8, "content"}} {
		author, snapshot, err := g.Get(context.Background(), tc.entity, 42)
		require.NoError(t, err)
		require.Equal(t, tc.author, author)
		raw, err := json.Marshal(snapshot)
		require.NoError(t, err)
		require.Contains(t, string(raw), `"`+tc.key+`":`)
	}
}
