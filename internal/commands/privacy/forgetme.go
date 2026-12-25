package privacy

import "github.com/night5037/e/internal/commands/api"

type ForgetMe struct{}

func (ForgetMe) Spec() api.Spec {
	return api.Spec{
		Number: 36, Category: api.CategoryPrivacy,
		Name: "forgetme", Aliases: []string{},
		Pattern: "",
		Purpose: "Open the process for verified data deletion.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 30,
	}
}

func (ForgetMe) Execute(c api.Context) (string, string) {
	return c.Privacy()
}
