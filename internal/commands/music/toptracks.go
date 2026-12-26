package music

import "github.com/night5037/e/internal/commands/api"

type TopTracks struct{}

func (TopTracks) Spec() api.Spec {
	return api.Spec{
		Number: 142, Category: api.CategoryMusic,
		Name: "toptracks", Aliases: []string{"tt"},
		Pattern: "[period] [@user]",
		Purpose: "List up to three most played songs.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (TopTracks) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
