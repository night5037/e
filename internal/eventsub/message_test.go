package eventsub

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/preview"
)

func filterFixture(now time.Time) string {
	return fmt.Sprintf(`{"metadata":{"message_id":"delivery","message_type":"notification","message_timestamp":"%s","subscription_type":"channel.chat.message","subscription_version":"1"},"payload":{"subscription":{"id":"sub","status":"enabled","type":"channel.chat.message","version":"1","condition":{"broadcaster_user_id":"%s","user_id":"%s"}},"event":{"broadcaster_user_id":"%s","chatter_user_id":"12345","message_id":"chat","source_broadcaster_user_id":null,"message":{"text":"-Ping"}}}}`, now.Format(time.RFC3339Nano), preview.BroadcasterID, BotID, preview.BroadcasterID)
}

func TestFilterRejects(t *testing.T) {
	now := time.Now().UTC()
	good := filterFixture(now)
	bad := []string{"", good + "{}", good[:len(good)-2], strings.Repeat(" ", 128<<10) + good,
		filterFixture(now.Add(-11 * time.Minute)), filterFixture(now.Add(time.Minute))}
	for _, p := range [][2]string{
		{"delivery", ""}, {"notification", "session_keepalive"}, {"channel.chat.message", "channel.chat.delete"},
		{`"subscription_version":"1"`, `"subscription_version":"2"`},
		{`"version":"1"`, `"version":"2"`}, {"enabled", "disabled"}, {`"sub"`, `"wrong"`},
		{preview.BroadcasterID, "123"}, {BotID, "456"},
		{`"event":{"broadcaster_user_id":"` + preview.BroadcasterID, `"event":{"broadcaster_user_id":"999`},
		{"12345", BotID}, {"12345", "123"}, {"12345", "012345"}, {"12345", "unknown"}, {"12345", "0"},
		{"null", `"987"`}, {"null", `null,"source_message_id":"shared"`}, {`"chat"`, `""`},
		{"-Ping", "hi -ping"}, {"-Ping", " -ping"}, {"-Ping", "- ping"}, {"-Ping", "-"}, {"-Ping", `-ping\n`}, {"-Ping", "-" + strings.Repeat("a", 2048)},
	} {
		bad = append(bad, strings.Replace(good, p[0], p[1], 1))
	}
	f := newFilter([]string{"123"})
	for i, s := range bad {
		if got, ok := f.accept([]byte(s), "sub", now); ok || got != (Message{}) {
			t.Errorf("bad frame %d passed", i)
		}
	}
	if _, ok := f.accept([]byte(good), "other", now); ok {
		t.Fatal("subscription mismatch")
	}
	if got, ok := f.accept([]byte(good), "sub", now); !ok || got != (Message{Received: now, ID: "chat", DeliveryID: "delivery", UserID: "12345", Text: "-Ping"}) {
		t.Fatal("valid notification rejected or corrupted")
	}
}

func TestFilterReplayAndExpiry(t *testing.T) {
	now := time.Now().UTC()
	good := filterFixture(now)
	f := newFilter(nil)
	if _, ok := f.accept([]byte(good), "sub", now); !ok {
		t.Fatal("initial notification rejected")
	}
	reconnect := strings.Replace(good, `"sub"`, `"next"`, 1)
	for _, s := range []string{reconnect, strings.Replace(reconnect, "delivery", "second", 1), strings.Replace(reconnect, `"chat"`, `"another"`, 1)} {
		if _, ok := f.accept([]byte(s), "next", now); ok {
			t.Error("replay accepted across reconnect")
		}
	}
	later := now.Add(11 * time.Minute)
	if _, ok := f.accept([]byte(good), "sub", later); ok {
		t.Error("stale frame accepted")
	}
	if _, ok := f.accept([]byte(filterFixture(later)), "sub", later); !ok || len(f.queue) != 1 {
		t.Error("expired cache was not pruned")
	}
}

func TestFilterBounded(t *testing.T) {
	now := time.Now().UTC()
	f := newFilter(nil)
	f.queue = make([]replayRecord, replayCapacity)
	for i := range f.queue {
		f.queue[i].expires = now.Add(time.Minute)
	}
	if _, ok := f.accept([]byte(filterFixture(now)), "sub", now); ok || len(f.queue) > replayCapacity {
		t.Fatal("cache bound exceeded")
	}
}

func TestOwnChannelFilter(t *testing.T) {
	now := time.Now()
	f := newFilter(nil)
	f.channelID = BotID
	other := filterFixture(now)
	own := strings.ReplaceAll(other, preview.BroadcasterID, BotID)
	for _, bad := range []string{other, strings.Replace(other, preview.BroadcasterID, BotID, 1), strings.Replace(own, BotID, preview.BroadcasterID, 1), strings.Replace(own, "12345", BotID, 1)} {
		if _, ok := f.accept([]byte(bad), "sub", now); ok {
			t.Fatal("cross-channel or self message")
		}
	}
	if msg, ok := f.accept([]byte(own), "sub", now); !ok || msg.Text != "-Ping" {
		t.Fatal("second account command missing")
	}
}

func TestOrdinaryObservationDeduplicated(t *testing.T) {
	now := time.Now().UTC()
	f := newFilter(nil)
	count := 0
	f.ordinary = func(id string, stamp time.Time) {
		if id != "12345" || !stamp.Equal(now) {
			t.Fatal("identity")
		}
		count++
	}
	raw := []byte(strings.Replace(filterFixture(now), "-Ping", "ordinary", 1))
	for range 2 {
		if _, ok := f.accept(raw, "sub", now); ok {
			t.Fatal("ordinary line reached router")
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
}

func TestOrdinaryAnswerFiltering(t *testing.T) {
	now := time.Now()
	f := newFilter(nil)
	observed := 0
	f.observe = func(id, parent, text string, stamp time.Time) bool {
		observed++
		return text == "Jupitr"
	}
	raw := []byte(strings.Replace(filterFixture(now), "-Ping", "Jupitr", 1))
	got, ok := f.accept(raw, "sub", now)
	if !ok || got.Text != "-a Jupitr" || observed != 1 {
		t.Fatal(ok, got, observed)
	}
	if _, ok = f.accept(raw, "sub", now); ok || observed != 1 {
		t.Fatal("duplicate answer")
	}
	f = newFilter(nil)
	f.observe = func(id, parent, text string, stamp time.Time) bool { return false }
	if _, ok = f.accept(raw, "sub", now); ok {
		t.Fatal("unrelated chat forwarded")
	}
}
