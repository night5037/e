package profiles

import "github.com/night5037/e/internal/commands/api"

type ClearBio struct{}

func (ClearBio) Spec() api.Spec {
	return api.Spec{
		Number: 42, Category: api.CategoryProfiles,
		Name: "clearbio", Aliases: []string{},
		Pattern: "",
		Purpose: "Remove your public introduction.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (ClearBio) Execute(c api.Context) (string, string) {
	return c.Social()
}
