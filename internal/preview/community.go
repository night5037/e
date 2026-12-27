package preview

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type CommunityReply struct {
	Message string
	Card    *communityProfile
}

var favoriteCode = regexp.MustCompile("^[a-zA-Z0-9_:-]{1,40}$")

func (s *Session) Community(user, action, value, banner, color, emote string, now time.Time) CommunityReply {
	out := CommunityReply{}
	if !validUser(user) {
		out.Message = "Select a test profile."
		return out
	}
	commit := func(fn func(*channelData) string) string {
		reply, diag := s.commitAction(fn)
		if diag != "" {
			return diag
		}
		return reply
	}
	if (action == "monthly" || action == "annual" || action == "personal" || action == "join") && s.data.Controls.Disabled[s.data.Controls.mode()+"/stats"] {
		out.Message = "Stats disabled."
		return out
	}
	switch action {
	case "ideas", "approve", "reject", "vote", "unvote", "remove":
		if s.data.Controls.Disabled[s.data.Controls.mode()+"/community"] {
			out.Message = "Community disabled."
			return out
		}
		if action == "ideas" {
			out.Message = s.data.Ideas.list(user)
			return out
		}
		out.Message = commit(func(d *channelData) string { return d.Ideas.action(user, action, value) }) + "\n" + s.data.Ideas.list(user)
	case "alertsOn", "alertsOff":
		out.Message = commit(func(d *channelData) string { return d.Alerts.configure(d, user, action == "alertsOn", now) })
	case "annual", "personal":
		if action == "annual" && !s.data.Activity.Listed[user] {
			out.Message = "Join rankings to view the community year."
			return out
		}
		out.Message = s.data.Activity.annual(user, value, action == "annual", now)
	case "monthly":
		if !s.data.Activity.Listed[user] {
			out.Message = "Join rankings to view the community recap."
			return out
		}
		out.Message = s.data.Activity.monthly(user, value, now)
	case "join", "leave":
		name := "optout"
		if action == "join" {
			name = "optin"
		}
		out.Message = commit(func(d *channelData) string {
			msg, _ := d.Activity.preference(user, name, []string{"leaderboard"})
			return msg
		})
	case "breakdown":
		if s.data.Controls.Disabled[s.data.Controls.mode()+"/stats"] {
			out.Message = "Stats disabled."
			return out
		}
		out.Message = s.data.Activity.lookup(user, "activity", []string{value}, now)
		if s.data.Activity.Days[user] != nil {
			out.Message += "\n" + s.data.Activity.lookup(user, "commandstats", []string{value}, now)
		}
	case "card", "saveCard":
		if s.data.Controls.Disabled[s.data.Controls.mode()+"/profiles"] {
			out.Message = "Profiles are disabled."
			return out
		}
		p, ok := s.data.withCurrentBadges(now).Social.Profiles[user]
		if !ok {
			out.Message = "Use ?optin profile to create your private card."
			return out
		}
		if action == "saveCard" {
			value = strings.TrimSpace(value)
			emote = strings.TrimSpace(emote)
			if banner != "Crimson" && banner != "Midnight" && banner != "Sunset" || !profileHex.MatchString(color) || !safeAwayNote(value) || utf8.RuneCountInString(value) > 100 || emote != "" && !favoriteCode.MatchString(emote) {
				out.Message = "Check your banner, color, bio and emote code. No links or mentions."
				return out
			}
			p.Banner, p.Color, p.Bio, p.Favorite = banner, strings.ToUpper(color), value, emote
			if err := s.update(func(d *channelData) { d.Social.Profiles[user] = p }); err != nil {
				out.Message = "Could not save profile."
				return out
			}
			out.Message = "Card saved."
		}
		out.Card = &p
	default:
		out.Message = "Unknown action."
	}
	return out
}
