package twitchauth

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestChannelSnapshotBoundaries(t *testing.T) {
	data := map[string]string{
		channelInfo: `{"data":[{"broadcaster_id":"36926489","game_name":"Test","title":"Sample","tags":["a"],"broadcaster_language":"en","private_field":"ignore-me"}]}`,
		streamInfo:  `{"data":[{"user_id":"36926489","viewer_count":42,"started_at":"2026-01-01T12:00:00Z"}]}`,
		users:       `{"data":[{"id":"36926489","created_at":"2010-01-01T12:00:00Z","email":"ignore-me"}]}`,
		chatInfo:    `{"data":[{"broadcaster_id":"36926489","slow_mode":true,"slow_mode_wait_time":10}]}`,
	}
	s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
		body, ok := data[r.URL.String()]
		if !ok || r.Method != "GET" || r.Header.Get("Client-Id") != "app" || r.Header.Get("Authorization") != "Bearer synthetic" {
			t.Fatal("unexpected lookup")
		}
		io.WriteString(w, body)
	})
	result, err := s.readChannel(t.Context(), "synthetic")
	if err != nil || result.Game != "Test" || result.Stream == nil || *result.Stream.Viewers != 42 || result.Chat == nil || *result.Chat.Seconds != 10 || result.Created.Year() != 2010 {
		t.Fatal(result, err)
	}
	raw, _ := json.Marshal(result)
	if strings.Contains(string(raw), "ignore-me") || strings.Contains(string(raw), "synthetic") {
		t.Fatal("unexpected private field")
	}
	data[streamInfo] = `{"data":[]}`
	offline, err := s.readChannel(t.Context(), "synthetic")
	if err != nil || offline.Stream != nil {
		t.Fatal("unexpected public stream")
	}
	data[streamInfo] = `{"data":[{"user_id":"1"}]}`
	if _, err := s.readChannel(t.Context(), "synthetic"); err != ErrChannel {
		t.Fatal("unrelated stream accepted")
	}
}

func TestNamedChannelSnapshot(t *testing.T) {
	s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Client-Id") != "app" || r.Header.Get("Authorization") != "Bearer synthetic" {
			t.Fatal("missing headers")
		}
		switch r.URL.String() {
		case helix + "channels?broadcaster_id=43":
			io.WriteString(w, `{"data":[{"broadcaster_id":"43","title":"guest stream","tags":["Music"]}]}`)
		case helix + "streams?user_id=43":
			io.WriteString(w, `{"data":[{"user_id":"43","viewer_count":17,"started_at":"2020-01-01T12:00:00Z"}]}`)
		case helix + "users?id=43", helix + "chat/settings?broadcaster_id=43":
			io.WriteString(w, `{"data":[]}`)
		default:
			t.Fatal("wrong channel")
		}
	})
	x, e := s.readFor(t.Context(), "synthetic", "43")
	if e != nil || x.Describe("title") != "guest stream" || x.Describe("tags") != "Music" || x.Describe("viewers") != "17 viewers" || !strings.Contains(x.Describe("streaminfo"), "guest stream") {
		t.Fatal(x, e)
	}
}
