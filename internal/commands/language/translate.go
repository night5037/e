package language

import "github.com/night5037/e/internal/commands/api"

type Translate struct{}

func (Translate) Spec() api.Spec {
	return api.Spec{
		Number: 195, Category: api.CategoryLanguage,
		Name: "translate", Aliases: []string{"tr"},
		Pattern: "<language> <text>",
		Purpose: "Translate short public text into a target language.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Translate) Execute(c api.Context) (string, string) {
	return c.Language(), ""
}
