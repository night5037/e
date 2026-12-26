package anime

import "github.com/night5037/e/internal/commands/api"

type Anime struct{}

func (Anime) Spec() api.Spec {
	return api.Spec{
		Number: 180, Category: api.CategoryAnime,
		Name: "anime", Aliases: []string{},
		Pattern: "<title>",
		Purpose: "Look up anime format, year and episode count.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 8, UserSeconds: 20,
	}
}

func (Anime) Execute(c api.Context) (string, string) {
	return c.Anime(), ""
}
