package music

import "github.com/night5037/e/internal/commands/api"

type TopArtists struct{}

func (TopArtists) Spec() api.Spec {
	return api.Spec{
		Number: 141, Category: api.CategoryMusic,
		Name: "topartists", Aliases: []string{"ta"},
		Pattern: "[period] [@user]",
		Purpose: "List up to three favorite artists over a period.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (TopArtists) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
