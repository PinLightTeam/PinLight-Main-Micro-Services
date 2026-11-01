package post

import (
	"errors"
	"fmt"
	"html"
	"strings"
	"unicode/utf8"
)

// Теги, которые Telegram понимает в parse_mode=HTML. Остальные он
// отвергает целиком вместе с сообщением — ловим это при сохранении,
// а не когда бот уже отправляет пост в канал.
var allowedTags = map[string]bool{
	"b": true, "strong": true,
	"i": true, "em": true,
	"u": true, "ins": true,
	"s": true, "strike": true, "del": true,
	"span": true, "tg-spoiler": true,
	"a": true, "code": true, "pre": true,
	"blockquote": true,
}

// VisibleLength проверяет Telegram-HTML и возвращает длину текста без
// разметки: лимиты Telegram считаются по тому, что увидит читатель.
func VisibleLength(text string) (int, error) {
	var (
		visible int
		stack   []string
		rest    = text
	)

	for rest != "" {
		open := strings.IndexByte(rest, '<')
		if open < 0 {
			visible += utf8.RuneCountInString(html.UnescapeString(rest))
			break
		}
		visible += utf8.RuneCountInString(html.UnescapeString(rest[:open]))

		end := strings.IndexByte(rest[open:], '>')
		if end < 0 {
			return 0, errors.New("unclosed '<': escape it as &lt;")
		}
		raw := rest[open+1 : open+end]
		rest = rest[open+end+1:]

		name, closing, attrs := parseTag(raw)
		if !allowedTags[name] {
			return 0, fmt.Errorf("tag <%s> is not supported by Telegram", name)
		}
		if closing {
			if len(stack) == 0 || stack[len(stack)-1] != name {
				return 0, fmt.Errorf("unexpected </%s>", name)
			}
			stack = stack[:len(stack)-1]
			continue
		}
		if name == "a" && !strings.Contains(attrs, "href=") {
			return 0, errors.New("link <a> needs href")
		}
		stack = append(stack, name)
	}

	if len(stack) > 0 {
		return 0, fmt.Errorf("tag <%s> is not closed", stack[len(stack)-1])
	}
	return visible, nil
}

func parseTag(raw string) (name string, closing bool, attrs string) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "/") {
		closing = true
		raw = strings.TrimSpace(raw[1:])
	}
	name, attrs, _ = strings.Cut(raw, " ")
	return strings.ToLower(name), closing, attrs
}
