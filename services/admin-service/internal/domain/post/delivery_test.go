package post

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDelivery(t *testing.T) {
	now := time.Now().UTC()

	t.Run("publish waits for bot", func(t *testing.T) {
		p := Post{Status: StatusDraft, Version: 3, Text: "x"}
		require.NoError(t, p.Publish(editor, now))
		assert.Equal(t, Delivery{Status: DeliveryPending, Version: 4}, p.Delivery)
	})

	t.Run("failure keeps reason and version", func(t *testing.T) {
		p := Post{Status: StatusPublished, Version: 4, Delivery: Delivery{Status: DeliveryPending, Version: 4}}
		require.True(t, p.ApplyDelivery(DeliveryReport{Version: 4, Error: " Wrong HTTP URL "}, now))
		assert.Equal(t, DeliveryFailed, p.Delivery.Status)
		assert.Equal(t, "Wrong HTTP URL", p.Delivery.Error)
		assert.Equal(t, uint(4), p.Version, "отчёт не правка")
	})

	t.Run("success after failure clears reason", func(t *testing.T) {
		p := Post{Status: StatusPublished, Version: 4, Delivery: Delivery{Status: DeliveryFailed, Version: 4, Error: "x"}}
		require.True(t, p.ApplyDelivery(DeliveryReport{Version: 4, Delivered: true}, now))
		assert.Equal(t, DeliveryDelivered, p.Delivery.Status)
		assert.Empty(t, p.Delivery.Error)
	})

	t.Run("stale report is ignored", func(t *testing.T) {
		p := Post{Status: StatusPublished, Version: 5, Delivery: Delivery{Status: DeliveryPending, Version: 5}}
		assert.False(t, p.ApplyDelivery(DeliveryReport{Version: 4, Delivered: true}, now))
		assert.Equal(t, DeliveryPending, p.Delivery.Status)
	})

	t.Run("draft ignores report", func(t *testing.T) {
		p := Post{Status: StatusDraft}
		assert.False(t, p.ApplyDelivery(DeliveryReport{Version: 1, Delivered: true}, now))
	})

	t.Run("retry waits for bot again on same version", func(t *testing.T) {
		p := Post{Status: StatusPublished, Version: 4, Delivery: Delivery{Status: DeliveryFailed, Version: 4, Error: "x"}}
		require.NoError(t, p.RetryDelivery())
		assert.Equal(t, Delivery{Status: DeliveryPending, Version: 4}, p.Delivery)
		assert.Equal(t, uint(4), p.Version, "повтор не правка")
		assert.Error(t, p.RetryDelivery(), "второй повтор, пока бот не ответил")
	})

	t.Run("retry needs a failure", func(t *testing.T) {
		delivered := Post{Status: StatusPublished, Delivery: Delivery{Status: DeliveryDelivered}}
		assert.Error(t, delivered.RetryDelivery())
		assert.Error(t, (&Post{Status: StatusPublished}).RetryDelivery(), "нет отчёта")
		assert.Error(t, (&Post{Status: StatusDraft, Delivery: Delivery{Status: DeliveryFailed}}).RetryDelivery())
	})

	t.Run("long reason is cut", func(t *testing.T) {
		p := Post{Status: StatusPublished}
		p.ApplyDelivery(DeliveryReport{Version: 1, Error: strings.Repeat("я", MaxDeliveryErrorLength+5)}, now)
		assert.Len(t, []rune(p.Delivery.Error), MaxDeliveryErrorLength)
	})
}
