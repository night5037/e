package preview

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/night5037/e/internal/yrg"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/night5037/e/internal/anime"
	"github.com/night5037/e/internal/bttv"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/api"
	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/ffz"
	"github.com/night5037/e/internal/gameinfo"
	"github.com/night5037/e/internal/history"
	"github.com/night5037/e/internal/jaylen"
	"github.com/night5037/e/internal/lastfm"
	"github.com/night5037/e/internal/lurkology"
	"github.com/night5037/e/internal/nba"
	"github.com/night5037/e/internal/play"
	"github.com/night5037/e/internal/potat"
	"github.com/night5037/e/internal/quiz"
	"github.com/night5037/e/internal/screen"
	"github.com/night5037/e/internal/seventv"
	"github.com/night5037/e/internal/translation"
	"github.com/night5037/e/internal/utility"
	"github.com/night5037/e/internal/weather"
	"github.com/night5037/e/internal/words"
)

const ChannelVersion = 5

// Session is a synthetic two-chatter channel, serialized by the desktop app.
// Durable state is isolated from transient away and snooze data.
type Session struct {
	archive        yrg.Rotation
	assistantUsage map[string][]time.Time
	minds          map[string]*mind
	polls          pollState
	desktopPolls   bool
	table          play.State
	quiz           quiz.State
	translator     *translation.Client
	words          *words.Client
	screen         *screen.Client
	anime          *anime.Client
	games          *gameinfo.Client
	conditions     *weather.Client
	basketball     *nba.Client
	music          *lastfm.Client
	franker        *ffz.Client
	better         *bttv.Client
	seven          *seventv.Client
	history        *history.Client
	potat          *potat.Client
	events         *jaylen.Client
	analytics      *lurkology.Client
	path           string
	away           awayState
	data           channelData
	recent         map[string][]localReminder
}

type channelData struct {
	Ideas     ideaState
	Alerts    celebrations
	Activity  activityState
	People    map[string]personal
	Shortcuts shortcutState
	Social    socialState
	Controls  Studio
	Version   int
	Timers    timerState
	Prefs     preferences
	Pending   map[string]Batch
}
type Batch struct {
	ID       string
	Messages []string
	Issued   time.Time
	Senders  []string `json:",omitempty"`
}

