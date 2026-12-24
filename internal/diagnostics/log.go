// Package diagnostics keeps a bounded, process-local history of operational
// events. Callers cannot attach strings, error messages, IDs or request data.
package diagnostics

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

type Code uint8

const (
	Started Code = iota
	Recovery
	SaveFailed
	Saved
	RequestPanic
	ServerError
	CommandPanic
	PolicyPanic
	SendPanic
	SendFailed
	CommandFailed
	PreferenceFailed
	QueueFull
	AuthRejected
	AuthUnavailable
	StreamLost
	StreamReady
	StreamTransfer
	StreamStopped
	StreamPanic
	Uncertain
	InvalidInput
)

var descriptions = [...]string{
	Started:          "preview.started | Listening locally",
	Recovery:         "settings.recovery | Temporary settings only. Quit, rename config.local.json and reopen.",
	SaveFailed:       "settings.write_failed | Previous settings kept. Check folder permissions and free space.",
	Saved:            "settings.saved | Local preferences updated",
	RequestPanic:     "http.interrupted | Request stopped. Check state before trying again.",
	ServerError:      "http.server_error | Local connection error",
	CommandPanic:     "command.interrupted | Handler stopped. Check its effects before retrying.",
	PolicyPanic:      "policy.interrupted | Pending reply discarded",
	SendPanic:        "send.interrupted | Delivery unknown. No automatic retry.",
	SendFailed:       "send.unconfirmed | No automatic retry",
	CommandFailed:    "command.failed | Handler returned an error",
	PreferenceFailed: "preferences.unavailable | Action suppressed",
	QueueFull:        "queue.full | New item discarded",
	AuthRejected:     "auth.rejected | Check account, permissions and login",
	AuthUnavailable:  "auth.unavailable | Verification temporarily unavailable",
	StreamLost:       "stream.disconnected | Retrying with backoff",
	StreamReady:      "stream.ready | Subscription confirmed",
	StreamTransfer:   "stream.transferred | Subscription retained",
	StreamStopped:    "stream.stopped | Check subscription and authorization",
	StreamPanic:      "stream.interrupted | Connection or credential check interrupted",
	Uncertain:        "timers.review | Unconfirmed delivery requires review",
	InvalidInput:     "preview.invalid_input | Request too large or unreadable",
}

type event struct {
	at   time.Time
	code Code
}
type journal struct {
	mu     sync.Mutex
	events [128]event
	total  uint64
}

var local journal

func Record(code Code) { local.record(code) }
func (j *journal) record(code Code) {
	if int(code) >= len(descriptions) || descriptions[code] == "" {
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.events[j.total%uint64(len(j.events))] = event{time.Now().UTC(), code}
	j.total++
}

// Take a copy before writing so a slow download cannot stall the worker.
func (j *journal) write(w io.Writer) {
	j.mu.Lock()
	entries, total := j.events, j.total
	j.mu.Unlock()
	size := uint64(len(entries))
	first := total - min(total, size)
	fmt.Fprintf(w, "Session events in UTC | %d earlier events discarded\n", first)
	for i := first; i < total; i++ {
		e := entries[i%size]
		fmt.Fprintf(w, "%s  %s\n", e.at.Format(time.RFC3339), descriptions[e.code])
	}
}

func Write(w io.Writer) { local.write(w) }

// net/http can otherwise print client addresses, panic text and stacks.
type serverLog struct{}

func (serverLog) Write(p []byte) (int, error) { Record(ServerError); return len(p), nil }
func HTTPLog() *log.Logger                    { return log.New(serverLog{}, "", 0) }

func Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				Record(RequestPanic)
				http.Error(w, "Request interrupted. Check the current state before retrying.", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
