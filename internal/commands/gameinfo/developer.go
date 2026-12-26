package gameinfo

import "github.com/night5037/e/internal/commands/api"

type Developer struct{}

func (Developer) Spec() api.Spec {
	return api.Spec{
		Number: 187, Category: api.CategoryGaming,
		Name: "developer", Aliases: []string{},
		Pattern: "<title>",
		Purpose: "Find the credited game developer.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Developer) Execute(c api.Context) (string, string) {
	return c.GameInfo(), ""
}
