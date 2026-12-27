package preview

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"

	"github.com/night5037/e/internal/config"
)

// A daily cookie renews 24 hours after opening or gifting it. Gifts are
// additional cookies and can be opened independently during the countdown.
type cookieWallet struct {
	Next                          time.Time
	Opened, Bonus, Sent, Received int64
	LastFortune                   int
}

var fortunes = []string{
	"The next clip you save will become an inside joke.",
	"Your best idea will arrive halfway through a snack.",
	"Somebody in offline chat remembers your first message.",
	"A long-awaited stream will start just as you get comfortable.",
	"Your next W will catch you off guard.",
	"An old friend will remember the exact same moment you do.",
	"You will laugh harder at the replay than the original.",
	"Your next good decision starts with a glass of water.",
	"The answer you changed was right the first time.",
	"A forgotten playlist has a song you need today.",
	"Save the screenshot. You will need the receipts.",
	"Good luck is hiding in an unread message.",
	"Your next teammate will understand the assignment.",
	"A quiet day will turn into a story worth telling.",
	"The best part of your week is still loading.",
	"A delay will give you time to notice something useful.",
	"An accidental detour will lead to your new favorite spot.",
	"Your next guess will make chat think you looked it up.",
	"Your timing will be better than your Wi-Fi.",
	"The thing you keep putting off will take five minutes.",
	"Your next outfit deserves a picture.",
	"The group chat is about to find its new favorite emote.",
	"You will hear an old joke at the perfect moment.",
	"One more try will make all that practice click.",
	"There is a comeback in your next round.",
	"A small favor will come back twice as big.",
	"Your next great plan starts with a terrible draft.",
	"A familiar face will surprise you in a good way.",
	"An ordinary Tuesday will get a whole lot more interesting.",
	"The clip you thought was lost will resurface.",
	"Your next message will make somebody's night.",
	"Today you have the rare gift of knowing when to log off.",
}

const walletLimit = 10000

// LoadCookies configures the single sender's private ledger. The ledger
// contains numeric account keys, counters and cooldowns, never message text.
func (p *ChatPeople) LoadCookies(path string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if path == "" {
		return errors.New("missing cookie ledger path")
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		p.cookiePath = path
		p.cookies = make(map[string]cookieWallet)
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	var data map[string]cookieWallet
	raw, err := io.ReadAll(io.LimitReader(f, 4<<20+1))
	if err != nil || len(raw) > 4<<20 || json.Unmarshal(raw, &data) != nil || data == nil || len(data) > walletLimit {
		return errors.New("cannot read cookie ledger")
	}
	for user, w := range data {
		if !chatKey.MatchString(user) || w.Opened < 0 || w.Sent < 0 || w.Received < 0 || w.Bonus < 0 || w.Bonus > w.Received {
			return errors.New("invalid cookie ledger")
		}
	}
	p.cookiePath = path
	p.cookies = data
	return nil
}

func (p *ChatPeople) saveCookies() error {
	if p.cookiePath == "" {
		return nil
	}
	return config.WriteLocal(p.cookiePath, p.cookies)
}
func (p *ChatPeople) clearCookies(u string, forget ...bool) error {
	old, ok := p.cookies[u]
	if !ok {
		return nil
	}
	// Toggling participation cannot mint extra daily gifts. A complete
	// erasure (?forgetme) also removes the stored renewal date.
	if len(forget) == 0 && old.Next.After(time.Now()) {
		p.cookies[u] = cookieWallet{Next: old.Next}
	} else {
		delete(p.cookies, u)
	}
	if err := p.saveCookies(); err != nil {
		p.cookies[u] = old
		return err
	}
	return nil
}

func (p *ChatPeople) fortune(u, v, name string, gift bool, now time.Time) string {
	social := &p.session.data.Social
	if !social.Cookies[u] || !social.Cookies[v] || social.blocked(u, v, socialCookies) {
		return "Cookies unavailable."
	}
	if p.cookies == nil {
		p.cookies = make(map[string]cookieWallet)
	}
	w, exists := p.cookies[u]
	peer, known := p.cookies[v]
	if name != "cookie" {
		n := peer.Bonus
		if !now.Before(peer.Next) {
			n++
		}
		return fmt.Sprintf("%s • %d available • %d opened • %d gifted • %d received", v, n, peer.Opened, peer.Sent, peer.Received)
	}
	if gift && u == v {
		return "Try ?giftcookie @user to give your daily cookie to someone else."
	}
	if gift && len(social.Gifts) >= 10000 {
		return "Cookie gift table full."
	}
	if now.Before(w.Next) && (gift || w.Bonus == 0) {
		remaining := (w.Next.Sub(now) + time.Second - 1).Truncate(time.Second)
		return "Daily cookie cooldown • " + remaining.String() + " remaining."
	}
	extra := 0
	if !exists {
		extra++
	}
	if gift && !known {
		extra++
	}
	if len(p.cookies)+extra > walletLimit {
		return "Cookie ledger full."
	}
	result := ""
	if gift {
		w.Next = now.Add(24 * time.Hour)
		w.Sent++
		peer.Bonus++
		peer.Received++
		p.cookies[v] = peer
		result = fmt.Sprintf("Gifted one cookie to %s • Open with ?cookie • Your next daily cookie is ready in 24h.", v)
	} else {
		if now.Before(w.Next) {
			w.Bonus--
		} else {
			w.Next = now.Add(24 * time.Hour)
		}
		choice := rand.IntN(len(fortunes))
		if w.Opened > 0 && choice == w.LastFortune {
			choice = (choice + 1) % len(fortunes)
		}
		w.LastFortune = choice
		w.Opened++
		result = fmt.Sprintf("“%s” (%d opened)", fortunes[choice], w.Opened)
		if w.Bonus > 0 {
			result += fmt.Sprintf(" • %d more available", w.Bonus)
		}
	}
	old := p.cookies[u]
	p.cookies[u] = w
	if p.saveCookies() != nil {
		if exists {
			p.cookies[u] = old
		} else {
			delete(p.cookies, u)
		}
		if gift {
			if known {
				peer.Bonus--
				peer.Received--
				p.cookies[v] = peer
			} else {
				delete(p.cookies, v)
			}
		}
		return "Couldn't save your cookie. Try again later."
	}
	if gift {
		// Maintain the session leaderboard and achievement buckets separately.
		social.cookieCommand(u, "cookie", "@"+v, v, now.UTC())
	}
	return result
}
