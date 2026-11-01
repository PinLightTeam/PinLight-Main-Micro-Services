package post

import (
	"fmt"
	"net/url"

	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/post"
)

// linkAttachments превращает ссылки во вложения. Ссылка — всегда фото:
// так её подписывает панель, а тип чужого файла не узнать, не скачав его.
func linkAttachments(urls []string) ([]post.Attachment, error) {
	out := make([]post.Attachment, 0, len(urls))
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(raw) > post.MaxURLLength {
			return nil, post.ErrInvalidURL(raw)
		}
		out = append(out, post.Attachment{Kind: post.KindPhoto, Source: post.SourceURL, URL: raw})
	}
	return out, nil
}

// placeholders — заглушки на месте ещё не залитых файлов: по ним
// проверяются лимиты до загрузки.
func placeholders(n int) []post.Attachment {
	return make([]post.Attachment, n)
}

// mergeAttachments собирает итоговый альбом по order. Пустой order —
// новые файлы, затем ссылки.
func mergeAttachments(current []post.Attachment, order []post.Slot, files, links []post.Attachment) ([]post.Attachment, error) {
	if len(order) == 0 {
		next := append(append([]post.Attachment(nil), files...), links...)
		renumber(next)
		return next, nil
	}

	byID := make(map[uint]post.Attachment, len(current))
	for _, a := range current {
		byID[a.ID] = a
	}

	next := make([]post.Attachment, 0, len(order))
	seenIDs := make(map[uint]bool, len(order))
	usedFiles := make([]bool, len(files))
	usedLinks := make([]bool, len(links))

	take := func(pool []post.Attachment, used []bool, i int, what string) error {
		if i < 0 || i >= len(pool) {
			return post.ErrInvalidOrder(fmt.Sprintf("%s %d was not sent", what, i))
		}
		if used[i] {
			return post.ErrInvalidOrder(fmt.Sprintf("%s %d is listed twice", what, i))
		}
		used[i] = true
		next = append(next, pool[i])
		return nil
	}

	for _, slot := range order {
		switch slot.Kind {
		case post.SlotFile:
			if err := take(files, usedFiles, slot.Index, "new file"); err != nil {
				return nil, err
			}
		case post.SlotURL:
			if err := take(links, usedLinks, slot.Index, "url"); err != nil {
				return nil, err
			}
		default:
			a, ok := byID[slot.ID]
			if !ok {
				return nil, post.ErrUnknownAttachment(slot.ID)
			}
			if seenIDs[slot.ID] {
				return nil, post.ErrInvalidOrder(fmt.Sprintf("attachment %d is listed twice", slot.ID))
			}
			seenIDs[slot.ID] = true
			next = append(next, a)
		}
	}

	for i, used := range usedFiles {
		if !used {
			return nil, post.ErrInvalidOrder(fmt.Sprintf("new file %d is missing in order", i))
		}
	}
	for i, used := range usedLinks {
		if !used {
			return nil, post.ErrInvalidOrder(fmt.Sprintf("url %d is missing in order", i))
		}
	}

	renumber(next)
	return next, nil
}

func sameAttachments(a, b []post.Attachment) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID == 0 || a[i].ID != b[i].ID {
			return false
		}
	}
	return true
}

// renumber выставляет позиции по порядку в срезе.
func renumber(items []post.Attachment) {
	for i := range items {
		items[i].Position = uint(i)
	}
}
