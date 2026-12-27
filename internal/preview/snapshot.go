package preview

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const SnapshotFile = "twitch-public.local.json"

// Only public fields are retained. A missing section means the lookup failed.
type ChannelSnapshot struct {
	Fetched               time.Time
	BroadcasterID         string
	Created               time.Time
	Title, Game, Language string
	Tags                  []string
	Stream                *StreamRecord
	Chat                  *ChatRecord
}
type StreamRecord struct {
	UserID  string    `json:"user_id"`
	Started time.Time `json:"started_at"`
	Viewers *int      `json:"viewer_count"`
}
type ChatRecord struct {
	ID          string `json:"broadcaster_id"`
	Slow        *bool  `json:"slow_mode"`
	Seconds     *int   `json:"slow_mode_wait_time"`
	Followers   *bool  `json:"follower_mode"`
	Minutes     *int   `json:"follower_mode_duration"`
	Subscribers *bool  `json:"subscriber_mode"`
	Emotes      *bool  `json:"emote_mode"`
}

func (s *Session) twitch(user, name string, args []string, now time.Time) string {
	if result := twitchUtility(user, name, args, now); result != "" {
		return result
	}
	if len(args) > 0 && !strings.EqualFold(args[0], Channel) {
		return "Snapshots cover yourragegaming only."
	}
	const missing = "No recent Twitch data. Use Refresh channel data in RageGPT Sign In on Windows."
	if s.path == "" {
		return missing
	}
	f, err := os.Open(filepath.Join(filepath.Dir(s.path), SnapshotFile))
	if err != nil {
		return missing
	}
	defer f.Close()
	var data ChannelSnapshot
	raw, err := io.ReadAll(io.LimitReader(f, 32769))
	if err != nil || len(raw) > 32768 || json.Unmarshal(raw, &data) != nil || data.BroadcasterID != BroadcasterID || data.Fetched.After(now) || now.Sub(data.Fetched) > 15*time.Minute {
		return missing
	}
	answer := strings.Join(strings.Fields(data.describe(name)), " ")
	if answer == "" {
		answer = "Not reported by Twitch."
	}
	return "Snapshot " + data.Fetched.UTC().Format("15:04 UTC") + " • " + answer
}

func (d ChannelSnapshot) describe(name string) string {
	switch name {
	case "title":
		return d.Title
	case "game":
		return d.Game
	case "streamlanguage":
		return d.Language
	case "tags":
		return strings.Join(d.Tags[:min(5, len(d.Tags))], ", ")
	case "channelage":
		if !d.Created.IsZero() {
			return "Account created " + d.Created.UTC().Format(time.DateOnly)
		}
	case "streaminfo", "uptime", "viewers":
		if d.Stream == nil {
			return "No public stream returned."
		}
		r := d.Stream
		if r.UserID != d.BroadcasterID {
			return ""
		}
		if name == "viewers" {
			if r.Viewers != nil {
				return fmt.Sprintf("%d viewers", *r.Viewers)
			}
			return ""
		}
		if r.Started.IsZero() || r.Started.After(d.Fetched) {
			return ""
		}
		elapsed := d.Fetched.Sub(r.Started).Truncate(time.Second).String()
		if name == "uptime" {
			return elapsed
		}
		return "Live for " + elapsed + " • " + d.Game + " • " + d.Title
	case "chatmode", "slowmode", "followmode":
		if d.Chat == nil || d.Chat.ID != d.BroadcasterID {
			return ""
		}
		c := d.Chat
		slow, follow := "Slow mode unknown", "Follow mode unknown"
		if c.Slow != nil {
			if !*c.Slow {
				slow = "Slow mode off"
			} else if c.Seconds != nil {
				slow = fmt.Sprintf("Slow mode %ds", *c.Seconds)
			}
		}
		if c.Followers != nil {
			if !*c.Followers {
				follow = "Follow mode off"
			} else if c.Minutes != nil {
				follow = fmt.Sprintf("Followers only (%dm)", *c.Minutes)
			}
		}
		if name == "slowmode" {
			return slow
		}
		if name == "followmode" {
			return follow
		}
		parts := []string{slow, follow}
		if c.Subscribers != nil && *c.Subscribers {
			parts = append(parts, "subscribers only")
		}
		if c.Emotes != nil && *c.Emotes {
			parts = append(parts, "emotes only")
		}
		return strings.Join(parts, " • ")
	}
	return ""
}

func (d ChannelSnapshot) Describe(name string) string { return d.describe(name) }
