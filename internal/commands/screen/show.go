package screen

import "github.com/night5037/e/internal/commands/api"

type Show struct{}

func (Show) Spec() api.Spec {
	return api.Spec{
		Number: 174, Category: api.CategoryTV,
		Name: "show", Aliases: []string{"tv"},
		Pattern: "<title>",
		Purpose: "Find a TV series and its premiere year.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Show) Execute(c api.Context) (string, string) {
	return c.Screen(), ""
}
