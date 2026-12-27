package member

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type note struct {
	ID   int64
	Text string
	Due  int64
}
type notebook struct {
	next  int64
	items []note
}

func changeNotes(p *profile, c change, now time.Time) bool {
	book, _ := p.data["notes"].(notebook)
	switch c.Action {
	case "notes.add":
		v := strings.TrimSpace(c.Value)
		if v == "" || len(book.items) >= 16 || utf8.RuneCountInString(v) > 180 || strings.IndexFunc(v, unicode.IsControl) >= 0 {
			return false
		}
		if c.Number != 0 && (c.Number <= now.Unix() || c.Number > now.Add(23*time.Hour).Unix()) {
			return false
		}
		book.next++
		book.items = append(book.items, note{ID: book.next, Text: v, Due: c.Number})
	case "notes.delete":
		i := slices.IndexFunc(book.items, func(n note) bool { return n.ID == c.Number })
		if i < 0 {
			return false
		}
		book.items = slices.Delete(book.items, i, i+1)
	default:
		return false
	}
	p.data["notes"] = book
	return true
}
func init() {
	features["notes"] = feature{apply: changeNotes, view: func(p *profile, _ map[string]*profile, _ time.Time) any {
		book, _ := p.data["notes"].(notebook)
		if book.items == nil {
			return []note{}
		}
		return book.items
	}}
}
