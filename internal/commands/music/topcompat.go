package music

import "github.com/night5037/e/internal/commands/api"

type TopCompat struct{}

func (TopCompat) Spec() api.Spec {
	return api.Spec{
		Number: 145, Category: api.CategoryMusic,
		Name: "topcompat", Aliases: []string{"musicmatch"},
		Pattern: "[period]",
		Purpose: "Find your strongest shared-artist match among volunteers.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (TopCompat) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
