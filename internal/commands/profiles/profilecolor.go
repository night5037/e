package profiles

import "github.com/night5037/e/internal/commands/api"

type ProfileColor struct{}

func (ProfileColor) Spec() api.Spec {
	return api.Spec{
		Number: 45, Category: api.CategoryProfiles,
		Name: "profilecolor", Aliases: []string{},
		Pattern: "<hex>",
		Purpose: "Select a color for your website profile.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 2, UserSeconds: 10,
	}
}

func (ProfileColor) Execute(c api.Context) (string, string) {
	return c.Social()
}
