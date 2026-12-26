package screen

import "github.com/night5037/e/internal/commands/api"

type Episode struct{}

func (Episode) Spec() api.Spec {
	return api.Spec{
		Number: 175, Category: api.CategoryTV,
		Name: "episode", Aliases: []string{},
		Pattern: "<series> <SxxExx>",
		Purpose: "Look up an episode title without spoilers.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Episode) Execute(c api.Context) (string, string) {
	return c.Screen(), ""
}
