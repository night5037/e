package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLocalSession(t *testing.T) {
	t.Setenv("TWITCH_ACCESS_TOKEN", "fake-marker")
	var out bytes.Buffer
	if err := run(strings.NewReader("~help cancel\r\n~remind 5m private-note\n~ping\nexit\n~ping\n"), &out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "OFFLINE PREVIEW") || !strings.Contains(s, "~unset <id>") || strings.Count(s, "Pong!") != 1 || strings.Contains(s, "fake-marker") || strings.Contains(s, "private-note") {
		t.Fatal("unexpected output")
	}
}
