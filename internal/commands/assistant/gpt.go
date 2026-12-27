package assistant

import "github.com/night5037/e/internal/commands/api"

type GPT struct{}

func (GPT) Spec() api.Spec {
	return api.Spec{
		Number: 243, Category: api.CategoryAI,
		Name: "gpt", Aliases: []string{},
		Pattern: "<question>",
		Purpose: "Ask about YRG, chat terms or arithmetic.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (GPT) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
