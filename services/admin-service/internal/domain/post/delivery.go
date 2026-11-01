package post

import (
	"strings"
	"time"
	"unicode/utf8"
)

// DeliveryStatus — дошёл ли пост до канала. Статус поста говорит только,
// что он отдан боту; что вышло на самом деле, сообщает бот.
type DeliveryStatus string

const (
	// DeliveryPending — бот ещё не ответил.
	DeliveryPending DeliveryStatus = "pending"
	// DeliveryDelivered — пост в канале в версии Delivery.Version.
	DeliveryDelivered DeliveryStatus = "delivered"
	// DeliveryFailed — Telegram отверг пост или правку, причина в Error.
	DeliveryFailed DeliveryStatus = "failed"
)

// MaxDeliveryErrorLength — больше панели показывать незачем.
const MaxDeliveryErrorLength = 1000

// Delivery — последний известный результат. Пустой Status — данных нет:
// пост не публиковался или опубликован до появления отчётов.
type Delivery struct {
	Status  DeliveryStatus
	Version uint
	Error   string
	At      *time.Time
}

// DeliveryReport — отчёт бота о версии поста.
type DeliveryReport struct {
	PostID    uint
	Version   uint
	Delivered bool
	Error     string
}

// AwaitDelivery отмечает, что текущая версия ушла боту.
func (p *Post) AwaitDelivery() {
	p.Delivery = Delivery{Status: DeliveryPending, Version: p.Version}
}

// RetryDelivery отдаёт ту же версию боту ещё раз: Telegram отверг её, а
// причина могла быть вне поста. Только после отказа: пока бот не ответил,
// повтор ничего не даст.
func (p *Post) RetryDelivery() error {
	if p.Status != StatusPublished || p.Delivery.Status != DeliveryFailed {
		return ErrDeliveryNotFailed(p.ID)
	}
	p.AwaitDelivery()
	return nil
}

// ApplyDelivery применяет отчёт. false — отчёт устарел: версия уже новее
// или пост не опубликован. Version поста не растёт: отчёт не правка,
// иначе открытый редактор получал бы 409 от каждого ответа бота.
func (p *Post) ApplyDelivery(r DeliveryReport, at time.Time) bool {
	if p.Status != StatusPublished || r.Version < p.Delivery.Version {
		return false
	}
	d := Delivery{Status: DeliveryDelivered, Version: r.Version, At: &at}
	if !r.Delivered {
		d.Status = DeliveryFailed
		d.Error = cleanDeliveryError(r.Error)
	}
	p.Delivery = d
	return true
}

func cleanDeliveryError(s string) string {
	s = strings.TrimSpace(strings.ToValidUTF8(s, ""))
	if utf8.RuneCountInString(s) > MaxDeliveryErrorLength {
		s = string([]rune(s)[:MaxDeliveryErrorLength])
	}
	return s
}
