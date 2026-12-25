package preview

import (
	"fmt"
	"regexp"
	"strings"
)

// The local preview owns and serializes this transient state. A blank actor
// represents the target's own opt-outs. Blocks are directional.
type preferenceKey struct{ target, actor string }
type featureMask uint8

const (
	prefAFK featureMask = 1 << iota
	prefReminders
)

type preferences struct{ Denied map[preferenceKey]featureMask }

var preferenceMention = regexp.MustCompile(`^@[a-zA-Z0-9_]{1,25}$`)

func preferenceFeature(name string) featureMask {
	switch strings.ToLower(name) {
	case "afk", "away", "gn", "goodnight", "rafk", "brb", "back", "return", "status", "awayuntil":
		return prefAFK
	case "reminders", "remind", "remindme", "myreminders", "unset", "cancel", "remindat", "snooze", "reschedule", "repeatreminder", "nextreminder", "pausealerts", "unpausealerts", "nextchat", "reminduser", "incoming":
		return prefReminders
	case "all":
		return prefAFK | prefReminders
	}
	return 0
}

func (p *preferences) allowed(target, actor, feature string) bool {
	mask := preferenceFeature(feature)
	if mask == 0 || target == "" || actor == "" {
		return false
	}
	target, actor = strings.ToLower(target), strings.ToLower(actor)
	if p.Denied[preferenceKey{target, ""}]&mask != 0 {
		return false
	}
	return actor == target || p.Denied[preferenceKey{target, actor}]&mask == 0
}

func (p *preferences) command(user, name string, args []string) string {
	if user == "" {
		return "Choose a preview user first."
	}
	key := preferenceKey{target: strings.ToLower(user)}
	switch name {
	case "block", "unblock":
		if len(args) != 2 || !preferenceMention.MatchString(args[0]) {
			return "Choose @user and a feature (afk, reminders or all)."
		}
		key.actor = strings.ToLower(args[0][1:])
		if key.actor == key.target {
			return "Use ~optout or ~optin for yourself."
		}
	case "optout", "optin":
		if len(args) != 1 {
			return "Choose afk, reminders or all."
		}
	default:
		return ""
	}
	mask := preferenceFeature(args[len(args)-1])
	if mask == 0 {
		return "Choose afk, reminders or all."
	}
	if name == "block" || name == "optout" {
		if p.Denied == nil {
			p.Denied = make(map[preferenceKey]featureMask)
		}
		p.Denied[key] |= mask
		if name == "block" {
			return "Blocked for the selected features."
		}
		return "Opted out of the selected features."
	}
	if left := p.Denied[key] &^ mask; left != 0 {
		p.Denied[key] = left
	} else {
		delete(p.Denied, key)
	}
	if name == "unblock" {
		return "Unblocked for the selected features. Opt-outs are unchanged."
	}
	return "Opted in to the selected features. Blocks are unchanged."
}

func (k preferenceKey) MarshalText() ([]byte, error) {
	return []byte(k.target + "@" + k.actor), nil
}

func (k *preferenceKey) UnmarshalText(data []byte) error {
	target, actor, ok := strings.Cut(string(data), "@")
	if !ok || !preferenceMention.MatchString("@"+target) || (actor != "" && !preferenceMention.MatchString("@"+actor)) {
		return fmt.Errorf("invalid preview preference key")
	}
	k.target, k.actor = strings.ToLower(target), strings.ToLower(actor)
	return nil
}
