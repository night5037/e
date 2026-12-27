package achievements

import "github.com/night5037/e/internal/commands/api"

type Achievements struct{}

func (Achievements) Spec() api.Spec {
	return api.Spec{
		Number: 60, Category: api.CategoryAchievements,
		Name: "achievements", Aliases: []string{},
		Pattern: "[page]",
		Purpose: "Show your unlocked community milestones.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 3, UserSeconds: 15,
	}
}

func (Achievements) Execute(c api.Context) (string, string) {
	return c.Awards(), ""
}
