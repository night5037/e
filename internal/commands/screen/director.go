package screen

import "github.com/night5037/e/internal/commands/api"

type Director struct{}

func (Director) Spec() api.Spec {
	return api.Spec{
		Number: 179, Category: api.CategoryMovies,
		Name: "director", Aliases: []string{},
		Pattern: "<film> [year]",
		Purpose: "Find credited film directors.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Director) Execute(c api.Context) (string, string) {
	return c.Screen(), ""
}
