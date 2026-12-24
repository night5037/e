package policy

import (
	"container/heap"
	"sync"
	"time"

	"github.com/night5037/e/internal/command"
)

// Bound active reservations, including commands with no global cooldown.
// At capacity, refuse new reservations instead of dropping a live limit.
const maxCooldowns = 16384

type cooldownKey struct {
	command, user string
	global        bool
}

type reservation struct {
	key   cooldownKey
	until time.Time
}

type expirations []reservation

func (q expirations) Len() int           { return len(q) }
func (q expirations) Less(i, j int) bool { return q[i].until.Before(q[j].until) }
func (q expirations) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *expirations) Push(x any)        { *q = append(*q, x.(reservation)) }
func (q *expirations) Pop() any {
	last := len(*q) - 1
	r := (*q)[last]
	(*q)[last] = reservation{}
	*q = (*q)[:last]
	return r
}

type cooldowns struct {
	mu     sync.Mutex
	active map[cooldownKey]struct{}
	expiry expirations
}

// allow checks and reserves both limits as one operation. A denial never
// charges the other bucket. Each live key has exactly one expiry.
func (c *cooldowns) allow(now time.Time, user string, s command.Spec) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.expiry) > 0 && !now.Before(c.expiry[0].until) {
		expired := heap.Pop(&c.expiry).(reservation)
		delete(c.active, expired.key)
	}
	if s.GlobalSeconds == 0 && s.UserSeconds == 0 {
		return true
	}
	if s.GlobalSeconds < 0 || s.UserSeconds < 0 {
		return false
	}
	var pending [2]reservation
	n := 0
	if s.GlobalSeconds > 0 {
		pending[n] = reservation{cooldownKey{command: s.Name, global: true}, now.Add(time.Duration(s.GlobalSeconds) * time.Second)}
		n++
	}
	if s.UserSeconds > 0 {
		pending[n] = reservation{cooldownKey{command: s.Name, user: user}, now.Add(time.Duration(s.UserSeconds) * time.Second)}
		n++
	}
	if len(c.active)+n > maxCooldowns {
		return false
	}
	for _, r := range pending[:n] {
		if _, ok := c.active[r.key]; ok {
			return false
		}
	}
	if c.active == nil {
		c.active = make(map[cooldownKey]struct{})
	}
	for _, r := range pending[:n] {
		c.active[r.key] = struct{}{}
		heap.Push(&c.expiry, r)
	}
	return true
}
