package music

import "github.com/night5037/e/internal/commands/api"

type WhoKnows struct{}

func (WhoKnows) Spec() api.Spec {
	return api.Spec{
		Number: 140, Category: api.CategoryMusic,
		Name: "whoknows", Aliases: []string{"wk"},
		Pattern: "<artist>",
		Purpose: "Rank up to three participating listeners for an artist.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (WhoKnows) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
