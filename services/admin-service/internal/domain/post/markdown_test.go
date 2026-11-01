package post

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRendered(t *testing.T) {
	assert.Equal(t, "<b>A &amp; B</b>\n\n<b>x</b>",
		(&Post{Title: " A & B ", Text: "**x**", Format: FormatMarkdown}).Rendered())
	assert.Equal(t, "<b>Только заголовок</b>", (&Post{Title: "Только заголовок"}).Rendered())
	assert.Equal(t, "**как есть**", (&Post{Text: "**как есть**"}).Rendered(), "HTML не переводится")

	assert.NoError(t, (&Post{Title: "заголовок"}).readyToSend(), "пост из одного заголовка")

	long := strings.Repeat("я", MaxTextLength-2)
	assert.Error(t, (&Post{Title: "ab", Text: long}).Validate(), "заголовок входит в лимит")
}

func TestButtons(t *testing.T) {
	ok := [][]Button{{{Text: "Сайт", URL: "https://example.com"}, {Text: "Канал", URL: "tg://resolve?domain=x"}}}
	assert.NoError(t, (&Post{Buttons: ok}).Validate())
	for _, u := range []string{"https://сайт.рф", "https://xn--80aswg.xn--p1ai/a?b=1", "https://t.me/x", "http://a.b.example.com:8080/"} {
		assert.True(t, IsLinkURL(u), u)
	}
	assert.NoError(t, (&Post{Buttons: ok, Attachments: make([]Attachment, 1)}).Validate())
	assert.NoError(t, (&Post{Buttons: ok, Attachments: make([]Attachment, 2), Layout: LayoutSlider}).Validate())
	assert.Error(t, (&Post{Buttons: ok, Attachments: make([]Attachment, 2)}).Validate(), "альбом без кнопок")

	for name, rows := range map[string][][]Button{
		"пустой ряд":     {{}},
		"пустая подпись": {{{Text: " ", URL: "https://a.b"}}},
		"javascript":     {{{Text: "x", URL: "javascript:alert(1)"}}},
		"без адреса":     {{{Text: "x", URL: "https://"}}},
		"localhost":      {{{Text: "x", URL: "http://localhost:5173/posts/new"}}},
		"IP":             {{{Text: "x", URL: "http://127.0.0.1/x"}}},
		"без зоны":       {{{Text: "x", URL: "https://intranet/x"}}},
		"длинная":        {{{Text: strings.Repeat("a", MaxButtonTextLength+1), URL: "https://a.b"}}},
		"много в ряду":   {make([]Button, MaxButtonsPerRow+1)},
		"много рядов":    make([][]Button, MaxButtonRows+1),
	} {
		assert.Error(t, (&Post{Buttons: rows}).Validate(), name)
	}
}

func TestRenderMarkdown(t *testing.T) {
	cases := map[string]string{
		"**жирный** и *курсив*":                      "<b>жирный</b> и <i>курсив</i>",
		"__под__ ~~зач~~ ||спойлер||":                "<u>под</u> <s>зач</s> <tg-spoiler>спойлер</tg-spoiler>",
		"_курсив_ snake_case_name":                   "<i>курсив</i> snake_case_name",
		"**жирный *и курсив***":                      "<b>жирный <i>и курсив</i></b>",
		"[сайт](https://ex.com/?a=1&b=2)":            `<a href="https://ex.com/?a=1&amp;b=2">сайт</a>`,
		"[**жирная** ссылка](tg://resolve?domain=x)": `<a href="tg://resolve?domain=x"><b>жирная</b> ссылка</a>`,
		"[плохая](javascript:alert(1))":              "[плохая](javascript:alert(1))",
		"`a < b` и a < b":                            "<code>a &lt; b</code> и a &lt; b",
		"`**не жирный**`":                            "<code>**не жирный**</code>",
		`\*звёздочки\*`:                              "*звёздочки*",
		"2 * 3 * 4":                                  "2 * 3 * 4",
		"** не жирный**":                             "** не жирный**",
		"# Заголовок":                                "<b>Заголовок</b>",
		"- раз\n- два":                               "• раз\n• два",
		"> цитата\n> вторая\nпосле":                  "<blockquote>цитата\nвторая</blockquote>\nпосле",
		"```\nfunc() <x>\n**y**\n```":                "<pre>func() &lt;x&gt;\n**y**</pre>",
		"```\nне закрыт":                             "```\nне закрыт",
		"строка\n\nабзац":                            "строка\n\nабзац",
	}
	for in, want := range cases {
		got := RenderMarkdown(in)
		assert.Equal(t, want, got, in)
		_, err := VisibleLength(got)
		assert.NoError(t, err, "Telegram-HTML должен проходить проверку: %s", in)
	}
}
