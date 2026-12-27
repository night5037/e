package live

import (
	"strings"
	"testing"

	"github.com/night5037/e/internal/command"
)

func TestPublicAnswers(t *testing.T) {
	for input, want := range map[string]string{
		"localtime UTC": "UTC • ",
		"tzconvert 2026-01-01 12:00 UTC America/New_York": "07:00 EST",
		"weekday 2026-01-01":                              "Thursday",
		"until 2000-01-01":                                "has arrived",
		"channel":                                         "https://www.twitch.tv/yourragegaming",
		"channelid":                                       "yourragegaming • 36926489",
		"channelid RageGPT":                               "ragegpt • " + senderID,
		"schedule yourragegaming":                         "yourragegaming/schedule",
		"vods":                                            "yourragegaming/videos?filter=archives&sort=time",
		"privacy":                                         "Twitch replies are public",
		"changelog":                                       "github.com/night5037/e/blob/main/CHANGELOG.md",
	} {
		r, err := command.Parse(command.Input{Text: command.Prefix + input})
		if err != nil {
			t.Errorf("%s parse: %v", input, err)
			continue
		}
		got, err := publicAnswer(t.Context(), r)
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("%s got %q, %v; want %q", input, got, err, want)
		}
	}
}

func TestPublicNoReflection(t *testing.T) {
	for _, name := range strings.Fields(PublicNames) {
		s, ok := command.Lookup(name)
		if !ok || s.Name != name || s.Stage != "Preview" {
			t.Fatal(name)
		}
		r := command.Request{Command: s, Args: []string{"untrusted_login"}}
		got, err := publicAnswer(t.Context(), r)
		if err != nil || got == "" || strings.Contains(got, "untrusted_login") {
			t.Errorf("%s got %q, %v", name, got, err)
		}
		r.Command.Access = "Owner"
		if _, err := publicAnswer(t.Context(), r); err != command.ErrDisabled {
			t.Errorf("%s enabled restricted handler", name)
		}
	}
}
