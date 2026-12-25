package privacy

import (
	"github.com/night5037/e/internal/commands/api"
)

type OptIn struct{}

func (OptIn) Spec() api.Spec {
	return api.Spec{
		Number: 12, Category: api.CategoryPrivacy,
		Name: "optin", Aliases: []string{},
		Pattern: "<feature>",
		Purpose: "Enable a selected feature while retaining blocks.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (OptIn) Execute(c api.Context) (string, string) {
	return c.Preference()
}
