// Package integration — подключения к внешним сервисам, которые задаются
// из панели. Пока одно: бот Telegram-канала.
package integration

import (
	"regexp"
	"strings"
	"time"

	pnlapperror "github.com/PinLightTeam/pnl-pkg/errors"
)

// KindTelegram — ключ записи бота в таблице интеграций.
const KindTelegram = "telegram"

var (
	// Токен BotFather: <id бота>:<секрет>.
	tokenPattern = regexp.MustCompile(`^[0-9]{5,20}:[A-Za-z0-9_-]{30,64}$`)
	// Канал — числовой id (-100…) или публичное имя @channel.
	channelIDPattern       = regexp.MustCompile(`^-100[0-9]{5,15}$`)
	channelUsernamePattern = regexp.MustCompile(`^@[A-Za-z][A-Za-z0-9_]{4,31}$`)
)

type Actor struct {
	ID   uint
	Name string
}

// Telegram — бот и канал, куда он публикует посты. Token и ChannelID
// в базе лежат только зашифрованными.
type Telegram struct {
	Token     string
	ChannelID string
	// Version растёт с каждой правкой: по ней бот понимает, что настройки
	// сменились и бота пора пересоздать.
	Version   uint
	UpdatedAt time.Time
	UpdatedBy Actor
}

// TelegramParams — пустой Token при правке оставляет прежний: панель
// не получает токен обратно и не может прислать его повторно.
type TelegramParams struct {
	Token     string
	ChannelID string
}

func (p TelegramParams) Normalize() TelegramParams {
	return TelegramParams{Token: strings.TrimSpace(p.Token), ChannelID: strings.TrimSpace(p.ChannelID)}
}

// Apply переносит параметры в настройки. current — nil, если бот ещё
// не подключён: тогда токен обязателен.
func Apply(current *Telegram, p TelegramParams, by Actor, now time.Time) (*Telegram, error) {
	p = p.Normalize()
	next := &Telegram{Token: p.Token, ChannelID: p.ChannelID, Version: 1}
	if current != nil {
		next.Version = current.Version + 1
		if next.Token == "" {
			next.Token = current.Token
		}
	}

	var errs []pnlapperror.DomainError
	switch {
	case next.Token == "":
		errs = append(errs, pnlapperror.NewRequiredError("token"))
	case !tokenPattern.MatchString(next.Token):
		// Значение в ошибку не попадает: это секрет.
		errs = append(errs, pnlapperror.NewInvalidFormatError("token", "<bot id>:<secret> from @BotFather", nil))
	}
	switch {
	case next.ChannelID == "":
		errs = append(errs, pnlapperror.NewRequiredError("channelId"))
	case !channelIDPattern.MatchString(next.ChannelID) && !channelUsernamePattern.MatchString(next.ChannelID):
		errs = append(errs, pnlapperror.NewInvalidFormatError("channelId", "-100<digits> or @channel", next.ChannelID))
	}
	if len(errs) > 0 {
		return nil, pnlapperror.NewMultipleErrors(errs...)
	}

	next.UpdatedAt = now
	next.UpdatedBy = by
	return next, nil
}

// MaskedToken — токен для панели: id бота открыт (он публичный),
// от секрета остаются последние 4 символа.
func (t Telegram) MaskedToken() string {
	id, secret, ok := strings.Cut(t.Token, ":")
	if !ok || len(secret) < 4 {
		return "••••"
	}
	return id + ":••••" + secret[len(secret)-4:]
}

// BotID — числовая часть токена, она же id бота в Telegram.
func (t Telegram) BotID() string {
	id, _, _ := strings.Cut(t.Token, ":")
	return id
}

var (
	ErrNotConfigured = func() error {
		return pnlapperror.NewNotFoundError("integration", "kind", KindTelegram)
	}
	// ErrEncryptionUnavailable — ключ шифрования не задан: сохранить
	// токен открытым текстом сервис не станет.
	ErrEncryptionUnavailable = func(cause error) error {
		return pnlapperror.NewServiceUnavailableError("integration encryption", cause)
	}
)
