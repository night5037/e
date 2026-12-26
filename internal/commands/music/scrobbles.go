package music

import "github.com/night5037/e/internal/commands/api"

type Scrobbles struct{}

func (Scrobbles) Spec() api.Spec {
	return api.Spec{
		Number: 137, Category: api.CategoryMusic,
		Name: "scrobbles", Aliases: []string{},
		Pattern: "[@user]",
		Purpose: "Count plays recorded on a linked profile.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Scrobbles) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
