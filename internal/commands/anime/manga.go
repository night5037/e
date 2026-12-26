package anime

import "github.com/night5037/e/internal/commands/api"

type Manga struct{}

func (Manga) Spec() api.Spec {
	return api.Spec{
		Number: 181, Category: api.CategoryAnime,
		Name: "manga", Aliases: []string{},
		Pattern: "<title>",
		Purpose: "Look up manga publication status and volume count.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 8, UserSeconds: 20,
	}
}

func (Manga) Execute(c api.Context) (string, string) {
	return c.Anime(), ""
}
