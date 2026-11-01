package post

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

func draftWith(ids ...uint) *post.Post {
	p := &post.Post{ID: 1, Version: 2, Status: post.StatusDraft, Title: "old title", Text: "old"}
	for i, id := range ids {
		p.Attachments = append(p.Attachments, post.Attachment{ID: id, Position: uint(i)})
	}
	return p
}

func ptr(s string) *string { return &s }

func existing(id uint) post.Slot { return post.Slot{Kind: post.SlotExisting, ID: id} }
func file(i int) post.Slot       { return post.Slot{Kind: post.SlotFile, Index: i} }
func link(i int) post.Slot       { return post.Slot{Kind: post.SlotURL, Index: i} }

var newFile = []post.Attachment{{URL: "new"}}

func TestApplyUpdate(t *testing.T) {
	t.Run("interleaves kept, files and links by order", func(t *testing.T) {
		p := draftWith(10, 11, 12)
		links := []post.Attachment{{URL: "https://example.com/a.jpg", Source: post.SourceURL}}
		c, err := applyUpdate(p, post.UpdateParams{
			ReplaceAttachments: true,
			Order:              []post.Slot{file(0), existing(12), link(0), existing(10)},
		}, newFile, links)
		require.NoError(t, err)
		assert.True(t, c.attachments)

		require.Len(t, p.Attachments, 4)
		assert.Equal(t, "new", p.Attachments[0].URL)
		assert.Equal(t, uint(12), p.Attachments[1].ID)
		assert.Equal(t, post.SourceURL, p.Attachments[2].Source)
		assert.Equal(t, uint(10), p.Attachments[3].ID)
		for i, a := range p.Attachments {
			assert.Equal(t, uint(i), a.Position)
		}
	})

	t.Run("empty order keeps files then links", func(t *testing.T) {
		p := draftWith(10)
		_, err := applyUpdate(p, post.UpdateParams{ReplaceAttachments: true},
			[]post.Attachment{{URL: "a"}}, []post.Attachment{{URL: "b"}})
		require.NoError(t, err)
		require.Len(t, p.Attachments, 2)
		assert.Equal(t, "b", p.Attachments[1].URL)
	})

	invalid := map[string][]post.Slot{
		"unknown attachment": {existing(99), file(0)},
		"duplicate id":       {existing(10), existing(10), file(0)},
		"file out of range":  {file(1)},
		"file twice":         {file(0), file(0)},
		"file missing":       {existing(10)},
		"link not sent":      {file(0), link(0)},
	}
	for name, order := range invalid {
		t.Run("rejects "+name, func(t *testing.T) {
			_, err := applyUpdate(draftWith(10), post.UpdateParams{ReplaceAttachments: true, Order: order},
				newFile, nil)
			assert.Error(t, err)
		})
	}

	t.Run("stale version rejected", func(t *testing.T) {
		_, err := applyUpdate(draftWith(), post.UpdateParams{Version: 1, Text: ptr("new")}, nil, nil)
		assert.Error(t, err)
	})

	t.Run("same text is not a change", func(t *testing.T) {
		c, err := applyUpdate(draftWith(), post.UpdateParams{Text: ptr("old"), Title: ptr("old title")}, nil, nil)
		require.NoError(t, err)
		assert.False(t, c.any())
	})

	t.Run("title alone is a change", func(t *testing.T) {
		c, err := applyUpdate(draftWith(), post.UpdateParams{Title: ptr("new title")}, nil, nil)
		require.NoError(t, err)
		assert.True(t, c.content)
	})

	t.Run("invalid markup rejected", func(t *testing.T) {
		_, err := applyUpdate(draftWith(), post.UpdateParams{Text: ptr("<div>x</div>")}, nil, nil)
		assert.Error(t, err)
	})

	t.Run("published post edits text", func(t *testing.T) {
		p := draftWith(10)
		p.Status = post.StatusPublished
		c, err := applyUpdate(p, post.UpdateParams{
			Text:               ptr("fixed typo"),
			ReplaceAttachments: true,
			Order:              []post.Slot{existing(10)},
		}, nil, nil)
		require.NoError(t, err)
		assert.True(t, c.content)
		assert.False(t, c.attachments)
	})

	t.Run("published post keeps album", func(t *testing.T) {
		p := draftWith(10, 11)
		p.Status = post.StatusPublished
		_, err := applyUpdate(p, post.UpdateParams{
			ReplaceAttachments: true,
			Order:              []post.Slot{existing(10)},
		}, nil, nil)
		assert.Error(t, err)
	})

	t.Run("scheduled post can change album", func(t *testing.T) {
		p := draftWith(10, 11)
		p.Status = post.StatusScheduled
		c, err := applyUpdate(p, post.UpdateParams{
			ReplaceAttachments: true,
			Order:              []post.Slot{existing(11)},
		}, nil, nil)
		require.NoError(t, err)
		assert.True(t, c.attachments)
	})

	t.Run("caption limit checked with attachments", func(t *testing.T) {
		long := strings.Repeat("a", post.MaxCaptionLength+1)
		_, err := applyUpdate(draftWith(10), post.UpdateParams{Text: &long}, nil, nil)
		assert.Error(t, err)
	})
}

func TestLinkAttachments(t *testing.T) {
	got, err := linkAttachments([]string{"https://example.com/a.jpg"})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, post.KindPhoto, got[0].Kind)
	assert.Equal(t, post.SourceURL, got[0].Source)

	for _, bad := range []string{"ftp://example.com/a.jpg", "javascript:alert(1)", "example.com/a.jpg", "https://"} {
		_, err := linkAttachments([]string{bad})
		assert.Error(t, err, bad)
	}
}

func TestApplyUpdateLayout(t *testing.T) {
	slider := post.LayoutSlider

	t.Run("draft switches to slider", func(t *testing.T) {
		p := draftWith(10, 11, 12)
		c, err := applyUpdate(p, post.UpdateParams{Layout: &slider}, nil, nil)
		require.NoError(t, err)
		assert.True(t, c.content)
		assert.Equal(t, post.LayoutSlider, p.Layout)
	})

	t.Run("published keeps layout", func(t *testing.T) {
		p := draftWith(10, 11, 12)
		p.Status = post.StatusPublished
		_, err := applyUpdate(p, post.UpdateParams{Layout: &slider}, nil, nil)
		assert.Error(t, err)
	})

	t.Run("slider cannot shrink below two", func(t *testing.T) {
		p := draftWith(10, 11, 12)
		p.Layout = post.LayoutSlider
		_, err := applyUpdate(p, post.UpdateParams{
			ReplaceAttachments: true,
			Order:              []post.Slot{existing(10)},
		}, nil, nil)
		assert.Error(t, err)
	})
}

func TestApplyUpdateButtons(t *testing.T) {
	rows := [][]post.Button{{{Text: "Сайт", URL: "https://example.com"}}}

	t.Run("published post gets buttons", func(t *testing.T) {
		p := draftWith(10)
		p.Status = post.StatusPublished
		c, err := applyUpdate(p, post.UpdateParams{Buttons: &rows}, nil, nil)
		require.NoError(t, err)
		assert.True(t, c.content)

		c, err = applyUpdate(p, post.UpdateParams{Buttons: &[][]post.Button{{{Text: "Сайт", URL: "https://example.com"}}}}, nil, nil)
		require.NoError(t, err)
		assert.False(t, c.any(), "те же кнопки — не правка")
	})

	t.Run("album rejects buttons", func(t *testing.T) {
		_, err := applyUpdate(draftWith(10, 11), post.UpdateParams{Buttons: &rows}, nil, nil)
		assert.Error(t, err)
	})
}
