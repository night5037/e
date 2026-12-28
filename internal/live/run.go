// Package live connects a single authorized Twitch channel to a bounded command worker.
// Each channel owns its game state and its public data caches.
package live

import (
	"context"
	"errors"
	"fmt"
	"github.com/night5037/e/internal/aiworker"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/archive"
	"github.com/night5037/e/internal/eventsub"
	"github.com/night5037/e/internal/lastfm"
	"github.com/night5037/e/internal/policy"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/twitchauth"
	"github.com/night5037/e/internal/utility"
	"github.com/night5037/e/internal/yrg"
)

const BasicNames = "iceberg vaulted ping commands botstatus calculate convert lore dictionary pit throwback thisday era collabs source timeline loresearch loresubmit " + PublicNames

const Names = BasicNames + " " + StreamNames + " " + preview.LookupNames + " " + QuizNames + " " + BoardNames + " " + MusicNames + " " + preview.PeopleNames

func contains(list, name string) bool {
	return name != "" && !strings.Contains(name, " ") && strings.Contains(" "+list+" ", " "+name+" ")
}
func allowed(name string) bool { return contains(Names, name) }

func (c *Chat) handlers() map[string]command.Handler {
	if c.people == nil {
		c.people = preview.NewChatPeople(allowed)
	}
	handlers := map[string]command.Handler{}
	for list, h := range map[string]command.Handler{preview.PeopleNames: c.people.Handle, BasicNames: c.respond, StreamNames: c.streamAnswer, preview.LookupNames: preview.NewPublicLookup(c.login()), QuizNames: c.quiz.handler(), BoardNames: gameTable(false), MusicNames: c.musicHandler()} {
		for _, name := range strings.Fields(list) {
			handlers[name] = func(ctx context.Context, r command.Request) (string, error) {
				if r.Command.Name != name || ctx.Err() != nil {
					return "", command.ErrDisabled
				}
				out, err := h(ctx, r)
				if err == nil && name == "gpt" && out == yrg.Missing && len(r.Args) == 1 {
					out = aiworker.Default.Ask(ctx, r.Args[0])
				}
				if err == nil && (name == "forgetme" || name == "optout" && len(r.Args) == 1 && strings.EqualFold(r.Args[0], "all")) {
					if c.music.Unlink(r.UserID) != nil {
						out += " Last.fm deletion failed. Retry ?unlinkfm."
					}
				}
				c.people.Observe(r.UserID, false, name, c.cache.mode(), time.Now())
				out = command.DisplayDates(c.people.Format(r.UserID, name, out))
				out = strings.Join(strings.Fields(out), " ")
				if chars := []rune(out); len(chars) > 450 {
					out = string(chars[:449]) + "…"
				}
				return out, err
			}
		}
	}
	return handlers
}

func (c *Chat) respond(ctx context.Context, r command.Request) (string, error) {
	switch r.Command.Name {
	case "loresubmit":
		if len(r.Args) > 0 {
			if c.SubmitLore == nil {
				return "Chat submissions unavailable. " + archive.LoreFormReply, nil
			}
			return c.SubmitLore(r.Args[0]), nil
		}
		return archive.LoreFormReply, nil
	case "channel", "channelid", "schedule", "vods":
		login := c.login()
		if len(r.Args) > 0 {
			login = strings.ToLower(r.Args[0])
		}
		r.Args = []string{login}
		if login != preview.Channel && login != "ragegpt" {
			if auth := c.auth.Load(); auth != nil {
				if id, e := auth.ResolveLogin(ctx, login); e == nil {
					switch r.Command.Name {
					case "channelid":
						return login + " • " + id, nil
					case "schedule":
						return "https://www.twitch.tv/" + login + "/schedule", nil
					case "vods":
						return "https://www.twitch.tv/" + login + "/videos?filter=archives&sort=time", nil
					}
					return "https://www.twitch.tv/" + login, nil
				}
			}
			return "Could not verify that Twitch channel.", nil
		}

	case "era", "timeline", "collabs", "loresearch", "iceberg", "vaulted", "lore", "dictionary", "pit", "throwback", "thisday":
		return c.archive.Browse(r.Command.Name, strings.Join(r.Args, " ")), nil
	}
	return answer(ctx, r)
}
func answer(ctx context.Context, r command.Request) (string, error) {
	name := r.Command.Name
	if !allowed(name) || r.Command.Access != "Anyone" || r.Command.Mode != "Both" {
		return "", command.ErrDisabled
	}
	if strings.Contains(" "+PublicNames+" ", " "+name+" ") {
		return publicAnswer(ctx, r)
	}
	switch name {
	case "ping":
		return "Pong!", nil
	case "botstatus":
		return "RageGPT is connected to Twitch chat. Try ?commands.", nil
	case "commands":
		if len(r.Args) == 0 {
			return "All RageGPT commands → " + preview.CommandDirectory, nil
		}

		if s, ok := command.LiveLookup(strings.TrimPrefix(r.Args[0], "?")); ok {
			return guidance(s), nil
		}
		names := strings.Fields(Names)
		page, _ := strconv.Atoi(r.Args[0])
		pages := (len(names) + 19) / 20
		if page < 1 || page > pages {
			return fmt.Sprintf("Try ?commands 1 to %d or ?help ping.", pages), nil
		}
		return fmt.Sprintf("Twitch %d/%d • ?%s • ?commands %d", page, pages, strings.Join(names[(page-1)*20:min(page*20, len(names))], " ?"), page%pages+1), nil
	case "calculate", "convert":
		return utility.Lookup(name, r.Args), nil
	}
	q := strings.Join(r.Args, " ")
	if name == "thisday" && q == "" {
		q = time.Now().UTC().Format("01-02")
	}
	return yrg.Lookup(name, q), nil
}