func OpenSession(path string) (*Session, error) {
	s := &Session{translator: translation.New(), words: words.New(), screen: screen.New(), anime: anime.New(), games: gameinfo.New(), conditions: weather.New(), basketball: nba.New(), music: lastfm.New(), franker: ffz.New(), better: bttv.New(), seven: seventv.New(), history: history.New(), potat: potat.New(), events: jaylen.New(), analytics: lurkology.New(), path: path, data: channelData{Version: 1}}
	if path == "" {
		return s, nil
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s.data = channelData{}
	const limit = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(raw) > limit || json.Unmarshal(raw, &s.data) != nil || (s.data.Version < 1 || s.data.Version > ChannelVersion) {
		return nil, errors.New("invalid local test channel")
	}
	for _, shortcuts := range s.data.Shortcuts {
		for key, target := range shortcuts {
			if strings.HasPrefix(target, "~") || strings.HasPrefix(target, "-") {
				shortcuts[key] = Prefix + target[1:]
			}
		}
	}
	return s, nil
}

// Do not expose a change or confirm a timer until the write succeeds.
func (s *Session) update(change func(*channelData)) error {
	raw, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	var next channelData
	if err = json.Unmarshal(raw, &next); err != nil {
		return err
	}
	change(&next)
	// Prevent old builds from ignoring consent, calendar or pause data.
	if len(next.Timers.Hold) > 0 || len(next.Timers.Incoming) > 0 || slices.ContainsFunc(next.Timers.Pending, func(r localReminder) bool { return r.Sender != "" || len(r.Future) > 0 }) {
		next.Version = max(next.Version, 2)
	}
	if len(next.People)+len(next.Shortcuts)+len(next.Social.Profiles)+len(next.Social.Cookies)+len(next.Social.Blocks)+len(next.Social.Gifts)+len(next.Controls.Custom)+len(next.Controls.Disabled) > 0 || next.Controls.Online {
		next.Version = max(next.Version, 3)
	}
	if next.Ideas.Last > 0 || len(next.Social.Profiles)+len(next.Activity.Days)+len(next.Activity.Blocks) > 0 {
		next.Version = ChannelVersion
	}
	after, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if string(raw) == string(after) {
		return nil
	}
	if s.path != "" {
		if err = config.WriteLocal(s.path, next); err != nil {
			return err
		}
	}
	s.data = next
	return nil
}
func validUser(user string) bool { return user == "you" || user == "guest" }

func (s *Session) dispatch(ctx context.Context, user, line string, ping, commands bool, now time.Time) (string, string) {
	if !validUser(user) || ctx.Err() != nil {
		return "", ""
	}
	if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, Prefix) && len(line) <= 2048 && utf8.ValidString(line) && strings.IndexFunc(line, unicode.IsControl) < 0 {
		if slices.ContainsFunc(s.data.Timers.Pending, func(r localReminder) bool { return r.User == user && r.OnChat }) {
			if err := s.update(func(d *channelData) {
				d.prune()
				for i, r := range d.Timers.Pending {
					if r.User == user && r.OnChat {
						d.Timers.Pending[i].OnChat = false
						d.Timers.Pending[i].At = now
					}
				}
				d.Timers.sort()
			}); err != nil {
				return "", "Could not save next-chat delivery."
			}
		}
		s.count(user, "", now)
		if response := s.mention(user, trimmed, now); response != "" {
			return response, ""
		}
		return s.away.chat(user, line, now, func(target string) bool { return s.data.Prefs.allowed(target, user, "afk") }), ""
	}
	r, err := command.Parse(command.Input{UserID: user, Text: line})
	if err != nil {
		return Try(ctx, line, ping, commands)
	}
	spec := r.Command
	name := spec.Name
	impl, ok := command.Implementation(name)
	if !ok {
		return Try(ctx, line, ping, commands)
	}
	shared := spec.Access == api.OptIn && (name == "reminduser" || name == "nextchat")
	social := spec.Access == api.OptIn && (spec.Category == api.CategoryAI || spec.Category == api.CategoryCookies || spec.Category == api.CategoryProfiles || spec.Category == api.CategoryStats || spec.Category == api.CategoryMusic || spec.Category == api.CategoryAchievements)
	ownerPoll := s.desktopPolls && user == "you" && spec.Access == api.Owner && spec.Category == api.CategoryPolls
	if !ownerPoll && spec.Access != api.Anyone && spec.Access != api.Self && !shared && !social || !s.data.Controls.available(spec) {
		return "", "Unavailable in this preview."
	}
	if name == "ping" && !ping || name == "commands" && !commands {
		return "", "?" + name + " is switched off."
	}
	allowed := func(feature string) bool { return s.data.Prefs.allowed(user, user, feature) }
	if spec.Category == api.CategoryStatus && name != "resume" && name != "quiet" && name != "back" && !allowed("afk") {
		return "", "Use ?optin afk to enable away statuses."
	}
	if spec.Category == api.CategoryReminders && !allowed("reminders") {
		return "", "Use ?optin reminders to enable timers."
	}
	reply, diag := impl.Execute(api.Context{
		ServiceInfo: func() string {
			if name == "botstatus" {
				return "Desktop simulator responding • " + s.data.Controls.mode() + " mode • Twitch chat disabled."
			}
			return "RageGPT release notes and known limitations • https://github.com/night5037/e/blob/main/CHANGELOG.md"
		},
		Assistant: func() string { return s.assist(user, name, strings.Join(r.Args, " "), now) },
		Archive: func() string {
			if name == "thisday" && len(r.Args) == 0 {
				return s.archive.Browse(name, now.Format("01-02"))
			}
			return s.archive.Browse(name, strings.Join(r.Args, " "))
		},
		Ideas: func() string {
			if name == "noticeboard" {
				return s.data.Ideas.command(user, name, r.Args, now)
			}
			reply, diag := s.commitAction(func(d *channelData) string { return d.Ideas.command(user, name, r.Args, now) })
			if diag != "" {
				return diag
			}
			return reply
		},
		Awards:  func() string { return s.data.awards(user, name, r.Args, now) },
		Polls:   func() string { return s.polls.command(user, name, r.Args, now) },
		Games:   func() string { return s.table.Command(user, name, r.Args, now) },
		Quiz:    func() string { return s.quiz.Command(user, name, r.Args, now) },
		Utility: func() string { return utility.Lookup(name, r.Args) },
		Language: func() string {
			if name == "translate" {
				return s.translator.Lookup(name, r.Args, now)
			}
			return s.words.Lookup(name, r.Args, now)
		},
		Screen:   func() string { return s.screen.Lookup(name, r.Args, now) },
		Anime:    func() string { return s.anime.Lookup(name, r.Args, now) },
		GameInfo: func() string { return s.games.Lookup(name, r.Args, now) },
		Weather:  func() string { return s.conditions.Lookup(name, r.Args, now) },
		NBA:      func() string { return s.basketball.Lookup(name, r.Args, now) },
		Music: func() string {
			mask := prefAFK | prefReminders
			d := s.data.Prefs.Denied
			return s.music.Lookup(user, name, r.Args, now, d[preferenceKey{"guest", "you"}] == mask || d[preferenceKey{"you", "guest"}] == mask)
		},
		CatalogEmotes: func() string { return s.catalogEmotes(name, r.Args, now) },
		TwitchEmotes:  func() string { return s.twitchEmotes(r.Args, now) },
		Franker:       func() string { return s.franker.Lookup(name, r.Args, now) },
		BetterTV:      func() string { return s.better.Lookup(name, r.Args, now) },
		SevenTV:       func() string { return s.seven.Lookup(name, r.Args, now) },
		Stats:         func() string { return s.data.Activity.lookup(user, name, r.Args, now) },
		History:       func() string { return s.history.Lookup(name, r.Args, now) },
		Emote:         func() string { return s.catalogEmotes(name, r.Args, now) },
		Events:        func() string { return s.events.Lookup(name, r.Args, now) },
		Aggregate:     func() string { return s.analytics.Lookup(name, r.Args, now) },
		Settings: func() (string, string) {
			return s.commitAction(func(d *channelData) string { return d.settings(user, name, r.Args[0]) })
		},
		Privacy: func() (string, string) { return privacyInfo(name), "" },
		Twitch:  func() (string, string) { return s.twitch(user, name, r.Args, now), "" },
		Social: func() (string, string) {
			if name == "titlebadge" {
				return s.commitAction(func(d *channelData) string { return d.badge(user, r.Args[0], now) })
			}
			if name == "profile" {
				d := s.data.withCurrentBadges(now)
				return d.Social.command(user, name, r.Args, now), ""
			}
			if name == "cookie" || name == "bio" || name == "clearbio" || name == "profilecolor" {
				return s.commitAction(func(d *channelData) string { return d.Social.command(user, name, r.Args, now) })
			}
			return s.data.Social.command(user, name, r.Args, now), ""
		},
		Shortcut: func() (string, string) {
			if name == "aliases" {
				return s.data.Shortcuts.command(user, name, r.Args), ""
			}
			return s.commitAction(func(d *channelData) string { return d.Shortcuts.command(user, name, r.Args) })
		},
		User: user, Args: r.Args, Now: now, Away: &s.away,
		CanView: func(target string) bool { return validUser(target) && s.data.Prefs.allowed(target, user, "afk") },
		Help:    func() string { return describe(r, false) },
		Timer: func(write bool) (string, string) {
			if !write {
				if name == "reminders" {
					return s.data.Timers.list(user, r.Args, s.data.People[user], now), ""
				}
				return s.data.Timers.command(user, name, r.Args, now), ""
			}
			if name == "snooze" {
				return s.snooze(user, r.Args, now)
			}
			return s.commitAction(func(d *channelData) string {
				if shared {
					return d.shared(user, name, r.Args, now)
				}
				return d.Timers.command(user, name, r.Args, now)
			})
		},
		Preference: func() (string, string) {
			if (name == "optin" || name == "optout") && strings.EqualFold(r.Args[0], "ai") {
				if name == "optout" {
					delete(s.minds, user)
					return "Assistant off. Session topics cleared.", ""
				}
				if s.minds == nil {
					s.minds = map[string]*mind{}
				}
				if s.minds[user] == nil {
					s.minds[user] = new(mind)
				}
				return "Assistant on for this session. Only reviewed topic keys are remembered. Use ?optout ai to clear.", ""
			}
			if (name == "block" || name == "unblock") && !validUser(strings.ToLower(strings.TrimPrefix(r.Args[0], "@"))) {
				return "", "Choose @you or @guest in this test channel."
			}
			reply, diag := s.commitAction(func(d *channelData) string {
				defer d.validateBadges(now)
				if name == "optout" {
					defer func() {
						for id := range d.Alerts.Enabled {
							d.Alerts.check(d, id, now)
						}
					}()
				}
				if answer, handled := d.Activity.preference(user, name, r.Args); handled {
					return answer
				}
				if answer, handled := d.Social.preference(user, name, r.Args, now); handled {
					return answer
				}
				if (name == "optin" || name == "optout") && strings.EqualFold(r.Args[0], "incoming") {
					if name == "optin" {
						if !d.Prefs.allowed(user, user, "reminders") {
							return "Use ?optin reminders first."
						}
						if d.Timers.Incoming == nil {
							d.Timers.Incoming = make(map[string]bool)
						}
						d.Timers.Incoming[user] = true
						return "Incoming reminders enabled."
					}
					delete(d.Timers.Incoming, user)
					d.prune()
					return "Incoming reminders disabled."
				}
				answer := d.Prefs.command(user, name, r.Args)
				if !d.Prefs.allowed(user, user, "reminders") {
					d.Timers.clear(user)
					delete(d.Pending, user)
				}
				d.prune()
				return answer
			})
			if diag == "" {
				for target, items := range s.recent {
					s.recent[target] = slices.DeleteFunc(items, func(r localReminder) bool {
						return !s.data.Prefs.allowed(target, target, "reminders") || r.Sender != "" && !s.data.accepts(target, r.Sender)
					})
				}
			}
			if diag == "" && name == "optout" && strings.EqualFold(r.Args[0], "all") {
				s.music.Unlink(user)
				delete(s.minds, user)
			}
			if diag == "" && !allowed("afk") {
				s.away.clear(user)
			}
			return reply, diag
		},
	})
	if diag == "" && reply != "" && spec.Category != api.CategoryStats && spec.Category != api.CategoryPrivacy {
		s.count(user, name, now)
	}
	return reply, diag
}

