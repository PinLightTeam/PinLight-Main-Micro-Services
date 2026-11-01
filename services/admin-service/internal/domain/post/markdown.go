package post

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Markdown поста — синтаксис Telegram-клиентов плюс привычный Markdown:
//
//	**жирный**  *курсив* _курсив_  __подчёркнутый__  ~~зачёркнутый~~
//	||спойлер||  `код`  [текст](https://…)  \* — экранирование
//	```          — блок кода до закрывающих ```
//	> цитата     — подряд идущие строки складываются в одну цитату
//	# Заголовок  — жирная строка: заголовков в Telegram нет
//	- пункт      — «• пункт»: списков в Telegram тоже нет
//
// Результат — Telegram-HTML для parse_mode=HTML. Тот же разбор повторяет
// панель (rtm-admin-ui, model/markdown.ts) для предпросмотра.

var (
	headingLine = regexp.MustCompile(`^#{1,6}\s+(.*)$`)
	bulletLine  = regexp.MustCompile(`^(\s*)[-*+]\s+(.*)$`)
)

// RenderMarkdown переводит Markdown в Telegram-HTML.
func RenderMarkdown(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(trimmed, "```"):
			var code []string
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) != "```" {
				code = append(code, lines[j])
				j++
			}
			if j == len(lines) {
				// Незакрытый блок — обычный текст, а не код до конца поста.
				out = append(out, renderInline(line))
				continue
			}
			out = append(out, "<pre>"+html.EscapeString(strings.Join(code, "\n"))+"</pre>")
			i = j

		case strings.HasPrefix(trimmed, ">"):
			var quote []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">") {
				q := strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")
				quote = append(quote, renderInline(strings.TrimPrefix(q, " ")))
				i++
			}
			i--
			out = append(out, "<blockquote>"+strings.Join(quote, "\n")+"</blockquote>")

		case headingLine.MatchString(line):
			out = append(out, "<b>"+renderInline(headingLine.FindStringSubmatch(line)[1])+"</b>")

		case bulletLine.MatchString(line):
			m := bulletLine.FindStringSubmatch(line)
			out = append(out, m[1]+"• "+renderInline(m[2]))

		default:
			out = append(out, renderInline(line))
		}
	}
	return strings.Join(out, "\n")
}

// Парные разметки. Порядок важен: ** раньше *, __ раньше _.
var inlineMarks = []struct {
	mark, tag string
}{
	{"**", "b"},
	{"__", "u"},
	{"~~", "s"},
	{"||", "tg-spoiler"},
	{"*", "i"},
	{"_", "i"},
}

func renderInline(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		rest := s[i:]

		if rest[0] == '\\' && len(rest) > 1 && strings.ContainsRune(escapable, rune(rest[1])) {
			b.WriteString(html.EscapeString(rest[1:2]))
			i += 2
			continue
		}
		if rest[0] == '`' {
			if end := strings.IndexByte(rest[1:], '`'); end > 0 {
				b.WriteString("<code>" + html.EscapeString(rest[1:end+1]) + "</code>")
				i += end + 2
				continue
			}
		}
		if rest[0] == '[' {
			if text, href, n, ok := parseLink(rest); ok {
				b.WriteString(`<a href="` + html.EscapeString(href) + `">` + renderInline(text) + "</a>")
				i += n
				continue
			}
		}
		if inner, tag, n, ok := parseMark(s, i); ok {
			b.WriteString("<" + tag + ">" + renderInline(inner) + "</" + tag + ">")
			i += n
			continue
		}

		r, size := utf8.DecodeRuneInString(rest)
		b.WriteString(html.EscapeString(string(r)))
		i += size
	}
	return b.String()
}

const escapable = "\\`*_~|[]()>#-+."

// parseMark ищет парную разметку с позиции i. Внутри не должно быть
// пробелов по краям, а «_» не срабатывает внутри слова (snake_case).
func parseMark(s string, i int) (inner, tag string, n int, ok bool) {
	rest := s[i:]
	for _, m := range inlineMarks {
		if !strings.HasPrefix(rest, m.mark) {
			continue
		}
		if m.mark == "_" && i > 0 && isWordRune(lastRune(s[:i])) {
			return "", "", 0, false
		}
		body := rest[len(m.mark):]
		end := findClosing(body, m.mark)
		if end <= 0 {
			continue
		}
		inner = body[:end]
		if strings.TrimSpace(inner) != inner {
			continue
		}
		after := body[end+len(m.mark):]
		if m.mark == "_" && after != "" && isWordRune(firstRune(after)) {
			continue
		}
		return inner, m.tag, len(m.mark) + end + len(m.mark), true
	}
	return "", "", 0, false
}

// findClosing ищет закрывающую разметку, пропуская экранированные символы
// и код в обратных кавычках. Одиночная «*» не закрывается половиной «**».
func findClosing(body, mark string) int {
	for j := 0; j < len(body); j++ {
		switch body[j] {
		case '\\':
			j++
			continue
		case '`':
			if end := strings.IndexByte(body[j+1:], '`'); end >= 0 {
				j += end + 1
				continue
			}
		}
		if !strings.HasPrefix(body[j:], mark) {
			continue
		}
		if len(mark) == 1 && strings.HasPrefix(body[j:], mark+mark) {
			j++
			continue
		}
		// «***» в конце «**a *b***»: двойная закрывается последней парой.
		for j+len(mark) < len(body) && body[j+len(mark)] == mark[0] {
			j++
		}
		return j
	}
	return -1
}

// parseLink разбирает [текст](адрес). Адрес — только http(s) и tg://:
// другие схемы Telegram не откроет.
func parseLink(s string) (text, href string, n int, ok bool) {
	closeText := strings.Index(s, "](")
	if closeText < 1 {
		return "", "", 0, false
	}
	closeURL := strings.IndexByte(s[closeText+2:], ')')
	if closeURL < 1 {
		return "", "", 0, false
	}
	href = strings.TrimSpace(s[closeText+2 : closeText+2+closeURL])
	if !IsLinkURL(href) || strings.ContainsAny(href, " \n") {
		return "", "", 0, false
	}
	return s[1:closeText], href, closeText + 2 + closeURL + 1, true
}

// IsLinkURL — адрес, который Telegram откроет из ссылки или кнопки.
// http(s) — только публичный домен: localhost, IP и имена без зоны
// Telegram отвергает («Wrong HTTP URL») вместе со всем сообщением.
func IsLinkURL(v string) bool {
	lower := strings.ToLower(v)
	if strings.HasPrefix(lower, "tg://") {
		return len(v) > len("tg://")
	}
	if !strings.HasPrefix(lower, "https://") && !strings.HasPrefix(lower, "http://") {
		return false
	}
	u, err := url.Parse(v)
	if err != nil {
		return false
	}
	return isPublicHost(u.Hostname())
}

// isPublicHost: есть зона из букв (example.com, сайт.рф), не localhost.
func isPublicHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	dot := strings.LastIndexByte(host, '.')
	if dot <= 0 || strings.HasSuffix(host, ".localhost") {
		return false
	}
	zone := host[dot+1:]
	if utf8.RuneCountInString(zone) < 2 {
		return false
	}
	for _, r := range zone {
		if !unicode.IsLetter(r) && !strings.HasPrefix(zone, "xn--") {
			return false
		}
	}
	return true
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func lastRune(s string) rune {
	r, _ := utf8.DecodeLastRuneInString(s)
	return r
}

func firstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}
