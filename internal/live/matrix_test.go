package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"io"
	"net/http"
	"strings"
	"testing"
	"unicode"
)

type offlineTransport struct{}

func (offlineTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{Request: r, StatusCode: 503, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("{}"))}, nil
}

// Validate every command on four independent paths. Failure responses do
// not count as evidence that external data or credentials are available.
func TestCommandMatrix(t *testing.T) {
	old := http.DefaultTransport
	http.DefaultTransport = offlineTransport{}
	defer func() { http.DefaultTransport = old }()
	c := &Chat{channel: "42"}
	router, err := command.New(c.handlers())
	if err != nil {
		t.Fatal(err)
	}
	examples := command.Examples()
	for _, s := range command.Specs() {
		t.Run(s.Name, func(t *testing.T) {
			in := command.Input{ID: "parent", Login: "viewer42", UserID: "42", Text: examples[s.Number-1]}
			r, h, e := router.Resolve(in)
			if r.Command.Name != s.Name {
				t.Fatal("parse", e)
			}
			for _, prefix := range []string{"~", "!", "#", " --"} {
				bad := in
				bad.Text = prefix + strings.TrimPrefix(in.Text, "-")
				if _, _, e := router.Resolve(bad); e == nil {
					t.Fatal("prefix accepted", prefix)
				}
			}
			if !allowed(s.Name) {
				if h != nil || e != command.ErrPlanned {
					t.Fatal("unimplemented route exposed")
				}
				return
			}
			if h == nil || e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if _, e := h(ctx, r); e == nil {
				t.Error("canceled request accepted")
			}
			r.SubjectID = "42"
			if s.Name == "block" || s.Name == "unblock" {
				r.PeerID = "43"
			}
			if s.Name == "reminduser" || s.Name == "nextchat" || s.Name == "cookie" {
				r.SubjectID = "43"
			}
			out, e := h(t.Context(), r)
			if e != nil || strings.TrimSpace(out) == "" || len([]rune(out)) > 450 || strings.IndexFunc(out, unicode.IsControl) >= 0 || strings.Contains(out, "uid_") || strings.Contains(out, "<nil>") {
				t.Errorf("reply %q %v", out, e)
			}
		})
	}
}