func (s *Session) commitAction(action func(*channelData) string) (string, string) {
	var reply string
	if err := s.update(func(d *channelData) { reply = action(d) }); err != nil {
		return "", "Could not save local test data. No changes applied."
	}
	return reply, ""
}

// Retry a batch with the same receipt until the browser confirms rendering.
func (s *Session) Notices(user, ack string, now time.Time) (Batch, error) {
	if !validUser(user) || !s.data.Prefs.allowed(user, user, "reminders") {
		return Batch{}, nil
	}
	prev := s.data.Pending[user]
	if s.data.Timers.Hold[user].After(now) {
		if prev.ID != "" && prev.ID == ack {
			return Batch{}, s.update(func(d *channelData) { delete(d.Pending, user) })
		}
		return Batch{}, nil
	}
	if prev.ID != "" && prev.ID != ack {
		return prev, nil
	}
	if prev.ID == "" {
		ready := false
		for _, timer := range s.data.Timers.Pending {
			if timer.User == user && !timer.OnChat && !timer.At.After(now) {
				ready = true
				break
			}
		}
		if !ready {
			return Batch{}, nil
		}
	}
	var next Batch
	var claimed []localReminder
	err := s.update(func(d *channelData) {
		delete(d.Pending, user)
		d.prune()
		claimed = d.Timers.claim(user, now)
		if len(claimed) > 0 {
			next = Batch{ID: rand.Text(), Issued: now}
			for _, r := range claimed {
				next.Messages = append(next.Messages, r.message())
				next.Senders = append(next.Senders, r.Sender)
			}
			if d.Pending == nil {
				d.Pending = make(map[string]Batch)
			}
			d.Pending[user] = next
		}
	})
	if err != nil {
		return Batch{}, err
	}
	if len(claimed) > 0 {
		if s.recent == nil {
			s.recent = make(map[string][]localReminder)
		}
		for i := range claimed {
			claimed[i].At = now
			claimed[i].Future = nil
		}
		s.recent[user] = claimed
	}
	return next, nil
}

