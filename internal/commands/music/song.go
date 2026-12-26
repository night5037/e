package music

import "github.com/night5037/e/internal/commands/api"

type Song struct{}

func (Song) Spec() api.Spec {
	return api.Spec{
		Number: 136, Category: api.CategoryMusic,
		Name: "song", Aliases: []string{"fm", "np", "lastfm"},
		Pattern: "[@user]",
		Purpose: "Show the current or most recent track.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Song) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
