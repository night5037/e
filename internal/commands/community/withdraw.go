package community

import "github.com/night5037/e/internal/commands/api"

type Withdraw struct{}

func (Withdraw) Spec() api.Spec {
	return api.Spec{
		Number: 69, Category: api.CategoryCommunity,
		Name: "withdraw", Aliases: []string{},
		Pattern: "<id>",
		Purpose: "Remove your own pending suggestion.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 2, UserSeconds: 10,
	}
}

func (Withdraw) Execute(c api.Context) (string, string) {
	return c.Ideas(), ""
}
