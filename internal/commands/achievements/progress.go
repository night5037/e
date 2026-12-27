package achievements

import "github.com/night5037/e/internal/commands/api"

type Progress struct{}

func (Progress) Spec() api.Spec {
	return api.Spec{
		Number: 61, Category: api.CategoryAchievements,
		Name: "progress", Aliases: []string{},
		Pattern: "<achievement>",
		Purpose: "Check progress toward a listed milestone.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 15,
	}
}

func (Progress) Execute(c api.Context) (string, string) {
	return c.Awards(), ""
}
