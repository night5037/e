package privacy

import "github.com/night5037/e/internal/commands/api"

type MyData struct{}

func (MyData) Spec() api.Spec {
	return api.Spec{
		Number: 35, Category: api.CategoryPrivacy,
		Name: "mydata", Aliases: []string{},
		Pattern: "",
		Purpose: "Explain how to get a private copy of saved data.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 20,
	}
}

func (MyData) Execute(c api.Context) (string, string) {
	return c.Privacy()
}
