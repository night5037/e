package eventsub

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// Exercise the same listener and replay cache across repeated handoffs and
// unplanned disconnects. All frames travel over loopback with fake auth and short retry delays.
func TestReconnectSoak(t *testing.T) {
	const cycles = 100
	h := startLocalFor(t, 8, time.Minute)
	socket := h.connect(t, endpoint)
	h.send(t, socket, welcome)
	n := 0
	fresh := func(generation uint64) {
		t.Helper()
		n++
		id := strconv.Itoa(n)
		h.send(t, socket, notice(id))
		got := receive(t, h, h.out)
		if got.ID != "c-"+id || got.Generation != generation || !h.stats.Ready.Load() {
			t.Fatalf("event %d: wrong ID, generation or readiness", n)
		}
	}
	fresh(1)
	for i := 1; i <= cycles; i++ {
		h.send(t, socket, reconnect)
		next := h.connect(t, transfer)
		fresh(uint64(i))
		socket = next
		h.send(t, socket, welcome)
		h.send(t, socket, notice(strconv.Itoa(n)))
		fresh(uint64(i))
		if err := socket.CloseNow(); err != nil {
			t.Fatal(err)
		}
		socket = h.connect(t, endpoint)
		h.send(t, socket, welcome)
		id := strconv.Itoa(n)
		h.send(t, socket, strings.Replace(notice(id), "d-"+id, "retry-"+id, 1))
		fresh(uint64(i + 1))
	}
	h.send(t, socket, revoked)
	if err := receive(t, h, h.done); err != ErrRevoked || h.stats.Ready.Load() {
		t.Fatalf("revocation failed: %v", err)
	}
	if h.stats.Gaps.Load() != cycles || h.stats.Transfers.Load() != cycles || h.subs.Load() != cycles+1 || h.stats.Dropped.Load() != 0 || len(h.out) != 0 {
		t.Fatalf("gaps=%d transfers=%d subscriptions=%d drops=%d extra=%d", h.stats.Gaps.Load(), h.stats.Transfers.Load(), h.subs.Load(), h.stats.Dropped.Load(), len(h.out))
	}
	t.Logf("%d unique events, %d handoffs, %d forced disconnects, %d replays suppressed", n, cycles, cycles, 2*cycles)
}
