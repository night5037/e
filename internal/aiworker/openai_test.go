package aiworker

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type mockTransport func(*http.Request) (*http.Response, error)

func (f mockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCloud(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-only")
	t.Setenv("RAGEGPT_OPENAI_ENABLED", "false")
	b := new(Relay)
	old := openAI
	defer func() { openAI = old }()
	const question = "Why is the sky blue?"
	const answer = "Air scatters blue light."
	const ok = `{"results":[{"flagged":false}]}`
	const flag = `{"results":[{"flagged":true}]}`
	const reply = `{"status":"completed","output":[{"type":"reasoning"},{"type":"message","content":[{"type":"output_text","text":"Air scatters blue light."}]}]}`
	if b.Ask(t.Context(), question) != Offline {
		t.Fatal("key alone enabled paid calls")
	}
	t.Setenv("RAGEGPT_OPENAI_ENABLED", "true")
	for _, tc := range []struct {
		results []string
		want    string
	}{
		{[]string{ok, reply, ok}, "GPT • " + answer},
		{[]string{flag}, blocked},
		{[]string{ok, reply, flag}, blocked},
		{[]string{"{}"}, unavailable},
		{[]string{ok, "{}"}, unavailable},
		{[]string{ok, reply, "{}"}, unavailable},
		{[]string{"429"}, "GPT reached a rate or quota limit. Try later."},
	} {
		calls := 0
		openAI = &cloud{client: &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
			if calls >= len(tc.results) {
				t.Fatal("extra request")
			}
			if r.URL.Host != "api.openai.com" || r.Header.Get("Authorization") != "Bearer test-only" {
				t.Fatal("bad origin or auth")
			}
			var data map[string]any
			if json.NewDecoder(r.Body).Decode(&data) != nil {
				t.Fatal("invalid payload")
			}
			want := question
			if calls == 2 {
				want = answer
			}
			if data["input"] != want || data["user"] != nil || data["previous_response_id"] != nil {
				t.Fatal("unexpected context")
			}
			if calls == 1 {
				if r.URL.Path != "/v1/responses" || data["model"] != model || data["store"] != false {
					t.Fatal("generation")
				}
			} else if r.URL.Path != "/v1/moderations" {
				t.Fatal("moderation")
			}
			result := tc.results[calls]
			calls++
			code := 200
			if result == "429" {
				code = 429
			}
			return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(result))}, nil
		})}}
		if got := b.Ask(t.Context(), question); got != tc.want || calls != len(tc.results) {
			t.Fatal(got, calls)
		}
	}
	t.Setenv("OPENAI_API_KEY", "")
	if CloudStatus() != "Missing key" || !strings.Contains(b.Ask(t.Context(), question), "configure") {
		t.Fatal("missing key")
	}
}

func TestBudget(t *testing.T) {
	c := new(cloud)
	now := time.Now()
	for range 100 {
		if !c.reserve(now) {
			t.Fatal("early limit")
		}
	}
	if c.reserve(now) || !c.reserve(now.Add(24*time.Hour)) {
		t.Fatal("rolling limit")
	}
}

func TestAccessDiagnostics(t *testing.T) {
	t.Setenv("RAGEGPT_OPENAI_ENABLED", "true")
	t.Setenv("OPENAI_API_KEY", `OPENAI_API_KEY="Bearer test-secret"`)
	old := openAI
	defer func() { openAI = old }()
	for _, tc := range []struct {
		code       int
		body, want string
	}{
		{401, `{"error":{"code":"invalid_api_key","message":"test-secret"}}`, "moderations 401 / Key rejected"},
		{401, `{"error":{"message":"Missing scopes: api.moderations.write test-secret"}}`, "moderations 401 / Missing permission"},
		{403, "test-secret", "moderations 403 / Access denied"},
		{429, `{"error":{"code":"insufficient_quota"}}`, "moderations 429 / Insufficient quota"},
		{200, `{"results":[{"flagged":false}]}`, "Moderation passed"},
	} {
		openAI = &cloud{client: &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("Authorization") != "Bearer test-secret" || r.URL.Path != "/v1/moderations" {
				t.Fatal("bad startup request")
			}
			return &http.Response{StatusCode: tc.code, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}}
		CheckAccess(t.Context())
		if got := AccessStatus(); got != tc.want {
			t.Fatal(got)
		}
	}
	t.Setenv("OPENAI_API_KEY", "sk-proj-...1234")
	CheckAccess(t.Context())
	if AccessStatus() != "Incomplete or malformed key" {
		t.Fatal("masked key not caught")
	}
}
