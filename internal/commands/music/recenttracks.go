package music

import "github.com/night5037/e/internal/commands/api"

type RecentTracks struct{}

func (RecentTracks) Spec() api.Spec {
	return api.Spec{
		Number: 146, Category: api.CategoryMusic,
		Name: "recenttracks", Aliases: []string{},
		Pattern: "[count]",
		Purpose: "List your latest one to three completed scrobbles.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (RecentTracks) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
