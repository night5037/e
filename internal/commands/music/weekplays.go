package music

import "github.com/night5037/e/internal/commands/api"

type WeekPlays struct{}

func (WeekPlays) Spec() api.Spec {
	return api.Spec{
		Number: 147, Category: api.CategoryMusic,
		Name: "weekplays", Aliases: []string{},
		Pattern: "",
		Purpose: "Count your completed plays over seven days.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (WeekPlays) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}
