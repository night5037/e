package emotes

import "github.com/night5037/e/internal/commands/api"

type Franker struct{}

func (Franker) Spec() api.Spec {
	return api.Spec{
		Number: 122, Category: api.CategoryEmotes,
		Name: "ffz", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List up to five primary FrankerFaceZ emotes.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (Franker) Execute(c api.Context) (string, string) {
	return c.Franker(), ""
}
