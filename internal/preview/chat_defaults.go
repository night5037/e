package preview

import (
	"github.com/night5037/e/internal/command"
	"strings"
	"time"
)

func (p *ChatPeople) defaults(u string, now time.Time) {
	if !chatKey.MatchString(u) || p.choices[u] != nil || len(p.choices) >= 16384 {
		return
	}
	if p.choices == nil {
		p.choices = map[string]map[string]bool{}
	}
	p.choices[u] = map[string]bool{}
	p.enable(u, now)
}
func (p *ChatPeople) enable(u string, now time.Time) {
	d := &p.session.data
	for _, key := range []string{"profile", "sharing", "cookies"} {
		d.Social.preference(u, "optin", []string{key}, now)
	}
	for _, key := range []string{"stats", "leaderboard"} {
		d.Activity.preference(u, "optin", []string{key})
	}
	if d.Timers.Incoming == nil {
		d.Timers.Incoming = map[string]bool{}
	}
	d.Timers.Incoming[u] = true
	if p.session.minds[u] == nil {
		p.session.minds[u] = new(mind)
	}
	d.Prefs.command(u, "optin", []string{"all"})
}
func (p *ChatPeople) choose(u, n, key string, now time.Time) (string, bool) {
	off := n == "optout"
	m := p.choices[u]
	if m == nil {
		return "Session is full.", true
	}
	if key == "all" {
		p.choices[u] = map[string]bool{}
		if !off {
			p.enable(u, now)
			return "All commands enabled. Profiles and activity are public. Blocks still apply.", true
		}
		for _, s := range command.Specs() {
			if p.enabled(s.Name) {
				p.choices[u][s.Name] = true
			}
		}
		p.clearAway(u, now)
		p.clearTimers(u)
		p.clearCookies(u)
		d := &p.session.data
		delete(p.session.minds, u)
		d.Social.preference(u, n, []string{"all"}, now)
		d.Activity.preference(u, n, []string{"all"})
		d.Prefs.command(u, n, []string{"all"})
		return "All commands disabled. Use ?optin all or ?optin <command>.", true
	}
	switch key {
	case "os":
		key = "offlinerscore"
	case "topsongs":
		key = "toptracks"
	case "mute":
		key = "quiet"
	case "reminder":
		key = "remind"
	}
	s, ok := command.Lookup(key)
	if !ok || !p.enabled(s.Name) {
		return "", false
	}
	switch s.Name {
	case "optin", "optout", "forgetme", "block", "unblock", "privacy", "commands", "unlinklastfm", "unset":
		return "Help and privacy controls stay available.", true
	}
	m[s.Name] = off
	if !off {
		d := &p.session.data
		switch s.Category {
		case "AI":
			if p.session.minds[u] == nil {
				p.session.minds[u] = new(mind)
			}
		case "Stats":
			d.Activity.preference(u, n, []string{"stats"})
		case "Profiles", "Achievements":
			d.Social.preference(u, n, []string{"profile"}, now)
			if s.Name == "profile" {
				d.Social.preference(u, n, []string{"sharing"}, now)
			}
		case "Cookies":
			d.Social.preference(u, n, []string{"cookies"}, now)
		case "Reminders":
			d.Prefs.command(u, n, []string{"reminders"})
			if d.Timers.Incoming == nil {
				d.Timers.Incoming = map[string]bool{}
			}
			d.Timers.Incoming[u] = true
		case "Status":
			d.Prefs.command(u, n, []string{"afk"})
		}
	} else if s.Name == "profile" {
		p.session.data.Social.preference(u, n, []string{"sharing"}, now)
	} else if strings.Contains(" afk gn brb ", " "+s.Name+" ") {
		p.clearAway(u, now)
	}
	if off {
		return "?" + s.Name + " disabled.", true
	}
	return "?" + s.Name + " enabled.", true
}
