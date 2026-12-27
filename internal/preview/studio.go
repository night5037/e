package preview

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/api"
)

type Custom struct{ Text, Mode string }
type Studio struct {
	Online   bool
	Custom   map[string]Custom
	Disabled map[string]bool
}

func (s *Session) Studio() Studio { return s.data.Controls }

var customKey = regexp.MustCompile("^[a-z][a-z0-9]{0,23}$")
var templateVars = strings.NewReplacer("{user}", "user", "{channel}", "channel", "{mode}", "mode")

func (s *Session) Configure(action, key, value, mode string) error {
	key = strings.ToLower(strings.TrimPrefix(key, "~"))
	var invalid bool
	err := s.update(func(d *channelData) {
		c := &d.Controls
		switch action {
		case "mode":
			if mode != "Offline" && mode != "Live" {
				invalid = true
				return
			}
			c.Online = mode == "Live"
		case "save", "remove":
			_, reserved := command.Lookup(key)
			if reserved || key == "rem" || !customKey.MatchString(key) {
				invalid = true
				return
			}
			if action == "remove" {
				delete(c.Custom, key)
				return
			}
			value = strings.TrimSpace(value)
			_, exists := c.Custom[key]
			if !exists && len(c.Custom) >= 25 || mode != "Both" && mode != "Live" && mode != "Offline" || value == "" || !safeAwayNote(value) || utf8.RuneCountInString(value) > 180 || strings.ContainsAny(templateVars.Replace(value), "{}|") || strings.HasPrefix(value, "~") {
				invalid = true
				return
			}
			if c.Custom == nil {
				c.Custom = map[string]Custom{}
			}
			c.Custom[key] = Custom{value, mode}
		case "disable", "enable":
			if mode != "Live" && mode != "Offline" {
				invalid = true
				return
			}
			found := false
			for _, spec := range command.Specs() {
				if spec.Stage == api.Preview && strings.ToLower(string(spec.Category)) == key && spec.Category != api.CategoryPrivacy && spec.Category != api.CategoryPreferences {
					found = true
				}
			}
			if !found {
				invalid = true
				return
			}
			if c.Disabled == nil {
				c.Disabled = map[string]bool{}
			}
			if action == "disable" {
				c.Disabled[mode+"/"+key] = true
			} else {
				delete(c.Disabled, mode+"/"+key)
			}
		default:
			invalid = true
		}
	})
	if invalid {
		return errors.New("invalid simulator control")
	}
	return err
}

func (c Studio) mode() string {
	if c.Online {
		return "Live"
	}
	return "Offline"
}
func (c Studio) available(spec command.Spec) bool {
	return (spec.Mode == api.Both || string(spec.Mode) == c.mode()) && !c.Disabled[c.mode()+"/"+strings.ToLower(string(spec.Category))]
}

func (s *Session) Try(ctx context.Context, user, line string, ping, commands bool, now time.Time) (string, string) {
	if !validUser(user) || ctx.Err() != nil || len(line) > 2048 || !utf8.ValidString(line) {
		return "", ""
	}
	p := s.data.People[user]
	now = p.local(now)
	if parts, chain := splitChain(line); chain {
		if len(parts) == 0 {
			return "", "Use two or three read-only commands separated by |."
		}
		var replies []string
		for _, part := range parts {
			reply, diag := s.dispatch(ctx, user, part, ping, commands, now)
			if diag != "" || reply == "" {
				return "", "One of those commands is unavailable."
			}
			reply, _ = p.format(reply, "")
			replies = append(replies, reply)
		}
		joined := strings.Join(replies, " • ")
		if utf8.RuneCountInString(joined) > 450 {
			return "", "Chain response too long. Use fewer commands."
		}
		return joined, ""
	}
	if strings.HasPrefix(line, Prefix) {
		key := strings.ToLower(strings.TrimPrefix(line, Prefix))
		if expanded, ok := s.data.Shortcuts.expand(user, line); ok {
			if s.data.Controls.Disabled[s.data.Controls.mode()+"/aliases"] {
				return "", "Shortcuts are disabled."
			}
			line = expanded
		} else if item, ok := s.data.Controls.Custom[key]; ok && s.data.Shortcuts[user][key] == "" {
			if _, reserved := command.Lookup(key); reserved {
				return "", "Reserved command."
			}
			mode := s.data.Controls.mode()
			if item.Mode != "Both" && item.Mode != mode {
				return "", "Custom command unavailable in this mode."
			}
			return strings.NewReplacer("{user}", user, "{channel}", Channel, "{mode}", mode).Replace(item.Text), ""
		}
	}
	reply, diag := s.dispatch(ctx, user, line, ping, commands, now)
	if diag == "" && s.data.Alerts.Enabled[user] {
		var notice string
		if err := s.update(func(d *channelData) { notice = d.Alerts.check(d, user, now) }); err == nil && notice != "" {
			if reply != "" {
				reply += " • "
			}
			reply += notice
		}
	}
	if !strings.HasPrefix(line, Prefix) {
		return reply, diag
	}
	return p.format(reply, diag)
}
