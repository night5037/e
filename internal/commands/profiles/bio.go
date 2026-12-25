package profiles

import "github.com/night5037/e/internal/commands/api"

type Bio struct{}

func (Bio) Spec() api.Spec {
	return api.Spec{
		Number: 41, Category: api.CategoryProfiles,
		Name: "bio", Aliases: []string{},
		Pattern: "<text>",
		Purpose: "Set a short public profile introduction.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 30,
	}
}

func (Bio) Execute(c api.Context) (string, string) {
	return c.Social()
}
