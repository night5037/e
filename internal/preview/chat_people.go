package preview

import (
	"context"
	"fmt"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/history"
	"regexp"
	"strings"
	"sync"
	"time"
)

const PeopleNames = TimerNames + " " + "afk gn rafk back brb awayuntil quiet resume status optin optout block unblock mydata forgetme alias aliases unalias timezone compact language silent unping profile bio clearbio titlebadge joindate profilecolor linecount topchatters offlinerscore offliners streak activity wrapped myrank commandstats cookie cookies cookiestats gifters cookiejar achievements progress milestones gpt ask explain rewrite factcheck catchup summarize"

var chatKey = regexp.MustCompile(`^uid_[1-9][0-9]{0,19}$`)
var renderKey = regexp.MustCompile(`\buid_[1-9][0-9]{0,19}\b`)
var chatLogin = regexp.MustCompile(`^[a-z0-9_]{1,25}$`)

func communityUser(user string) bool { return validUser(user) || chatKey.MatchString(user) }

// Only authenticated IDs are state keys. No shared desktop profiles.
// Logins are display labels, never authorization credentials.
type ChatPeople struct {
	ledgerPath string
	choices    map[string]map[string]bool
	parents    map[int64]parentNote
	awayTimers map[string]awayTimer
	returns    []returnNotice
	cookies    map[string]cookieWallet
	cookiePath string
	mu         sync.Mutex
	session    Session
	labels     map[string]string
	enabled    func(string) bool
}

func NewChatPeople(enabled func(string) bool) *ChatPeople {
	return &ChatPeople{labels: map[string]string{}, enabled: enabled, session: Session{history: history.New(), minds: map[string]*mind{}}}
}
func (p *ChatPeople) Observe(id string, ordinary bool, cmd, mode string, now time.Time, messageID ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	u := "uid_" + id
	s := &p.session
	p.defaults(u, now)
	if ordinary {
		parent := ""
		if len(messageID) > 0 {
			parent = messageID[0]
		}
		changed := false
		for i, r := range s.data.Timers.Pending {
			if r.User == u && r.OnChat && (r.Sender == "" || s.data.Timers.Incoming[u]) {
				s.data.Timers.Pending[i].At = now
				s.data.Timers.Pending[i].OnChat = false
				if item, ok := p.parents[r.ID]; ok && parent != "" {
					item.parent = parent
					p.parents[r.ID] = item
				}
				changed = true
			}
		}
		if changed {
			s.data.Timers.sort()
		}
		p.returnFromAway(u, parent, now)
		if cmd == "return-only" {
			return
		}
	}
	days := s.data.Activity.Days[u]
	if days == nil || mode == "" {
		return
	}
	key := now.UTC().Format(time.DateOnly)
	row, exists := days[key]
	if !exists {
		for date := range days {
			if date < now.UTC().AddDate(0, 0, -365).Format(time.DateOnly) {
				delete(days, date)
			}
		}
	}
	if ordinary {
		row.Lines++
		if mode == "Offline" {
			row.Offline++
		}
	} else if cmd != "" {
		if row.Commands == nil {
			row.Commands = map[string]int{}
		}
		row.Commands[cmd]++
	}
	days[key] = row
}
func (p *ChatPeople) Tracked(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	u := "uid_" + id
	return p.session.data.Timers.Incoming[u] || p.session.data.Activity.Days[u] != nil || p.session.away.entries[u] != nil
}
func (p *ChatPeople) Expand(id, line string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out, _ := p.session.data.Shortcuts.expand("uid_"+id, line)
	return out
}
func (p *ChatPeople) Format(id, name, text string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	pref := p.session.data.People["uid_"+id]
	if pref.Silent && (strings.HasPrefix(text, "Usage") || strings.HasPrefix(text, "No fresh data")) {
		return ""
	}
	out, _ := pref.format(text, "")
	if pref.Compact && len([]rune(out)) > 220 && name != "commands" {
		out = string([]rune(out)[:219]) + "…"
	}
	return out
}
func (p *ChatPeople) Allowed(ctx context.Context, a, b, name string, opt bool) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := &p.session
	u, v := "uid_"+a, "uid_"+b
	now := time.Now().UTC()
	p.defaults(u, now)
	if v != u {
		p.defaults(v, now)
	}
	switch name {
	case "optin", "optout", "forgetme", "block", "unblock", "privacy", "commands", "unlinklastfm", "unset":
		return a == b, nil
	}
	if p.choices[u] == nil || p.choices[u][name] || p.choices[v][name] {
		return false, nil
	}
	if !p.enabled(name) {
		return false, nil
	}
	if spec, ok := command.Lookup(name); ok && spec.Category == "Music" {
		return true, nil
	}
	if name == "status" {
		return s.data.Prefs.allowed(v, u, "afk"), nil
	}
	if !opt {
		return a == b, nil
	}
	switch name {
	case "nextchat", "reminduser":
		if a == b {
			return s.data.Prefs.allowed(u, u, "reminders"), nil
		}
		return s.data.accepts(v, u), nil
	case "gpt", "ask", "explain", "rewrite", "factcheck", "catchup", "summarize":
		return a == b && s.minds[u] != nil, nil
	case "profile", "joindate", "bio", "titlebadge", "profilecolor", "achievements", "progress":
		_, ok := s.data.Social.Profiles[u]
		return ok && (a == b || name == "profile" && s.data.Social.Profiles[v].Shared && !s.data.Social.blocked(u, v, socialProfiles)), nil
	case "cookie", "cookies", "cookiestats", "gifters":
		return s.data.Social.Cookies[u] && s.data.Social.Cookies[v] && !s.data.Social.blocked(u, v, socialCookies), nil
	case "linecount", "topchatters", "offlinerscore", "offliners", "streak", "activity", "wrapped", "myrank", "commandstats":
		x := s.data.Activity
		return x.Days[u] != nil && x.visible(u, v) && (a == b || x.Listed[u] && x.Listed[v]), nil
	}
	return false, nil
}

