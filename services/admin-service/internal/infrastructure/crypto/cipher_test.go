package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newKey(t *testing.T) string {
	key := make([]byte, KeySize)
	_, err := rand.Read(key)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(key)
}

func TestCipher(t *testing.T) {
	c, err := New(newKey(t))
	require.NoError(t, err)

	enc, err := c.Encrypt("123456:secret", "telegram.token")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(enc, prefix))
	assert.NotContains(t, enc, "secret")

	plain, err := c.Decrypt(enc, "telegram.token")
	require.NoError(t, err)
	assert.Equal(t, "123456:secret", plain)

	again, _ := c.Encrypt("123456:secret", "telegram.token")
	assert.NotEqual(t, enc, again, "одинаковые значения не должны давать одинаковый шифротекст")

	_, err = c.Decrypt(enc, "telegram.channel")
	assert.ErrorIs(t, err, ErrCorrupted, "шифротекст другой колонки")

	other, _ := New(newKey(t))
	_, err = other.Decrypt(enc, "telegram.token")
	assert.ErrorIs(t, err, ErrCorrupted, "чужой ключ")

	_, err = c.Decrypt("plain", "telegram.token")
	assert.ErrorIs(t, err, ErrBadVersion)
}

func TestNewRejectsBadKey(t *testing.T) {
	_, err := New("")
	assert.ErrorIs(t, err, ErrNoKey)
	_, err = New(base64.StdEncoding.EncodeToString([]byte("short")))
	assert.ErrorIs(t, err, ErrBadKey)
	_, err = New("not base64!")
	assert.ErrorIs(t, err, ErrBadKey)
}
