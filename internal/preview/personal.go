package preview

import (
	"errors"
	"fmt"
	"github.com/night5037/e/internal/weather"
	"strings"
	"time"
)

type personal struct {
	Zone, Clock, Language   string
	Unping, Compact, Silent bool
}

func (p personal) local(now time.Time) time.Time {
	if p.Zone != "" {
		if loc, err := time.LoadLocation(p.Zone); err == nil {
			return now.In(loc)
		}
	}
	return now
}

func (d *channelData) settings(user, name, value string) string {
	p := d.People[user]
	switch name {
	case "timezone":
		value = weather.ZoneName(value)
		if strings.EqualFold(value, "auto") {
			value = ""
		} else if _, err := time.LoadLocation(value); err != nil || len(value) > 80 || value == "Local" {
			return "Try ET, Pacific, New York, an IANA zone such as Europe/London, or auto."
		}
		p.Zone = value
	case "clockformat":
		if value != "12h" && value != "24h" {
			return "Choose 12h or 24h."
		}
		p.Clock = value
	case "language":
		value = strings.ToLower(value)
		if value != "en" && value != "es" {
			return "Available languages: en, es."
		}
		p.Language = value
	case "unping":
		p.Unping = value == "on"
	case "compact":
		p.Compact = value == "on"
	case "silent":
		p.Silent = value == "on"
	default:
		return "Unknown preference."
	}
	if d.People == nil {
		d.People = make(map[string]personal)
	}
	d.People[user] = p
	if value == "" {
		value = "auto"
	}
	if p.Language == "es" {
		return "Preferencia guardada · " + name + " " + value
	}
	return "Saved " + name + " " + value + "."
}

func (p personal) format(reply, diag string) (string, string) {
	if p.Silent && (strings.HasPrefix(diag, "Usage:") || strings.HasSuffix(diag, "is switched off.")) {
		diag = ""
	}
	if p.Unping {
		reply = strings.ReplaceAll(reply, "@", "")
	}
	if p.Compact && (strings.HasPrefix(reply, "?") || strings.HasPrefix(reply, "Pong!")) {
		reply, _, _ = strings.Cut(reply, " · Cooldown")
		reply = strings.TrimSuffix(reply, " Local preview only.")
	}
	if p.Language == "es" && (strings.HasPrefix(reply, "Pong!") || strings.HasPrefix(reply, "Reminder") || strings.HasPrefix(reply, "Dashboard commands") || reply == "No pending reminders." || reply == "No shared away status." || reply == "Alerts resumed.") {
		reply = strings.NewReplacer("Local preview only.", "Solo vista previa local.", "No pending reminders.", "No hay recordatorios pendientes.", "No shared away status.", "No hay estado compartido.", "Reminder #", "Recordatorio #", "Reminders ", "Recordatorios ", " set for ", " programado para ", " canceled.", " cancelado.", "Alerts resumed.", "Avisos reanudados.", "Welcome back, ", "De vuelta, ", "Dashboard commands", "Comandos del panel").Replace(reply)
	}
	return reply, diag
}

func privacyInfo(name string) string {
	switch name {
	case "mydata":
		return "Open Profile data and choose Export to download the selected test profile."
	case "forgetme":
		return "Open Profile data and confirm Delete for the selected test profile. Backups are separate."
	default:
		return "Use ?block @guest all, ?optout incoming or ?optout all. See ?mydata and ?forgetme. Both test profiles share this screen."
	}
}

func (s *Session) Export(user string) (any, error) {
	if !validUser(user) {
		return nil, errors.New("unknown test profile")
	}
	d := &s.data
	var timers []localReminder
	for _, r := range d.Timers.Pending {
		if r.User == user {
			timers = append(timers, r)
		}
	}
	blocked := map[string][]string{}
	for k, mask := range d.Prefs.Denied {
		if k.target != user {
			continue
		}
		for feature, flag := range map[string]featureMask{"afk": prefAFK, "reminders": prefReminders} {
			if mask&flag != 0 {
				blocked[k.actor] = append(blocked[k.actor], feature)
			}
		}
	}
	return map[string]any{"profile": user, "preferences": d.People[user], "denied": blocked, "reminders": timers, "incoming": d.Timers.Incoming[user], "pausedUntil": d.Timers.Hold[user], "unconfirmed": d.Pending[user].Messages, "shortcuts": d.Shortcuts.export(user), "community": d.Social.export(user), "ideas": d.Ideas.export(user), "alerts": d.Alerts.export(user), "listed": d.Activity.Listed[user], "stats": d.Activity.Days[user]}, nil
}

func (s *Session) Forget(user, confirmation string) error {
	if !validUser(user) || confirmation != "DELETE "+user {
		return errors.New("confirmation mismatch")
	}
	err := s.update(func(d *channelData) {
		delete(d.People, user)
		d.Shortcuts.forget(user)
		d.Social.forget(user)
		d.validateBadges(time.Now())
		d.Activity.forget(user)
		d.Ideas.forget(user)
		d.Alerts.forget(user)
		for id := range d.Alerts.Enabled {
			d.Alerts.check(d, id, time.Now())
		}
		for k := range d.Prefs.Denied {
			if k.target == user {
				delete(d.Prefs.Denied, k)
			}
		}
		d.Timers.clear(user)
		delete(d.Pending, user)
		for target, b := range d.Pending {
			for i := len(b.Senders) - 1; i >= 0; i-- {
				if b.Senders[i] == user && i < len(b.Messages) {
					b.Messages = append(b.Messages[:i], b.Messages[i+1:]...)
					b.Senders = append(b.Senders[:i], b.Senders[i+1:]...)
				}
			}
			if len(b.Messages) == 0 {
				delete(d.Pending, target)
			} else {
				d.Pending[target] = b
			}
		}
	})
	if err != nil {
		return fmt.Errorf("cannot remove test profile: %w", err)
	}
	s.music.Unlink(user)
	delete(s.minds, user)
	delete(s.assistantUsage, user)
	s.away.clear(user)
	delete(s.away.quietUntil, user)
	for _, e := range s.away.entries {
		delete(e.notified, user)
	}
	delete(s.recent, user)
	for target, items := range s.recent {
		keep := items[:0]
		for _, r := range items {
			if r.Sender != user {
				keep = append(keep, r)
			}
		}
		s.recent[target] = keep
	}
	return nil
}

func (s *Session) Language(user string) string { return s.data.People[user].Language }
func (s *Session) Silent(user string) bool     { return s.data.People[user].Silent }
