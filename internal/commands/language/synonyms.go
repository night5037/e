package language

import "github.com/night5037/e/internal/commands/api"

type Synonyms struct{}

func (Synonyms) Spec() api.Spec {
	return api.Spec{
		Number: 193, Category: api.CategoryLanguage,
		Name: "synonyms", Aliases: []string{"syn"},
		Pattern: "<word>",
		Purpose: "Return up to three listed synonyms.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Synonyms) Execute(c api.Context) (string, string) {
	return c.Language(), ""
}
