package screen

import "github.com/night5037/e/internal/commands/api"

type Cast struct{}

func (Cast) Spec() api.Spec {
	return api.Spec{
		Number: 178, Category: api.CategoryMovies,
		Name: "cast", Aliases: []string{},
		Pattern: "<film> [year]",
		Purpose: "List up to three leading cast members.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Cast) Execute(c api.Context) (string, string) {
	return c.Screen(), ""
}