type Chat struct {
	SubmitLore func(string) string
	music      *lastfm.Client
	quiz       liveQuiz
	archive    yrg.Rotation
	people     *preview.ChatPeople
	auth       atomic.Pointer[twitchauth.Session]
	cache      channelCache
	channel    string
	stats      eventsub.Stats
	worker     *policy.Worker
	readyAt    time.Time
	seen       atomic.Uint64
}
type Status struct {
	State                                       string
	Sent, Failed, Dropped, Received, Reconnects uint64
}

func New(channel string) (*Chat, error) {
	if channel != senderID && channel != preview.BroadcasterID {
		return nil, eventsub.ErrRejected
	}
	c := &Chat{channel: channel, readyAt: time.Now().Add(31 * time.Second)}
	router, err := command.NewLive(c.handlers())
	if err != nil {
		return nil, err
	}
	c.worker, err = policy.New(router, policy.Controls{NextDue: c.people.NextDue, OwnerID: channel, ChannelID: channel, Preferences: c.people, ResolveLogin: func(ctx context.Context, login string) (string, error) {
		if s := c.auth.Load(); s != nil {
			return s.ResolveLogin(ctx, login)
		}
		return "", command.ErrDisabled
	}, Snapshot: func(name, id string) policy.Snapshot {
		return policy.Snapshot{Mode: c.cache.mode(), ChannelID: c.channel, Generation: c.stats.Generation.Load(), Connected: c.stats.Ready.Load(), Enabled: allowed(name), Active: !time.Now().Before(c.readyAt), SingleChannel: true}
	}})
	return c, err
}
func (c *Chat) Status() Status {
	state := "Connecting"
	if c.stats.Ready.Load() {
		state = "Ready"
		if time.Now().Before(c.readyAt) {
			state = "Connected · warming up (about 30 seconds)"
		}
	} else if c.stats.Gaps.Load() > 0 {
		state = "Reconnecting"
	}
	return Status{State: state, Received: c.seen.Load(), Sent: c.worker.Sent.Load(), Failed: c.worker.Failed.Load(), Dropped: c.stats.Dropped.Load() + c.worker.Dropped.Load(), Reconnects: c.stats.Gaps.Load()}
}

type listenFunc func(context.Context, chan<- command.Input, *eventsub.Stats) error

func (c *Chat) Run(ctx context.Context, auth *twitchauth.Session) error {
	if auth == nil {
		return eventsub.ErrAuth
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	c.auth.Store(auth)
	defer c.auth.Store(nil)
	finished := make(chan struct{})
	go func() { defer close(finished); c.cache.watch(ctx, auth, c.channel) }()
	saved := make(chan struct{})
	go func() {
		defer close(saved)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				_ = c.people.SaveLedger()
				return
			case <-ticker.C:
				_ = c.people.SaveLedger()
			}
		}
	}()
	defer func() { stop(); <-saved }()
	defer func() { stop(); <-finished }()
	client := &http.Client{}
	var id, access string
	var expires time.Time
	return c.run(ctx, func(ctx context.Context, out chan<- command.Input, stats *eventsub.Stats) error {
		return eventsub.ListenObserved(ctx, auth, c.channel, nil, out, stats, nil, func(id, parent, text string, stamp time.Time) bool {
			if stamp.Before(c.readyAt) {
				return false
			}
			mode := c.cache.mode()
			c.people.Observe(id, true, "", mode, stamp, parent)
			return mode == "Offline" && c.MatchQuiz(text, stamp)
		})
	}, func(ctx context.Context, r policy.Reply) (policy.Receipt, error) {
		generation := c.stats.Generation.Load()
		if !time.Now().Before(expires) {
			cid, key, ttl, err := auth.ChatCredentials(ctx, senderID)
			if err != nil {
				return policy.Receipt{}, err
			}
			id, access, expires = cid, key, time.Now().Add(min(ttl, time.Minute))
		}
		if generation != c.stats.Generation.Load() || !c.stats.Ready.Load() || ctx.Err() != nil {
			return policy.Receipt{}, context.Canceled
		}
		return send(ctx, client, id, access, c.channel, r)
	})
}

func (c *Chat) run(parent context.Context, listen listenFunc, deliver policy.Sender) error {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	messages := make(chan command.Input, 32)
	work := make(chan command.Input, 32)
	stopped := make(chan struct{})
	go func() { defer close(stopped); cancel(listen(ctx, messages, &c.stats)) }()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		err := c.worker.Run(ctx, work, func(ctx context.Context, r policy.Reply) (policy.Receipt, error) {
			receipt, err := deliver(ctx, r)
			if errors.Is(err, ErrSendAuth) || errors.Is(err, twitchauth.ErrIdentity) || errors.Is(err, twitchauth.ErrLogin) {
				cancel(ErrSendAuth)
			}
			return receipt, err
		})
		cancel(err)
	}()
	for {
		select {
		case <-ctx.Done():
			<-stopped
			<-finished
			return context.Cause(ctx)
		case msg := <-messages:

			c.seen.Add(1)
			if msg.UserID == senderID || msg.Received.Before(c.readyAt) {
				continue
			}
			msg.Text = c.people.Expand(msg.UserID, msg.Text)
			if req, e := command.LiveParse(msg); e == nil {
				switch req.Command.Name {
				case "rafk", "back", "gn", "afk", "brb", "quiet", "forgetme", "optout", "unset":
				default:
					c.people.Observe(msg.UserID, true, "return-only", c.cache.mode(), msg.Received, msg.ID)
				}
			}
			msg.Text = c.guide(ctx, msg)
			select {
			// EventSub already has a bounded, nonblocking queue. Avoid a second drop point.
			case work <- msg:
			case <-ctx.Done():
				continue
			}
		}
	}
}
