package app

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDesktopOnlyOperator(t *testing.T) {
	const host = "127.0.0.1:37989"
	a := application{}
	h := a.handler(host)
	request := func(action, body string, authorized bool, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", "http://"+host+"/operator/"+action, strings.NewReader(body))
		r.Header.Set("Origin", "http://"+host)
		if authorized {
			r.Header.Set("X-RageGPT", "preview")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(action, w.Code, want)
		}
	}
	const valid = `{"Action":"save","Key":"hi","Value":"Hi {user}","Mode":"Both"}`
	request("configure", valid, false, 403)
	request("configure", valid, true, 204)
	request("export", `{"User":"you"}`, true, 200)
	request("forget", `{"User":"guest","Confirmation":"DELETE you"}`, true, 400)
	a.container = true
	for _, route := range []string{"export", "forget", "configure"} {
		request(route, valid, true, 403)
	}
}
