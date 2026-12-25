package privacy

import "github.com/night5037/e/internal/commands/api"

type Privacy struct{}

func (Privacy) Spec() api.Spec {
	return api.Spec{
		Number: 34, Category: api.CategoryPrivacy,
		Name: "privacy", Aliases: []string{},
		Pattern: "",
		Purpose: "Explain how to control saved bot data.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 20,
	}
}

func (Privacy) Execute(c api.Context) (string, string) {
	return c.Privacy()
}
