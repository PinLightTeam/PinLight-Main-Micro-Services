// Package crypto шифрует секреты интеграций перед записью в базу.
//
// Хэш здесь не подходит: боту нужен сам токен, а из хэша его не
// восстановить. Поэтому AES-256-GCM: без ключа из конфига дамп базы
// бесполезен, а подмену шифротекста GCM ловит при расшифровке.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// KeySize — длина ключа AES-256.
const KeySize = 32

// prefix — версия формата: смена алгоритма или ключа не сломает
// чтение старых записей.
const prefix = "v1:"

var (
	ErrNoKey      = errors.New("integration secret key is not set")
	ErrBadKey     = fmt.Errorf("integration secret key must be %d bytes in base64", KeySize)
	ErrCorrupted  = errors.New("encrypted value is corrupted or encrypted with another key")
	ErrBadVersion = errors.New("unknown encrypted value format")
)

type Cipher struct {
	aead cipher.AEAD
}

// New принимает ключ в base64 (openssl rand -base64 32).
func New(keyBase64 string) (*Cipher, error) {
	if strings.TrimSpace(keyBase64) == "" {
		return nil, ErrNoKey
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(keyBase64))
	if err != nil || len(key) != KeySize {
		return nil, ErrBadKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Cipher{aead: aead}, nil
}

// Encrypt шифрует value. context привязывает шифротекст к месту хранения
// (например "telegram.token"): значение из одной колонки не расшифруется
// в другой.
func (c *Cipher) Encrypt(value, context string) (string, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := c.aead.Seal(nonce, nonce, []byte(value), []byte(context))
	return prefix + base64.StdEncoding.EncodeToString(sealed), nil
}

func (c *Cipher) Decrypt(encoded, context string) (string, error) {
	raw, ok := strings.CutPrefix(encoded, prefix)
	if !ok {
		return "", ErrBadVersion
	}
	sealed, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(sealed) < c.aead.NonceSize() {
		return "", ErrCorrupted
	}
	nonce, body := sealed[:c.aead.NonceSize()], sealed[c.aead.NonceSize():]
	plain, err := c.aead.Open(nil, nonce, body, []byte(context))
	if err != nil {
		return "", ErrCorrupted
	}
	return string(plain), nil
}
