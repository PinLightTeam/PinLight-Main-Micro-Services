package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	pnlconsumer "github.com/PinLightTeam/pnl-pkg/transport/kafka/consumer"
	pnlevents "github.com/PinLightTeam/pnl-pkg/transport/kafka/events"
	"github.com/RealTimeMap/RealTimeMap-backend/services/moderation-service/internal/domain/cases"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type fakeCaseCreator struct {
	params cases.CreateCaseParams
	calls  int
	err    error
}

func (f *fakeCaseCreator) Enqueue(_ context.Context, params cases.CreateCaseParams) (*cases.QueueItem, error) {
	f.calls++
	f.params = params
	if f.err != nil {
		return nil, f.err
	}
	return &cases.QueueItem{}, nil
}

func TestHandleMessageEnqueuesCreatedEntities(t *testing.T) {
	markSnapshot := json.RawMessage(`{"markName":"Park","coordinates":[30.1,59.9]}`)
	tests := []struct {
		name       string
		event      any
		entityType string
		entityID   uint
		authorID   uint
		snapshot   string
	}{
		{
			name: "comment",
			event: pnlevents.NewCommentCreated(pnlevents.NewCommentPayload(
				81, 7, 42, "mark_action", "alice", nil, nil, "Looks good",
			)),
			entityType: commentEntityType,
			entityID:   81,
			authorID:   7,
			snapshot:   `"content":"Looks good"`,
		},
		{
			name: "mark",
			event: pnlevents.NewMarkCreate(pnlevents.MarkPayload{
				MarkID:             42,
				OwnerID:            7,
				MarkName:           "Park",
				ModerationSnapshot: markSnapshot,
			}),
			entityType: markEntityType,
			entityID:   42,
			authorID:   7,
			snapshot:   `"coordinates":[30.1,59.9]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			creator := &fakeCaseCreator{}
			handler := NewHandler(creator, zap.NewNop())
			body, err := json.Marshal(tt.event)
			require.NoError(t, err)

			err = handler.HandleMessage(context.Background(), kafka.Message{
				Topic: "source.events",
				Value: body,
			})
			require.NoError(t, err)
			require.Equal(t, 1, creator.calls)
			require.Equal(t, tt.entityType, creator.params.EntityType)
			require.Equal(t, tt.entityID, creator.params.EntityID)
			require.Equal(t, tt.authorID, creator.params.AuthorID)
			require.NotEmpty(t, creator.params.SourceEventID)
			snapshot, err := json.Marshal(creator.params.Snapshot)
			require.NoError(t, err)
			require.Contains(t, string(snapshot), tt.snapshot)
		})
	}
}

func TestHandleMessageSkipsUnrelatedEvents(t *testing.T) {
	creator := &fakeCaseCreator{}
	handler := NewHandler(creator, zap.NewNop())
	body, err := json.Marshal(pnlevents.NewCommentUpdated(pnlevents.CommentPayload{}))
	require.NoError(t, err)

	require.NoError(t, handler.HandleMessage(context.Background(), kafka.Message{Value: body}))
	require.Zero(t, creator.calls)
}

func TestHandleMessageRetriesPersistenceFailures(t *testing.T) {
	creator := &fakeCaseCreator{err: errors.New("database unavailable")}
	handler := NewHandler(creator, zap.NewNop())
	body, err := json.Marshal(pnlevents.NewCommentCreated(pnlevents.NewCommentPayload(
		81, 7, 42, "mark_action", "alice", nil, nil, "Looks good",
	)))
	require.NoError(t, err)

	err = handler.HandleMessage(context.Background(), kafka.Message{Value: body})
	require.ErrorIs(t, err, pnlconsumer.ErrRetryable)
}

func TestHandleMessageSkipsMalformedCreateEvent(t *testing.T) {
	creator := &fakeCaseCreator{}
	handler := NewHandler(creator, zap.NewNop())
	body, err := json.Marshal(pnlevents.NewCommentCreated(pnlevents.CommentPayload{
		CommentID: 81,
		UserID:    7,
	}))
	require.NoError(t, err)

	err = handler.HandleMessage(context.Background(), kafka.Message{Value: body})
	require.ErrorIs(t, err, pnlconsumer.ErrSkip)
	require.Zero(t, creator.calls)
}
