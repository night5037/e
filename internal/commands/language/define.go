package language

import "github.com/night5037/e/internal/commands/api"

type Define struct{}

func (Define) Spec() api.Spec {
	return api.Spec{
		Number: 192, Category: api.CategoryLanguage,
		Name: "define", Aliases: []string{"dict"},
		Pattern: "<word>",
		Purpose: "Give a short English definition.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Define) Execute(c api.Context) (string, string) {
	return c.Language(), ""
}
