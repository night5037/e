package anime

import "github.com/night5037/e/internal/commands/api"

type Studio struct{}

func (Studio) Spec() api.Spec {
	return api.Spec{
		Number: 183, Category: api.CategoryAnime,
		Name: "studio", Aliases: []string{},
		Pattern: "<anime>",
		Purpose: "Find the main animation studio.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 8, UserSeconds: 20,
	}
}

func (Studio) Execute(c api.Context) (string, string) {
	return c.Anime(), ""
}
