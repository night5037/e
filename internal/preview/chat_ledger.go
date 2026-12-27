package preview

import (
	"encoding/json"
	"errors"
	"github.com/night5037/e/internal/config"
	"os"
	"time"
)

// Persist counts, opt-outs and blocks, never raw messages, notes, bios or logins.
type chatLedger struct {
	Activity   activityState
	Choices    map[string]map[string]bool
	Denied     preferences
	Blocks     map[preferenceKey]featureMask
	Private    map[string]bool
	NoIncoming map[string]bool
	NoCookies  map[string]bool
	NoAI       map[string]bool
}

func (p *ChatPeople) LoadLedger(path string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		p.ledgerPath = path
		return nil
	}
	if err != nil {
		return err
	}
	var x chatLedger
	if json.Unmarshal(b, &x) != nil || x.Choices == nil || len(x.Choices) > 16384 {
		return errors.New("invalid viewer data")
	}
	now := time.Now().UTC()
	d := &p.session.data
	for u, choices := range x.Choices {
		if !chatKey.MatchString(u) || choices == nil {
			return errors.New("invalid viewer data")
		}
		p.defaults(u, now)
		p.choices[u] = choices
		if x.Private[u] || choices["profile"] {
			d.Social.preference(u, "optout", []string{"sharing"}, now)
		}
		if x.NoIncoming[u] {
			delete(d.Timers.Incoming, u)
		}
		if x.NoCookies[u] {
			delete(d.Social.Cookies, u)
		}
		if x.NoAI[u] {
			delete(p.session.minds, u)
		}
	}
	d.Social.Blocks = x.Blocks
	d.Prefs = x.Denied
	d.Activity = x.Activity
	p.ledgerPath = path
	return nil
}
func (p *ChatPeople) SaveLedger() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.saveLedger()
}
func (p *ChatPeople) saveLedger() error {
	if p.ledgerPath == "" || p.choices == nil {
		return nil
	}
	d := &p.session.data
	x := chatLedger{Activity: d.Activity, Choices: p.choices, Denied: d.Prefs, Blocks: d.Social.Blocks, Private: map[string]bool{}, NoIncoming: map[string]bool{}, NoAI: map[string]bool{}, NoCookies: map[string]bool{}}
	cutoff := time.Now().UTC().AddDate(0, 0, -365).Format(time.DateOnly)
	for u := range p.choices {
		if !d.Social.Profiles[u].Shared {
			x.Private[u] = true
		}
		if !d.Timers.Incoming[u] {
			x.NoIncoming[u] = true
		}
		if !d.Social.Cookies[u] {
			x.NoCookies[u] = true
		}
		if p.session.minds[u] == nil {
			x.NoAI[u] = true
		}
		for date := range d.Activity.Days[u] {
			if date < cutoff {
				delete(d.Activity.Days[u], date)
			}
		}
	}
	return config.WriteLocal(p.ledgerPath, x)
}
