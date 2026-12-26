package language

import "github.com/night5037/e/internal/commands/api"

type Antonyms struct{}

func (Antonyms) Spec() api.Spec {
	return api.Spec{
		Number: 194, Category: api.CategoryLanguage,
		Name: "antonyms", Aliases: []string{"ant"},
		Pattern: "<word>",
		Purpose: "Return listed opposite words.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Antonyms) Execute(c api.Context) (string, string) {
	return c.Language(), ""
}
