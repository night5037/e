package twitchauth

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

func TestTransientReadRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		count := 0
		s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
			count++
			if count < 6 {
				w.WriteHeader(503)
				return
			}
			fmt.Fprint(w, identity)
		})
		check := func(want int, success bool) {
			t.Helper()
			var data any
			err := s.request(t.Context(), issuer+"validate", "fake", nil, &data)
			if count != want || (err == nil) != success {
				t.Fatalf("attempts %d, err %v", count, err)
			}
		}
		check(2, false)
		check(4, false)
		check(5, false)
		time.Sleep(59 * time.Second)
		check(5, false)
		time.Sleep(time.Second)
		check(6, true)
		check(7, true)
	})
}

func TestReadRateResetAndPost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			if r.Method == "POST" {
				w.WriteHeader(503)
				return
			}
			if calls == 1 {
				w.Header().Set("Retry-After", "2")
				w.Header().Set("Ratelimit-Reset", fmt.Sprint(time.Now().Add(5*time.Second).Unix()))
				w.WriteHeader(429)
			}
		})
		check := func() error { return s.request(t.Context(), users, "fake", nil, nil) }
		if check() != ErrService || calls != 1 {
			t.Fatal("retried rate limit")
		}
		time.Sleep(4 * time.Second)
		if check() != ErrService || calls != 1 {
			t.Fatal("early probe")
		}
		time.Sleep(time.Second)
		if check() != nil || calls != 2 {
			t.Fatal("did not recover")
		}
		if err := s.revoke(t.Context(), Pair{Access: "secret"}); err != ErrService || calls != 3 {
			t.Fatal("retried POST")
		}
	})
}

func TestOnlyKnownAuthErrorsAreVisible(t *testing.T) {
	if PublicError(fmt.Errorf("fake token %w", ErrIdentity)) != ErrIdentity.Error() {
		t.Fatal("exposed wrapped details")
	}
	if PublicError(errors.New("fake")) != PublicError(errors.New("token")) {
		t.Fatal("exposed unknown error")
	}
}