// SaveSnapshot writes only durable channel data. The caller holds the session lock.
func (s *Session) SaveSnapshot(path string) error {
	return config.WriteLocal(path, s.data)
}

// QueueStats contains no chat data, user identifiers or delivery receipts.
type QueueStats struct {
	Scheduled, Due, Overdue, Unconfirmed, SlowReceipts int
	OldestDueSeconds                                   int64
}

// Stats observes the queue without claiming or delivering any reminders.
func (s *Session) Stats(now time.Time) QueueStats {
	var q QueueStats
	for _, r := range s.data.Timers.Pending {
		if r.OnChat || s.data.Timers.Hold[r.User].After(now) {
			q.Scheduled++
			continue
		}
		age := now.Sub(r.At)
		if age < 0 {
			q.Scheduled++
			continue
		}
		q.Due++
		if age >= time.Minute {
			q.Overdue++
		}
		q.OldestDueSeconds = max(q.OldestDueSeconds, int64(age/time.Second))
	}
	for _, b := range s.data.Pending {
		q.Unconfirmed += len(b.Messages)
		if !b.Issued.IsZero() && now.Sub(b.Issued) >= time.Minute {
			q.SlowReceipts += len(b.Messages)
		}
	}
	return q
}

// Revoke queued and unacknowledged shared notices without discarding personal ones.
func (d *channelData) prune() {
	d.Timers.Pending = slices.DeleteFunc(d.Timers.Pending, func(r localReminder) bool { return r.Sender != "" && !d.accepts(r.User, r.Sender) })
	for user, b := range d.Pending {
		if len(b.Senders) == 0 {
			continue
		}
		if len(b.Senders) != len(b.Messages) {
			delete(d.Pending, user)
			continue
		}
		for i := len(b.Senders) - 1; i >= 0; i-- {
			if sender := b.Senders[i]; sender != "" && !d.accepts(user, sender) {
				b.Messages = slices.Delete(b.Messages, i, i+1)
				b.Senders = slices.Delete(b.Senders, i, i+1)
			}
		}
		if len(b.Messages) == 0 {
			delete(d.Pending, user)
		} else {
			d.Pending[user] = b
		}
	}
}

