package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type AFK struct{}

func (AFK) Spec() api.Spec {
	return api.Spec{
		Number: 3, Category: api.CategoryStatus,
		Name: "afk", Aliases: []string{"away"},
		Pattern: "[reason]",
		Purpose: "Mark yourself away until ordinary chat resumes. Respond once to a direct mention.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 5,
	}
}

func (AFK) Execute(c api.Context) (string, string) {
	return c.Away.Set(c.User, "afk", c.Arg(0), c.Now), ""
}
