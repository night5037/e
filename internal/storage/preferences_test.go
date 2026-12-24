package storage

import (
	"errors"
	"strings"
	"testing"
)

func TestPreferenceInputs(t *testing.T) {
	ctx := t.Context()
	s := Store{}
	check := func(err error) {
		t.Helper()
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("wanted invalid input, got %v", err)
		}
	}
	for _, bad := range []string{"", "0", "012", "-3", "name", "@someone", strings.Repeat("1", 26)} {
		check(s.SetConsent(ctx, bad, "cookie", true))
		check(s.SetBlock(ctx, "2", bad, "cookie", true))
		check(s.SetBlock(ctx, bad, "2", "cookie", false))
		_, err := s.Allowed(ctx, bad, "2", "cookie", false)
		check(err)
		_, err = s.Allowed(ctx, "2", bad, "cookie", true)
		check(err)
	}
	check(s.SetBlock(ctx, "2", "2", "all", true))
	for _, bad := range []string{"", "Cookie", "~cookie", "two words", "cookie\n", "@", strings.Repeat("a", 65), "all"} {
		check(s.SetConsent(ctx, "1", bad, true))
		if bad != "all" {
			check(s.SetBlock(ctx, "2", "1", bad, true))
		}
		ok, err := s.Allowed(ctx, "1", "2", bad, false)
		check(err)
		if ok {
			t.Fatal("invalid allowed")
		}
	}
}

func TestPreferenceConsentAndBlocks(t *testing.T) {
	ctx := t.Context()
	s := setup(t)
	check := func(sender, recipient, feature string, strict, want bool) {
		t.Helper()
		got, err := (Store{DB: s.DB}).Allowed(ctx, sender, recipient, feature, strict)
		must(t, err)
		if got != want {
			t.Fatalf("%s to %s for %s strict=%t got %t", sender, recipient, feature, strict, got)
		}
	}
	check("1", "2", "cookie", false, true)
	check("1", "2", "cookie", true, false)
	must(t, s.SetBlock(ctx, "2", "1", "all", false))
	var n int
	must(t, s.DB.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n))
	if n != 0 {
		t.Fatal("read or missing unblock created a user")
	}
	must(t, s.SetConsent(ctx, "1", "cookie", true))
	check("1", "2", "cookie", true, false)
	check("2", "1", "cookie", true, false)
	check("1", "1", "cookie", true, true)
	must(t, s.SetConsent(ctx, "2", "cookie", true))
	check("1", "2", "cookie", true, true)
	for range 2 {
		must(t, s.SetBlock(ctx, "2", "1", "cookie", true))
	}
	check("1", "2", "cookie", true, false)
	check("2", "1", "cookie", true, true)
	check("1", "2", "remind", false, true)
	must(t, s.SetBlock(ctx, "2", "1", "all", true))
	check("1", "2", "remind", false, false)
	check("3", "2", "remind", false, true)
	must(t, s.SetBlock(ctx, "2", "1", "all", false))
	check("1", "2", "remind", false, true)
	check("1", "2", "cookie", false, false)
	must(t, s.SetConsent(ctx, "1", "cookie", false))
	must(t, s.SetBlock(ctx, "2", "1", "cookie", false))
	check("1", "2", "cookie", false, false)
	check("2", "1", "cookie", false, false)
	must(t, s.SetConsent(ctx, "1", "cookie", true))
	check("1", "2", "cookie", true, true)
	must(t, s.SetBlock(ctx, "4", "5", "all", true))
	check("5", "4", "remind", false, false)
}

func TestPreferencesAcrossAliasesAndReconnect(t *testing.T) {
	ctx := t.Context()
	s := setup(t)
	must(t, s.SetConsent(ctx, "1", "giftcookie", true))
	must(t, s.SetConsent(ctx, "2", "cookie", true))
	must(t, s.SetBlock(ctx, "2", "1", "giftcookie", true))
	s.DB.Reset()
	must(t, Migrate(ctx, s.DB))
	allowed, err := s.Allowed(ctx, "1", "2", "cookie", true)
	must(t, err)
	if allowed {
		t.Fatal("alias bypassed block")
	}
	must(t, s.SetBlock(ctx, "2", "1", "cookie", false))
	allowed, err = s.Allowed(ctx, "1", "2", "giftcookie", true)
	must(t, err)
	if !allowed {
		t.Fatal("canonical consent not restored")
	}
}
