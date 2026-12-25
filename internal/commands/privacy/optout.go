package privacy

import (
	"github.com/night5037/e/internal/commands/api"
)

type OptOut struct{}

func (OptOut) Spec() api.Spec {
	return api.Spec{
		Number: 11, Category: api.CategoryPrivacy,
		Name: "optout", Aliases: []string{},
		Pattern: "<feature>",
		Purpose: "Disable a feature and suppress matching pending interactions.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 0, UserSeconds: 2,
	}
}

func (OptOut) Execute(c api.Context) (string, string) {
	return c.Preference()
}
