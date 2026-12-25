package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type Back struct{}

func (Back) Spec() api.Spec {
	return api.Spec{
		Number: 14, Category: api.CategoryStatus,
		Name: "back", Aliases: []string{"return"},
		Pattern: "",
		Purpose: "Clear your current away status explicitly.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 2, UserSeconds: 5,
	}
}

func (Back) Execute(c api.Context) (string, string) {
	return c.Away.Back(c.User, c.Now), ""
}
