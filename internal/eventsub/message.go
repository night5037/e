package eventsub

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/preview"
)

type Message = command.Input

const (
	maxMessageAge  = 10 * time.Minute
	futureSkew     = 30 * time.Second
	replayCapacity = 8192
)

type notificationFrame struct {
	Metadata struct {
		ID      string    `json:"message_id"`
		Type    string    `json:"message_type"`
		Stamp   time.Time `json:"message_timestamp"`
		Topic   string    `json:"subscription_type"`
		Version string    `json:"subscription_version"`
	} `json:"metadata"`
	Payload struct {
		Subscription struct {
			ID        string `json:"id"`
			Type      string `json:"type"`
			Version   string `json:"version"`
			Status    string `json:"status"`
			Condition struct {
				Broadcaster string `json:"broadcaster_user_id"`
				User        string `json:"user_id"`
			} `json:"condition"`
		} `json:"subscription"`
		Event struct {
			ID            string  `json:"message_id"`
			Broadcaster   string  `json:"broadcaster_user_id"`
			Login         string  `json:"chatter_user_login"`
			User          string  `json:"chatter_user_id"`
			Source        *string `json:"source_broadcaster_user_id"`
			SourceMessage *string `json:"source_message_id"`
			Message       struct {
				Text string `json:"text"`
			} `json:"message"`
		} `json:"event"`
	} `json:"payload"`
}

type replayRecord struct {
	delivery, chat string
	expires        time.Time
}

// One sequential reader owns the filter for the entire reconnect loop.
// Retain only message identifiers, never the command text or chatter history.
type filter struct {
	seenLines map[string]time.Time
	ordinary  func(string, time.Time)
	observe   func(string, string, string, time.Time) bool

	channelID                  string
	ignored, deliveries, chats map[string]bool
	queue                      []replayRecord
}

func newFilter(ignored []string) *filter {
	f := &filter{channelID: preview.BroadcasterID, ignored: map[string]bool{BotID: true}, deliveries: make(map[string]bool), chats: make(map[string]bool)}
	for _, id := range ignored {
		f.ignored[id] = true
	}
	return f
}

func validMessageID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if r < 33 || r > 126 {
			return false
		}
	}
	return true
}

func (f *filter) accept(raw []byte, subscriptionID string, now time.Time) (Message, bool) {
	const topic = "channel.chat.message"
	var frame notificationFrame
	if len(raw) > 128<<10 || !utf8.Valid(raw) || json.Unmarshal(raw, &frame) != nil {
		return Message{}, false
	}
	m, s, e := frame.Metadata, frame.Payload.Subscription, frame.Payload.Event
	if m.Type != "notification" || m.Topic != topic || m.Version != "1" || !validMessageID(m.ID) ||
		m.Stamp.IsZero() || now.Sub(m.Stamp) > maxMessageAge || m.Stamp.Sub(now) > futureSkew {
		return Message{}, false
	}
	if !validMessageID(subscriptionID) || s.ID != subscriptionID || s.Type != topic || s.Version != "1" ||
		s.Status != "enabled" || s.Condition.Broadcaster != f.channelID || s.Condition.User != BotID {
		return Message{}, false
	}
	id, err := strconv.ParseUint(e.User, 10, 64)
	if err != nil || id == 0 || e.User[0] == '0' || f.ignored[e.User] || !validMessageID(e.ID) ||
		e.Broadcaster != f.channelID || e.Source != nil || e.SourceMessage != nil {
		return Message{}, false
	}
	text := e.Message.Text
	if len(text) > 2048 || strings.ContainsAny(text, "\r\n\x00") {
		return Message{}, false
	}
	if !strings.HasPrefix(text, preview.Prefix) {
		matched := false
		if (f.ordinary != nil || f.observe != nil) && strings.TrimSpace(text) != "" && now.Sub(m.Stamp) < 15*time.Second {
			if f.seenLines == nil {
				f.seenLines = make(map[string]time.Time)
			}
			if len(f.seenLines) >= 8192 {
				for id, until := range f.seenLines {
					if now.After(until) {
						delete(f.seenLines, id)
					}
				}
			}
			if _, ok := f.seenLines[e.ID]; !ok && len(f.seenLines) < 8192 {
				f.seenLines[e.ID] = now.Add(20 * time.Second)
				if f.ordinary != nil {
					f.ordinary(e.User, m.Stamp)
				}
				if f.observe != nil {
					matched = f.observe(e.User, e.ID, text, m.Stamp)
				}
			}
		}
		if !matched {
			return Message{}, false
		}
		text = "-a " + text
	}
	cmd := text[len(preview.Prefix):]
	if len(cmd) == 0 || !(cmd[0] >= 'a' && cmd[0] <= 'z' || cmd[0] >= 'A' && cmd[0] <= 'Z' || cmd[0] >= '0' && cmd[0] <= '9') {
		return Message{}, false
	}
	for len(f.queue) > 0 && now.After(f.queue[0].expires) {
		old := f.queue[0]
		delete(f.deliveries, old.delivery)
		delete(f.chats, old.chat)
		f.queue[0] = replayRecord{}
		f.queue = f.queue[1:]
	}
	// Fail closed on overload rather than evicting still-valid replay IDs.
	if f.deliveries[m.ID] || f.chats[e.ID] || len(f.queue) >= replayCapacity {
		return Message{}, false
	}
	f.deliveries[m.ID], f.chats[e.ID] = true, true
	f.queue = append(f.queue, replayRecord{m.ID, e.ID, now.Add(maxMessageAge + futureSkew)})
	stamp := m.Stamp
	if stamp.After(now) {
		stamp = now
	}
	return Message{Received: stamp, ID: e.ID, DeliveryID: m.ID, UserID: e.User, Login: e.Login, Text: text}, true
}
