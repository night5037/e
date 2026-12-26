package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/api"
)

func TestControlledChannel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "channel.local.json")
	open := func() *Session {
		t.Helper()
		s, err := OpenSession(path)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	now := time.Now()
	check := func(user, line, want string) {
		t.Helper()
		reply, diag := s.Try(t.Context(), user, line, true, true, now)
		got := reply + diag
		if (want == "" && got != "") || !strings.Contains(got, want) {
			t.Fatalf("%s %s got %q want %q", user, line, got, want)
		}
	}
	check("you", "~commands", "~optin")
	check("you", "~help afk", "Cooldown")
	check("guest", "~ping", "Pong!")
	check("you", "~afk dinner", "AFK")
	check("you", "~block @guest afk", "Blocked")
	check("guest", "@you", "")
	check("you", "~unblock @guest afk", "Unblocked")
	check("guest", "@you", "dinner")
	check("guest", "@you", "")
	check("you", "hello", "Welcome back")
	check("you", "~rafk", "restored")
	check("you", "~gn", "Goodnight")
	check("you", "~optout afk", "Opted out")
	check("guest", "@you", "")
	check("you", "~optin afk", "Opted in")
	check("you", "~brb getting food", "15 minutes")
	check("guest", "~status @you", "getting food")
	check("you", "~block @guest status", "Blocked")
	check("guest", "~status @you", "No shared")
	check("you", "~unblock @guest brb", "Unblocked")
	check("you", "~quiet 1h", "enabled")
	check("guest", "~status @you", "No shared")
	check("you", "~resume", "ended")
	check("guest", "~status @you", "getting food")
	check("you", "~return", "cleared")
	check("you", "~rafk", "No recent")
	check("you", "~awayuntil 17:30 after class", "17:30")
	check("you", "~optout awayuntil", "Opted out")
	check("you", "~brb", "~optin")
	check("you", "~optin afk", "Opted in")
	check("guest", "~status @you", "No shared")
	check("you", "~remind 3s first", "#1")
	check("you", "~remindme 4s private", "#2")
	check("guest", "~reminders", "No pending")
	check("guest", "~unset 2", "No matching")
	check("you", "~cancel 1", "canceled")
	check("you", "~myreminders", "#2")
	check("guest", "~remind 2s discarded", "#3")
	check("guest", "~optout reminders", "Opted out")
	check("you", "~book Example", "Planned")
	s = open()
	now = now.Add(5 * time.Second)
	notices := func(user, ack string) Batch {
		t.Helper()
		b, err := s.Notices(user, ack, now)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if notices("guest", "").ID != "" {
		t.Fatal("guest should be quiet")
	}
	b := notices("you", "")
	if len(b.Messages) != 1 || !strings.Contains(b.Messages[0], "private") || b.ID == "" {
		t.Fatal("missing timer")
	}
	s = open()
	if notices("you", "").ID != b.ID {
		t.Fatal("lost receipt on reconnect")
	}
	if notices("you", b.ID).ID != "" {
		t.Fatal("duplicate on acknowledgement")
	}
	s = open()
	if notices("you", "").ID != "" {
		t.Fatal("duplicate after restart")
	}
	check("guest", "~remind 2s ignored", "~optin")
	check("guest", "~optin reminders", "Opted in")
	check("guest", "~reminders", "No pending")
}

func TestChannelWriteFailure(t *testing.T) {
	s, _ := OpenSession("")
	s.path = t.TempDir()
	if reply, hint := s.Try(t.Context(), "you", "~remind 1s test", true, true, time.Now()); reply != "" || hint == "" || s.data.Timers.Last != 0 {
		t.Fatal("failed write committed")
	}
	bad := filepath.Join(t.TempDir(), "channel.local.json")
	if err := os.WriteFile(bad, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenSession(bad); err == nil {
		t.Fatal("unknown format accepted")
	}
}

func TestEveryDashboardTrigger(t *testing.T) {
	raw, err := os.ReadFile("../command/testdata/examples.txt")
	if err != nil {
		t.Fatal(err)
	}
	examples := strings.Split(strings.TrimSpace(string(raw)), "\n")
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)
	for i, spec := range command.Specs() {
		for _, name := range append([]string{spec.Name}, spec.Aliases...) {
			line := "~" + strings.ToUpper(name) + strings.TrimPrefix(examples[i], "~"+spec.Name)
			line = strings.ReplaceAll(line, "@alex", "@guest")
			session, err := OpenSession(filepath.Join(t.TempDir(), "channel.local.json"))
			if err != nil {
				t.Fatal(err)
			}
			session.EnableDesktopPolls()
			reply, diag := session.Try(t.Context(), "you", line, true, true, now)
			if spec.Stage == api.Preview {
				if reply == "" || diag != "" {
					t.Errorf("%s failed: %q %q", line, reply, diag)
				}
			} else if reply != "" || !strings.Contains(diag, "no action taken") {
				t.Errorf("%s: unexpected execution %q %q", line, reply, diag)
			}
		}
	}
}
