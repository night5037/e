package preview

import (
	"github.com/night5037/e/internal/yrg"
	"strings"
	"time"
)

// Only approved archive keys can enter session memory.
type topicVisit struct {
	key string
	at  time.Time
}
type mind struct{ topics []topicVisit }

func (m *mind) prune(now time.Time) {
	for len(m.topics) > 0 && (now.Before(m.topics[0].at) || now.Sub(m.topics[0].at) >= 10*time.Minute) {
		m.topics[0] = topicVisit{}
		m.topics = m.topics[1:]
	}
}
func (m *mind) remember(c yrg.Card, now time.Time) {
	m.prune(now)
	if len(m.topics) == 6 {
		m.topics = m.topics[1:]
	}
	m.topics = append(m.topics, topicVisit{c.Key, now})
}

func (s *Session) mention(user, line string, now time.Time) string {
	m := s.minds[user]
	if m == nil || s.Silent(user) {
		return ""
	}
	first, q, ok := strings.Cut(line, " ")
	q = strings.TrimSpace(q)
	if !ok || !strings.EqualFold(strings.TrimSuffix(strings.TrimSuffix(first, ","), ":"), "@ragegpt") || q == "" || len(q) > 300 || strings.ContainsAny(q, "~|@") {
		return ""
	}
	if s.data.Controls.Disabled[s.data.Controls.mode()+"/ai"] {
		return ""
	}
	return m.answer(q, now)
}
func (m *mind) answer(q string, now time.Time) string {
	m.prune(now)
	if strings.EqualFold(q, "source?") || strings.EqualFold(q, "source") {
		if len(m.topics) == 0 {
			return "Ask about a YRG topic first."
		}
		return yrg.Lookup("source", m.topics[len(m.topics)-1].key)
	}
	result := yrg.Voice(q)
	if hits := yrg.Find(q); len(hits) > 0 && result == yrg.Cite(hits[0]) {
		m.remember(hits[0], now)
	}
	return result
}
