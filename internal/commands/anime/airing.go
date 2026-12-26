package anime

import "github.com/night5037/e/internal/commands/api"

type Airing struct{}

func (Airing) Spec() api.Spec {
	return api.Spec{
		Number: 182, Category: api.CategoryAnime,
		Name: "airing", Aliases: []string{},
		Pattern: "<anime>",
		Purpose: "Check the next listed anime episode date.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 8, UserSeconds: 20,
	}
}

func (Airing) Execute(c api.Context) (string, string) {
	return c.Anime(), ""
}
