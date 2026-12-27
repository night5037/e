package preview

import (
	"github.com/night5037/e/internal/yrg"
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
