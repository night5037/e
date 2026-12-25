package privacy

import (
	"github.com/night5037/e/internal/commands/api"
)

type Unblock struct{}

func (Unblock) Spec() api.Spec {
	return api.Spec{
		Number: 10, Category: api.CategoryPrivacy,
		Name: "unblock", Aliases: []string{},
		Pattern: "<@user> <feature>",
		Purpose: "Remove your chosen block without changing opt-outs.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (Unblock) Execute(c api.Context) (string, string) {
	return c.Preference()
}
