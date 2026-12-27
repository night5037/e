package assistant

import "github.com/night5037/e/internal/commands/api"

type Ask struct{}

func (Ask) Spec() api.Spec {
	return api.Spec{
		Number: 244, Category: api.CategoryAI,
		Name: "ask", Aliases: []string{},
		Pattern: "<YRG question>",
		Purpose: "Answer from approved cards.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Ask) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
