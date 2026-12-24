package policy

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/night5037/e/internal/command"
)

func TestCooldownAliasesAndBoundaries(t *testing.T) {
	var c cooldowns
	name, ok := command.Lookup("remind")
	alias, found := command.Lookup("REMINDME")
	if !ok || !found || alias.Name != name.Name {
		t.Fatal("expected canonical reminder alias")
	}
	name.GlobalSeconds, name.UserSeconds = 2, 5
	alias.GlobalSeconds, alias.UserSeconds = 2, 5
	start := time.Unix(0, 0)
	for i, test := range []struct {
		sec  int
		user string
		spec command.Spec
		want bool
	}{
		{0, "a", name, true},
		{1, "b", alias, false},
		{2, "a", alias, false},
		{2, "b", name, true},
		{4, "a", alias, false},
		{4, "a", command.Spec{Name: "other", UserSeconds: 5}, true},
		{5, "a", alias, true},
	} {
		if got := c.allow(start.Add(time.Duration(test.sec)*time.Second), test.user, test.spec); got != test.want {
			t.Errorf("decision %d got %t", i, got)
		}
	}
}

func TestCooldownConcurrent(t *testing.T) {
	for _, spec := range []command.Spec{{Name: "a", GlobalSeconds: 2}, {Name: "a", UserSeconds: 2}, {Name: "a", GlobalSeconds: 1, UserSeconds: 2}} {
		var c cooldowns
		var successes atomic.Int32
		var group sync.WaitGroup
		for i := range 96 {
			group.Add(1)
			go func() {
				defer group.Done()
				user := "a"
				if spec.GlobalSeconds > 0 {
					user = strconv.Itoa(i)
				}
				if c.allow(time.Time{}, user, spec) {
					successes.Add(1)
				}
			}()
		}
		group.Wait()
		if successes.Load() != 1 {
			t.Errorf("got %d simultaneous reservations", successes.Load())
		}
	}
}

func TestCooldownCapacityAndCleanup(t *testing.T) {
	var c cooldowns
	now := time.Time{}
	noLimit := command.Spec{Name: "free"}
	for range 3 {
		if !c.allow(now, "a", noLimit) {
			t.Fatal("zero cooldown blocked")
		}
	}
	if len(c.active) != 0 {
		t.Fatal("zero cooldown reserved capacity")
	}
	perUser := command.Spec{Name: "one", UserSeconds: 3}
	for i := range maxCooldowns {
		if !c.allow(now, strconv.Itoa(i), perUser) {
			t.Fatalf("capacity reached early at %d", i)
		}
	}
	if c.allow(now, "extra", perUser) || c.allow(now, "0", perUser) {
		t.Fatal("capacity displaced active reservation")
	}
	if len(c.active) != maxCooldowns || len(c.expiry) != maxCooldowns {
		t.Fatal("unbounded reservation storage")
	}
	if !c.allow(now.Add(3*time.Second), "extra", perUser) || len(c.active) != 1 || len(c.expiry) != 1 {
		t.Fatal("unused reservations were not released")
	}
}
