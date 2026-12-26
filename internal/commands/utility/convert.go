package utility

import "github.com/night5037/e/internal/commands/api"

type Convert struct{}

func (Convert) Spec() api.Spec {
	return api.Spec{
		Number: 199, Category: api.CategoryUtilities,
		Name: "convert", Aliases: []string{},
		Pattern: "<value> <from> <to>",
		Purpose: "Convert compatible units.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 3, UserSeconds: 8,
	}
}

func (Convert) Execute(c api.Context) (string, string) {
	return c.Utility(), ""
}
