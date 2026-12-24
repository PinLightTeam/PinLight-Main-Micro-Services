package postgres

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pnldbtest "github.com/PinLightTeam/pnl-pkg/infrastructure/database"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/integration"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/infrastructure/crypto"
)

// В базе — только шифротекст. Тест работает в откатываемой транзакции
// и не трогает настройки, сохранённые из панели.
func TestIntegrationTelegramIsEncrypted(t *testing.T) {
	db := pnldbtest.Open(t, "rtm_admin")
	require.NoError(t, Migrate(db))

	key := make([]byte, crypto.KeySize)
	_, _ = rand.Read(key)
	secrets, err := crypto.New(base64.StdEncoding.EncodeToString(key))
	require.NoError(t, err)

	tx := db.Begin()
	defer tx.Rollback()
	repo := NewIntegrations(tx, secrets)
	ctx := context.Background()

	saved := &integration.Telegram{
		Token: "123456789:AAH-abcdefghijklmnopqrstuvwxyz_12345", ChannelID: "@rtm_news",
		Version: 1, UpdatedAt: time.Now().UTC(), UpdatedBy: integration.Actor{ID: 1, Name: "admin"},
	}
	require.NoError(t, repo.SaveTelegram(ctx, saved))

	var raw integrationRecord
	require.NoError(t, tx.First(&raw, "kind = ?", integration.KindTelegram).Error)
	assert.NotContains(t, raw.Token, "AAH")
	assert.NotContains(t, raw.ChannelID, "rtm_news")

	got, err := repo.GetTelegram(ctx)
	require.NoError(t, err)
	assert.Equal(t, saved.Token, got.Token)
	assert.Equal(t, saved.ChannelID, got.ChannelID)
}
