package screen

import "github.com/night5037/e/internal/commands/api"

type Movie struct{}

func (Movie) Spec() api.Spec {
	return api.Spec{
		Number: 177, Category: api.CategoryMovies,
		Name: "movie", Aliases: []string{},
		Pattern: "<title> [year]",
		Purpose: "Find a film and its runtime.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Movie) Execute(c api.Context) (string, string) {
	return c.Screen(), ""
}
