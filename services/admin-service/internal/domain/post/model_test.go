package post

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var editor = Actor{ID: 7, Name: "admin1"}

func TestValidateTextLimits(t *testing.T) {
	cases := []struct {
		name        string
		text        string
		attachments int
		wantErr     bool
	}{
		{"text only at limit", strings.Repeat("я", MaxTextLength), 0, false},
		{"text only over limit", strings.Repeat("я", MaxTextLength+1), 0, true},
		{"caption at limit", strings.Repeat("я", MaxCaptionLength), 1, false},
		{"caption over limit", strings.Repeat("я", MaxCaptionLength+1), 1, true},
		{"markup is not counted", "<b>" + strings.Repeat("я", MaxCaptionLength) + "</b>", 1, false},
		{"too many attachments", "", MaxAttachments + 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := Post{Text: tc.text, Attachments: make([]Attachment, tc.attachments)}
			err := p.Validate()
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateRejectsBrokenEncoding(t *testing.T) {
	cp1251 := string([]byte{0xd2, 0xe5}) // «Те» в cp1251
	assert.Error(t, (&Post{Text: cp1251}).Validate())
	assert.Error(t, (&Post{Title: cp1251}).Validate())
}

func TestVisibleLength(t *testing.T) {
	valid := map[string]int{
		"plain": 5,
		"<b>Заголовок</b>\n\nТекст":                16,
		`<a href="https://realtimemap.ru">тут</a>`: 3,
		"a &lt; b &amp; c":                         9,
		"<b><i>x</i></b>":                          1,
		"<span class=\"tg-spoiler\">s</span>":      1,
	}
	for text, want := range valid {
		got, err := VisibleLength(text)
		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
	}

	invalid := []string{
		"<div>x</div>",
		"<b>x",
		"<b>x</i>",
		"x </b>",
		"a < b",
		"<a>no href</a>",
	}
	for _, text := range invalid {
		_, err := VisibleLength(text)
		assert.Error(t, err, text)
	}
}

func TestPublish(t *testing.T) {
	now := time.Now()

	t.Run("draft becomes published", func(t *testing.T) {
		p := Post{ID: 1, Version: 3, Status: StatusDraft, Text: "hello"}
		require.NoError(t, p.Publish(editor, now))
		assert.Equal(t, StatusPublished, p.Status)
		assert.Equal(t, uint(4), p.Version)
		assert.Equal(t, editor, *p.PublishedBy)
	})

	t.Run("scheduled publishes and clears schedule", func(t *testing.T) {
		at := now.Add(time.Hour)
		p := Post{Status: StatusScheduled, Text: "hello", ScheduledAt: &at, ScheduledBy: &editor}
		require.NoError(t, p.Publish(editor, now))
		assert.Nil(t, p.ScheduledAt)
		assert.Nil(t, p.ScheduledBy)
	})

	t.Run("empty post rejected", func(t *testing.T) {
		p := Post{Status: StatusDraft, Text: "   "}
		assert.Error(t, p.Publish(editor, now))
	})

	t.Run("attachments without text allowed", func(t *testing.T) {
		p := Post{Status: StatusDraft, Attachments: []Attachment{{ID: 1}}}
		assert.NoError(t, p.Publish(editor, now))
	})

	t.Run("second publish rejected", func(t *testing.T) {
		p := Post{Status: StatusPublished, Text: "hello"}
		assert.Error(t, p.Publish(editor, now))
	})
}

func TestSchedule(t *testing.T) {
	now := time.Now()

	t.Run("future time schedules", func(t *testing.T) {
		p := Post{Status: StatusDraft, Text: "hello", Version: 1}
		at := now.Add(time.Hour)
		require.NoError(t, p.Schedule(editor, at, now))
		assert.Equal(t, StatusScheduled, p.Status)
		assert.Equal(t, at, *p.ScheduledAt)
		assert.Equal(t, uint(2), p.Version)
	})

	t.Run("reschedule moves time", func(t *testing.T) {
		first := now.Add(time.Hour)
		p := Post{Status: StatusScheduled, Text: "hello", ScheduledAt: &first}
		second := now.Add(2 * time.Hour)
		require.NoError(t, p.Schedule(editor, second, now))
		assert.Equal(t, second, *p.ScheduledAt)
	})

	t.Run("past and far future rejected", func(t *testing.T) {
		p := Post{Status: StatusDraft, Text: "hello"}
		assert.Error(t, p.Schedule(editor, now.Add(-time.Minute), now))
		assert.Error(t, p.Schedule(editor, now.Add(MaxScheduleAhead+time.Hour), now))
	})

	t.Run("published cannot be scheduled", func(t *testing.T) {
		p := Post{Status: StatusPublished, Text: "hello"}
		assert.Error(t, p.Schedule(editor, now.Add(time.Hour), now))
	})

	t.Run("unschedule returns to drafts", func(t *testing.T) {
		at := now.Add(time.Hour)
		p := Post{Status: StatusScheduled, ScheduledAt: &at, ScheduledBy: &editor}
		require.NoError(t, p.Unschedule())
		assert.Equal(t, StatusDraft, p.Status)
		assert.Nil(t, p.ScheduledAt)

		assert.Error(t, p.Unschedule(), "черновик снимать с расписания нечего")
	})
}

func TestCanDelete(t *testing.T) {
	assert.NoError(t, (&Post{Status: StatusDraft}).CanDelete())
	assert.NoError(t, (&Post{Status: StatusScheduled}).CanDelete())
	assert.Error(t, (&Post{Status: StatusPublished}).CanDelete())
}

func TestLayout(t *testing.T) {
	two := make([]Attachment, 2)
	one := make([]Attachment, 1)

	assert.NoError(t, (&Post{Layout: LayoutSlider, Attachments: two}).Validate())
	assert.Error(t, (&Post{Layout: LayoutSlider, Attachments: one}).Validate(), "слайдшоу из одного кадра")
	assert.NoError(t, (&Post{Layout: LayoutGroup, Attachments: two}).Validate())
	assert.NoError(t, (&Post{Attachments: two}).Validate(), "пустой режим — группа")
	assert.Error(t, (&Post{Layout: "carousel"}).Validate())
	assert.Equal(t, LayoutGroup, Layout("").OrGroup())
}
