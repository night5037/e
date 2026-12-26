package app

import (
	"net/http/httptest"
	"testing"
)

func TestRefreshControls(t *testing.T) {
	const host = "127.0.0.1:37989"
	a := application{}
	h := a.handler(host)
	for _, tc := range []struct {
		period string
		local  bool
		status int
	}{{"7d", false, 403}, {"24h", true, 400}, {"7d", true, 409}} {
		a.settings.Paused = true
		r := httptest.NewRequest("POST", "http://"+host+"/analytics/"+tc.period, nil)
		if tc.local {
			r.Header.Set("Origin", "http://"+host)
			r.Header.Set("X-RageGPT", "preview")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatal(w.Code)
		}
	}
}
