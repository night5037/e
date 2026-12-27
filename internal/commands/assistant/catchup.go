package assistant

import "github.com/night5037/e/internal/commands/api"

type Catchup struct{}

func (Catchup) Spec() api.Spec {
	return api.Spec{
		Number: 248, Category: api.CategoryAI,
		Name: "catchup", Aliases: []string{},
		Pattern: "[minutes]",
		Purpose: "Recap approved public event notes.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Catchup) Execute(c api.Context) (string, string) {
	return c.Assistant(), ""
}
