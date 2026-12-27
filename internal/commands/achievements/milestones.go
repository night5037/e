package achievements

import "github.com/night5037/e/internal/commands/api"

type Milestones struct{}

func (Milestones) Spec() api.Spec {
	return api.Spec{
		Number: 62, Category: api.CategoryAchievements,
		Name: "milestones", Aliases: []string{},
		Pattern: "[page]",
		Purpose: "List public achievement criteria.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 20,
	}
}

func (Milestones) Execute(c api.Context) (string, string) {
	return c.Awards(), ""
}
