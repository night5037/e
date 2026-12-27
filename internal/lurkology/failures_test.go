package lurkology

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRefreshFailureMatrix(t *testing.T) {
	for _, code := range []int{0, 200, 403, 429, 503} {
		c := New()
		c.cache["7d"] = Snapshot{Fetched: time.Now().Add(-time.Hour), Answers: map[string]string{"peak": "old value"}}
		reset := time.Now().UTC().Add(5 * time.Minute).Truncate(time.Second)
		c.http.Timeout = time.Second
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if code == 0 {
				<-r.Context().Done()
				return nil, r.Context().Err()
			}
			resp := response(code, "invalid upstream response")
			resp.Header.Set("Retry-After", reset.Format(http.TimeFormat))
			return resp, nil
		})
		if _, e := c.Refresh(t.Context(), "7d"); !errors.Is(e, ErrUnavailable) {
			t.Fatal(code, e)
		}
		if code == 429 && !c.retry.Equal(reset) {
			t.Fatal("date reset ignored", c.retry)
		}
		if _, e := c.Refresh(t.Context(), "7d"); !errors.Is(e, ErrBusy) {
			t.Fatal("retry not limited", code)
		}
		if !strings.Contains(c.Lookup("peak", nil, time.Now()), "Refresh") {
			t.Fatal("stale snapshot exposed")
		}
	}
}
