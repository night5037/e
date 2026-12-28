package archive

import "github.com/night5037/e/internal/commands/api"

type LoreSubmit struct{}

func (LoreSubmit) Spec() api.Spec {
	return api.Spec{
		Number: 257, Category: api.CategoryYRG, Name: "loresubmit", Aliases: []string{"submitlore"},
		Purpose: "Open the YRG lore submission form. Include the year, topic, story and a public source for review.",
		Mode:    api.Both, Access: api.Anyone, UserSeconds: 3,
	}
}

const LoreFormReply = "Submit YRG lore for review → https://ragegpt-production.up.railway.app/#submit-lore • Include the year, topic, what happened and a public source. No login needed."

func (LoreSubmit) Execute(api.Context) (string, string) { return LoreFormReply, "" }
