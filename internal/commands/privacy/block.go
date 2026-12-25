package privacy

import (
	"github.com/night5037/e/internal/commands/api"
)

type Block struct{}

func (Block) Spec() api.Spec {
	return api.Spec{
		Number: 9, Category: api.CategoryPrivacy,
		Name: "block", Aliases: []string{},
		Pattern: "<@user> <feature>",
		Purpose: "Prevent targeting by a user for a feature or all features.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Block) Execute(c api.Context) (string, string) {
	return c.Preference()
}
