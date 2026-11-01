package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const token = "123456789:AAH-abcdefghijklmnopqrstuvwxyz_12345"

var admin = Actor{ID: 1, Name: "admin"}

func TestApply(t *testing.T) {
	now := time.Now()

	t.Run("first connect needs token", func(t *testing.T) {
		_, err := Apply(nil, TelegramParams{ChannelID: "-1001234567890"}, admin, now)
		assert.Error(t, err)
	})

	t.Run("first connect", func(t *testing.T) {
		got, err := Apply(nil, TelegramParams{Token: " " + token + " ", ChannelID: "@rtm_news"}, admin, now)
		require.NoError(t, err)
		assert.Equal(t, token, got.Token)
		assert.Equal(t, uint(1), got.Version)
	})

	t.Run("empty token keeps current", func(t *testing.T) {
		current := &Telegram{Token: token, ChannelID: "@rtm_news", Version: 3}
		got, err := Apply(current, TelegramParams{ChannelID: "-1001234567890"}, admin, now)
		require.NoError(t, err)
		assert.Equal(t, token, got.Token)
		assert.Equal(t, "-1001234567890", got.ChannelID)
		assert.Equal(t, uint(4), got.Version)
	})

	for _, bad := range []TelegramParams{
		{Token: "not-a-token", ChannelID: "@rtm_news"},
		{Token: token, ChannelID: "12345"},
		{Token: token, ChannelID: "@ab"},
		{Token: token},
	} {
		_, err := Apply(nil, bad, admin, now)
		assert.Error(t, err, bad.ChannelID)
	}
}

func TestMaskedToken(t *testing.T) {
	tg := Telegram{Token: token}
	assert.Equal(t, "123456789:••••2345", tg.MaskedToken())
	assert.Equal(t, "123456789", tg.BotID())
	assert.NotContains(t, tg.MaskedToken(), "abcdef")
}
