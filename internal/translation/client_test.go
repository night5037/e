package translation

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestLocalOnly(t *testing.T) {
	c := New()
	n := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		n++
		if r.URL.String() != "http://127.0.0.1:5000/translate" || r.Method != "POST" {
			t.Fatal("destination")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"translatedText":"Hola"}`))}, nil
	})
	t.Setenv("RAGEGPT_LOCAL_TRANSLATE", "")
	if _, e := c.Refresh(t.Context(), "es Hello"); e == nil || n != 0 {
		t.Fatal("missing opt-in")
	}
	t.Setenv("RAGEGPT_LOCAL_TRANSLATE", "1")
	now, e := c.Refresh(t.Context(), "es Hello")
	if e != nil {
		t.Fatal(e)
	}
	args := []string{"es", "Hello"}
	if !strings.Contains(c.Lookup("translate", args, now), "Hola") || strings.Contains(c.Lookup("translate", args, now.Add(5*time.Minute)), "Hola") || n != 1 {
		t.Fatal("cache")
	}
}
