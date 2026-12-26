package history

import "github.com/night5037/e/internal/commands/api"

type Downtime struct{}

func (Downtime) Spec() api.Spec {
	return api.Spec{
		Number: 91, Category: api.CategoryStreamHistory,
		Name: "downtime", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Time since the last recorded stream ended.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Downtime) Execute(c api.Context) (string, string) {
	return c.History(), ""
}
