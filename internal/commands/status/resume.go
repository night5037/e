package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type Resume struct{}

func (Resume) Spec() api.Spec {
	return api.Spec{
		Number: 18, Category: api.CategoryStatus,
		Name: "resume", Aliases: []string{},
		Pattern: "",
		Purpose: "End your temporary quiet period.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Resume) Execute(c api.Context) (string, string) {
	return c.Away.Resume(c.User, c.Now), ""
}
