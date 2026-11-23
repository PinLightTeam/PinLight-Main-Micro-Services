package participation

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/schema"

	"github.com/RealTimeMap/RealTimeMap-backend/services/mark-service/internal/domain/mark"
)

func TestStatusValid(t *testing.T) {
	for _, status := range []Status{StatusOpen, StatusClosed} {
		assert.True(t, status.Valid(), "%q", status)
	}
	for _, status := range []Status{"", "full", "invalid"} {
		assert.False(t, status.Valid(), "%q", status)
	}
}

func TestParticipantStatusValid(t *testing.T) {
	for _, status := range []ParticipantStatus{ParticipantPending, ParticipantConfirmed, ParticipantRejected, ParticipantCancelled} {
		assert.True(t, status.Valid(), "%q", status)
	}
	for _, status := range []ParticipantStatus{"", "open", "invalid"} {
		assert.False(t, status.Valid(), "%q", status)
	}
}

func TestSchema(t *testing.T) {
	cache := &sync.Map{}
	naming := schema.NamingStrategy{}
	participation, err := schema.Parse(&Participation{}, cache, naming)
	require.NoError(t, err)
	assert.Equal(t, "mark_participations", participation.Table)
	require.Len(t, participation.PrimaryFields, 1)
	assert.Equal(t, "mark_id", participation.PrimaryFields[0].DBName)
	assert.False(t, participation.PrimaryFields[0].AutoIncrement)
	assert.Equal(t, "open", participation.LookUpField("Status").DefaultValue)
	assert.Nil(t, participation.LookUpField("DeletedAt"))

	// Проверяем именно направление FK: MarkID есть и у владельца связи,
	// и у участника, поэтому неверный тег может развернуть связь GORM.
	markRelation := participation.Relationships.Relations["Mark"]
	require.NotNil(t, markRelation)
	assert.Equal(t, schema.BelongsTo, markRelation.Type)
	markConstraint := markRelation.ParseConstraint()
	require.NotNil(t, markConstraint)
	assert.Equal(t, "mark_participations", markConstraint.Schema.Table)
	assert.Equal(t, "marks", markConstraint.ReferenceSchema.Table)
	assert.Equal(t, "mark_id", markConstraint.ForeignKeys[0].DBName)
	assert.Equal(t, "id", markConstraint.References[0].DBName)
	assert.Equal(t, "CASCADE", markConstraint.OnDelete)

	participantsRelation := participation.Relationships.Relations["Participants"]
	require.NotNil(t, participantsRelation)
	assert.Equal(t, schema.HasMany, participantsRelation.Type)
	participantConstraint := participantsRelation.ParseConstraint()
	require.NotNil(t, participantConstraint)
	assert.Equal(t, "mark_participants", participantConstraint.Schema.Table)
	assert.Equal(t, "mark_participations", participantConstraint.ReferenceSchema.Table)
	assert.Equal(t, "mark_id", participantConstraint.ForeignKeys[0].DBName)
	assert.Equal(t, "mark_id", participantConstraint.References[0].DBName)
	assert.Equal(t, "CASCADE", participantConstraint.OnDelete)

	participant := participantsRelation.FieldSchema
	require.Len(t, participant.PrimaryFields, 2)
	assert.Equal(t, "mark_id", participant.PrimaryFields[0].DBName)
	assert.Equal(t, "user_id", participant.PrimaryFields[1].DBName)
	for _, field := range participant.PrimaryFields {
		assert.False(t, field.AutoIncrement)
	}
	assert.False(t, participant.LookUpField("Status").HasDefaultValue)
	assert.Nil(t, participant.LookUpField("DeletedAt"))

	markSchema, err := schema.Parse(&mark.Mark{}, cache, naming)
	require.NoError(t, err)
	assert.Equal(t, "place", markSchema.LookUpField("Kind").DefaultValue)
	assert.True(t, markSchema.LookUpField("Kind").NotNull)
}