func (p *ChatPeople) Handle(ctx context.Context, r command.Request) (string, error) {
	n := r.Command.Name
	u := "uid_" + r.UserID
	if !chatKey.MatchString(u) || !strings.Contains(" "+PeopleNames+" ", " "+n+" ") {
		return "", command.ErrDisabled
	}
	s := &p.session
	if n == "catchup" {
		check, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if _, err := s.history.Refresh(check, Channel); err != nil {
			return "No fresh stream history.", nil
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if _, ok := p.labels[u]; !ok && len(p.labels) >= 4096 {
		return "Session is full.", nil
	}
	if chatLogin.MatchString(r.Login) {
		p.labels[u] = r.Login
	} else if p.labels[u] == "" {
		p.labels[u] = "viewer"
	}
	now := time.Now().UTC()
	p.defaults(u, now)
	if r.SubjectID != "" && r.SubjectID != r.UserID && len(r.Args) > 0 {
		v := "uid_" + r.SubjectID
		p.defaults(v, now)
		if len(p.labels) < 4096 && strings.HasPrefix(r.Args[0], "@") {
			label := strings.ToLower(strings.TrimPrefix(r.Args[0], "@"))
			if chatLogin.MatchString(label) {
				p.labels[v] = label
			}
		}
	}
	out := p.execute(u, r, now)
	switch n {
	case "optout", "optin", "block", "unblock", "forgetme":
		if p.saveLedger() != nil {
			return "Change applied in memory only. Storage error, please retry.", nil
		}
	}
	out = renderKey.ReplaceAllStringFunc(out, func(k string) string {
		if v := p.labels[k]; v != "" {
			return v
		}
		return "viewer"
	})
	return strings.NewReplacer("test profiles", "participants", "test profile", "participant", "Local •", "Recorded •", "local activity", "session activity", "Local streak", "Session streak").Replace(out), nil
}
func (p *ChatPeople) execute(u string, r command.Request, now time.Time) string {
	s := &p.session
	d := &s.data
	n := r.Command.Name
	args := append([]string(nil), r.Args...)
	v := u
	if r.SubjectID != "" {
		v = "uid_" + r.SubjectID
	}
	if r.PeerID != "" {
		v = "uid_" + r.PeerID
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "@") && (n == "block" || n == "unblock" || n == "status" || n == "profile" || n == "cookie" || n == "cookies" || n == "linecount" || n == "offlinerscore") {
		args[0] = "@" + v
	}
	first := ""
	if len(args) > 0 {
		first = args[0]
	}
	local := d.People[u].local(now)
	if strings.Contains(" "+TimerNames+" ", " "+n+" ") {
		return p.timer(u, v, r, args, local)
	}
	switch n {
	case "optin", "optout", "block", "unblock":
		if len(args) == 0 {
			return "Choose ai, profile, sharing, cookies, stats, leaderboard or afk."
		}
		group := strings.ToLower(args[len(args)-1])
		if n == "optin" || n == "optout" {
			if out, handled := p.choose(u, n, group, now); handled {
				return out
			}
		}
		if group == "incoming" && (n == "optin" || n == "optout") {
			if n == "optout" {
				delete(d.Timers.Incoming, u)
				for i := len(d.Timers.Pending) - 1; i >= 0; i-- {
					x := d.Timers.Pending[i]
					if x.User == u && x.Sender != "" {
						d.Timers.Pending = append(d.Timers.Pending[:i], d.Timers.Pending[i+1:]...)
					}
				}
				return "Incoming reminders disabled."
			}
			if !d.Prefs.allowed(u, u, "reminders") {
				return "Use -optin reminders first."
			}
			if d.Timers.Incoming == nil {
				d.Timers.Incoming = map[string]bool{}
			}
			d.Timers.Incoming[u] = true
			return "Incoming public reminders enabled until restart."
		}
		if n == "optout" && preferenceFeature(group)&prefReminders != 0 {
			p.clearTimers(u)
		}
		if group == "ai" && (n == "optin" || n == "optout") {
			if n == "optout" {
				delete(s.minds, u)
				return "Assistant off. Session topics cleared."
			}
			if s.minds[u] == nil {
				s.minds[u] = new(mind)
			}
			return "Local assistant enabled. Try -ask YRG."
		}
		if n == "optout" && group == "all" {
			delete(s.minds, u)
		}
		if n == "optout" && (group == "all" || group == "afk") {
			s.away.clear(u)
		}
		if reply, ok := d.Activity.preference(u, n, args); ok {
			return reply
		}
		if reply, ok := d.Social.preference(u, n, args, now); ok {
			return reply
		}
		return d.Prefs.command(u, n, args)
	case "forgetme":
		p.clearAway(u, now)
		cookieErr := p.clearCookies(u, true)
		p.clearTimers(u)
		d.Activity.forget(u)
		d.Social.forget(u)
		d.Shortcuts.forget(u)
		delete(d.People, u)
		delete(s.minds, u)
		delete(s.assistantUsage, u)
		s.away.clear(u)
		delete(s.away.quietUntil, u)
		for k := range d.Prefs.Denied {
			if k.target == u {
				delete(d.Prefs.Denied, k)
			}
		}
		delete(p.labels, u)
		p.choices[u] = map[string]bool{}
		for _, spec := range command.Specs() {
			if p.enabled(spec.Name) {
				p.choices[u][spec.Name] = true
			}
		}
		if cookieErr != nil {
			return "Session cleared. Cookie deletion failed. Retry -forgetme."
		}
		return "Your counters, cookie balance and session data were cleared. Commands stay off until -optin all. Twitch chat history is separate."
	case "mydata":
		return "Profiles and activity are public by default. Use -optout all to disable features or -forgetme to erase your session and cookie counts. Daily totals, command preferences and blocks can survive restarts."
	case "timezone", "compact", "language", "silent", "unping":
		return d.settings(u, n, first)
	case "status":
		return s.away.Status(u, v, now, d.Prefs.allowed(v, u, "afk"))
	case "back":
		out := s.away.Back(u, now)
		p.clearAway(u, now)
		return out
	case "quiet":
		p.pruneReturns(u, now)
		return strings.ReplaceAll(s.away.Quiet(u, first, now), "-quiet", "-mute")
	case "resume":
		return s.away.Resume(u, now)
	case "afk", "gn", "brb", "rafk", "awayuntil":
		if !d.Prefs.allowed(u, u, "afk") {
			return "Use -optin afk first."
		}
		if n == "awayuntil" {
			old := s.away.entries[u]
			out := s.away.Until(u, first, strings.Join(args[1:], " "), local)
			if s.away.entries[u] != nil && old != s.away.entries[u] {
				p.startAway(u, r.ID, now)
			}
			return out
		}
		return p.setAway(u, n, first, r.ID, now)
	case "alias", "aliases", "unalias":
		if n == "alias" && len(args) > 1 {
			spec, ok := command.Lookup(strings.TrimPrefix(args[1], Prefix))
			if !ok || !p.enabled(spec.Name) {
				return "Choose a live read-only command."
			}
		}
		return d.Shortcuts.command(u, n, args)
	case "profile", "bio", "clearbio", "joindate", "profilecolor", "cookie", "cookies", "cookiestats", "gifters", "cookiejar":
		if n == "profile" && !d.Social.Profiles[v].Shared {
			return "Use -optin sharing before showing a public profile."
		}
		if n == "cookie" || n == "cookies" || n == "cookiestats" {
			return p.fortune(u, v, n, len(args) > 0, now)
		}
		return d.Social.command(u, n, args, now)
	case "titlebadge":
		return d.badge(u, first, now)
	case "achievements", "progress", "milestones":
		return d.awards(u, n, args, now)
	case "linecount", "topchatters", "offlinerscore", "offliners", "streak", "activity", "wrapped", "myrank", "commandstats":
		return d.Activity.lookup(u, n, args, now)
	case "gpt", "ask", "explain", "rewrite", "factcheck", "catchup", "summarize":
		return s.assist(u, n, strings.Join(args, " "), now)
	}
	return fmt.Sprintf("Check -help %s.", n)
}
