package music

import "github.com/night5037/e/internal/commands/api"

type Plays struct{}

func (Plays) Spec() api.Spec {
	return api.Spec{
		Number: 138, Category: api.CategoryMusic,
		Name: "plays", Aliases: []string{},
		Pattern: "<artist> [@user]",
		Purpose: "Count plays of a named artist.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (Plays) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
