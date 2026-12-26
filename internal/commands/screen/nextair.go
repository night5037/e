package screen

import "github.com/night5037/e/internal/commands/api"

type NextAir struct{}

func (NextAir) Spec() api.Spec {
	return api.Spec{
		Number: 176, Category: api.CategoryTV,
		Name: "nextair", Aliases: []string{},
		Pattern: "<series>",
		Purpose: "Show the next scheduled episode.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (NextAir) Execute(c api.Context) (string, string) {
	return c.Screen(), ""
}