// Only the last delivered batch is snoozable. Avoid a durable history of notes.
func (s *Session) snooze(user string, args []string, now time.Time) (string, string) {
	id, _ := strconv.ParseInt(args[0], 10, 64)
	delay, ok := reminderDelay(args[1])
	for i, r := range s.recent[user] {
		if !ok || r.ID != id || now.Before(r.At) || now.Sub(r.At) > 10*time.Minute || r.Sender != "" && !s.data.accepts(user, r.Sender) {
			continue
		}
		r.At = now.Add(delay)
		last := s.data.Timers.Last
		reply, diag := s.commitAction(func(d *channelData) string { return d.Timers.add(r) })
		if s.data.Timers.Last != last {
			s.recent[user] = slices.Delete(s.recent[user], i, i+1)
		}
		return reply, diag
	}
	return "No matching recent reminder.", ""
}

func (s *Session) AnalyticsEnabled() bool {
	spec, ok := command.Lookup("peak")
	return ok && s.data.Controls.available(spec)
}

// The client has its own synchronization. A slow provider never blocks chat.
func (s *Session) RefreshAnalytics(ctx context.Context, period string) (time.Time, error) {
	data, err := s.analytics.Refresh(ctx, period)
	return data.Fetched, err
}

func (s *Session) MusicClient() *lastfm.Client {
	spec, _ := command.Lookup("linklastfm")
	if !s.data.Controls.available(spec) {
		return nil
	}
	return s.music
}
