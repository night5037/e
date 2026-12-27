package preview

import (
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/phrasing"
	"github.com/night5037/e/internal/utility"
	"github.com/night5037/e/internal/yrg"
	"regexp"
	"slices"
	"strconv"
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
	if !ok || !strings.EqualFold(strings.TrimSuffix(strings.TrimSuffix(first, ","), ":"), "@ragegpt") || q == "" || len(q) > 300 || strings.ContainsAny(q, "|@") || strings.HasPrefix(q, Prefix) {
		return ""
	}
	if s.data.Controls.Disabled[s.data.Controls.mode()+"/ai"] {
		return ""
	}
	if privateText.MatchString(q) || !s.reserve(user, now) {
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

var privateText = regexp.MustCompile("(?i)@|https?[:/]|www[.]|[0-9]{6}|[0-9]([ .()-]*[0-9]){6}|password|passcode|token|secret|api[ _-]?key|address|phone|[|]")
var arithmetic = regexp.MustCompile("^[0-9 +*/().-]+$")

func (s *Session) assist(user, name, q string, now time.Time) string {
	m := s.minds[user]
	if m == nil {
		return "Use ?optin ai for local answers. No messages go to an AI provider."
	}
	if !s.reserve(user, now) {
		return "Assistant limit reached. Try again in a minute."
	}
	if len(q) > 500 || privateText.MatchString(q) {
		return "Use short public text without links, handles or credentials."
	}
	switch name {
	case "factcheck":
		return yrg.Check(q)
	case "catchup":
		minutes := 0
		if q != "" {
			n, err := strconv.Atoi(q)
			if err != nil || n < 1 || n > 1440 {
				return "Use ?catchup with 1–1440 minutes."
			}
			minutes = n
		}
		return s.history.Recap(minutes, now)
	case "summarize":
		if strings.EqualFold(q, "recent") {
			m.prune(now)
			var keys []string
			for _, visit := range m.topics {
				if !slices.Contains(keys, visit.key) {
					keys = append(keys, visit.key)
				}
			}
			if len(keys) == 0 {
				return "No recent archive topics for this profile."
			}
			return "Your recent topics • " + strings.Join(keys, " → ") + " • ?source <key>"
		}
		if result := phrasing.Summary(q); result != "" {
			return result
		}
		return "Supply two short public sentences or use ?summarize recent."
	case "rewrite":
		if v := phrasing.Rewrite(q); v != "" {
			return v
		}
		return "No simpler wording found. Try ?rewrite In order to join, utilize the link."
	case "gpt", "explain", "ask":
		lower := strings.ToLower(strings.TrimSpace(strings.TrimRight(q, "!?.")))
		if reply := m.follow(lower, now); reply != "" {
			return reply
		}
		for _, intro := range []string{"how do i use ", "how to use ", "what does the command ", "help with ", "how does ", "how do i "} {
			if strings.HasPrefix(lower, intro) {
				key := strings.TrimPrefix(strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(lower, intro), " work"), " do"), "?")
				switch key {
				case "set a reminder", "reminder":
					key = "remind"
				case "check the weather":
					key = "weather"
				case "get a cookie":
					key = "cookie"
				case "link lastfm":
					key = "linklastfm"
				}
				if spec, ok := command.Lookup(key); ok && spec.Stage == "Preview" {
					return command.LiveSpec(spec).Describe()
				}
			}
		}

		term := strings.ToLower(strings.Trim(q, " ?!."))
		for _, p := range []string{"what is ", "what does ", "a ", "an "} {
			term = strings.TrimPrefix(term, p)
		}
		term = strings.TrimSuffix(term, " mean")
		switch term {
		case "vod":
			return "VOD means video on demand. It’s a recording you can watch after a stream."
		case "afk":
			return "AFK means away from keyboard. Try ?afk lunch."
		case "emote":
			return "An emote is a chat image triggered by its exact name. Capitalization matters."
		case "lurk", "lurking":
			return "Lurking means watching a stream without joining the chat."
		case "raid":
			return "A raid brings viewers from one channel into another stream."
		}
		term = strings.TrimPrefix(term, "calculate ")
		term = strings.NewReplacer(" plus ", " + ", " minus ", " - ", " times ", " * ", " divided by ", " / ", " x ", " * ").Replace(term)
		if arithmetic.MatchString(term) {
			return utility.Lookup("calculate", []string{term})
		}
	}
	return m.answer(q, now)
}

// Sliding per-profile limit shared by mentions and explicit requests.
// Toggling consent cannot refill it. No request text is logged.
func (s *Session) reserve(user string, now time.Time) bool {
	if s.assistantUsage == nil {
		s.assistantUsage = map[string][]time.Time{}
	}
	times := slices.DeleteFunc(s.assistantUsage[user], func(t time.Time) bool { return now.Sub(t) >= time.Minute })
	limit := 12
	if chatKey.MatchString(user) {
		limit = 20
	}
	if len(times) >= limit {
		return false
	}
	s.assistantUsage[user] = append(times, now)
	return true
}

// AssistantHealth provides counts only. Never return remembered keys.
type AssistantHealth struct {
	Enabled   bool
	Remaining int
}

func (s *Session) AssistantStatus(user string, now time.Time) AssistantHealth {
	remaining := 12
	for _, t := range s.assistantUsage[user] {
		if now.Sub(t) < time.Minute {
			remaining--
		}
	}
	return AssistantHealth{Enabled: s.minds[user] != nil, Remaining: remaining}
}

// Hold only reviewed card keys for follow-ups, never the viewer's question.
func (m *mind) follow(q string, now time.Time) string {
	m.prune(now)
	if len(m.topics) == 0 {
		return ""
	}
	last := m.topics[len(m.topics)-1].key
	for _, c := range yrg.Archive {
		if c.Key != last {
			continue
		}
		switch q {
		case "when", "when was that", "what year", "what year was that":
			if c.Date == "" {
				return "That source has no verified date. " + c.URL
			}
			return "The archive dates this entry to " + c.Date + ". " + c.URL
		case "where did you get that", "link", "proof", "source", "source please":
			return c.URL
		case "tell me more", "another one", "more", "what else", "what happened next":
			best := 0
			var pick yrg.Card
			for _, v := range yrg.Archive {
				if v.URL == c.URL || q == "what happened next" && (len(c.Date) != 10 || len(v.Date) != 10 || v.Date <= c.Date) {
					continue
				}
				if slices.ContainsFunc(m.topics, func(x topicVisit) bool { return x.key == v.Key }) {
					continue
				}
				n := 0
				for _, w := range strings.Fields(c.Key + " " + c.Tags) {
					if len(w) < 3 || slices.Contains([]string{"yrg", "term", "collab", "iceberg", "community", "youtube", "lore", "reaction", "roots", "old", "chat", "video", "stream", "gaming"}, w) {
						continue
					}
					if slices.Contains(strings.Fields(v.Key+" "+v.Tags), w) {
						n++
						if w == c.Key {
							n += 3
						}
					}
				}
				if n > best || n == best && n > 0 && q == "what happened next" && v.Date < pick.Date {
					best = n
					pick = v
				}
			}
			if best == 0 {
				return "That’s the last related source I could verify. Try ?timeline " + c.Key + "."
			}
			m.remember(pick, now)
			return yrg.Cite(pick)
		}
	}
	return ""
}
