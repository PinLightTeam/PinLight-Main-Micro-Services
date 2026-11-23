package mark

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKindValid(t *testing.T) {
	for _, kind := range []Kind{KindPlace, KindParticipation} {
		assert.True(t, kind.Valid(), "%q", kind)
	}
	for _, kind := range []Kind{"", Kind(MarkTypeTemporary), Kind(MarkTypeUser), "invalid"} {
		assert.False(t, kind.Valid(), "%q", kind)
	}
}
