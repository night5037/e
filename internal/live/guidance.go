package live

import (
	"context"
	"fmt"
	"strings"

	"github.com/night5037/e/internal/command"
)

// Redirect to ordinary, rate-limited public help. Never include the viewer's
// arguments or consult another viewer's preferences to generate guidance.
func (c *Chat) guide(ctx context.Context, in command.Input) string {
	r, err := command.LiveParse(in)
	s := r.Command
	if !allowed(s.Name) || s.Access == "Owner" {
		return in.Text
	}
	help := "-help " + s.Name
	if err == command.ErrUsage && len(strings.Fields(in.Text)) == 1 {
		return help
	}
	if err != nil || s.Access != "Opt-in" || s.Category == "Reminders" || strings.HasPrefix(s.Pattern, "<@user>") || (len(r.Args) > 0 && strings.HasPrefix(s.Pattern, "[@user]") && strings.HasPrefix(r.Args[0], "@")) {
		return in.Text
	}
	if ok, e := c.people.Allowed(ctx, in.UserID, in.UserID, s.Name, true); e == nil && !ok {
		return help
	}
	return in.Text
}

func guidance(s command.Spec) string {
	if !allowed(s.Name) {
		if s.Stage == "Preview" {
			return "-" + s.Name + " is desktop only."
		}
		return "-" + s.Name + " is not available yet."
	}
	s = command.LiveSpec(s)
	text := s.Describe()
	if s.Access == "Opt-in" {
		switch s.Category {
		case "AI":
			text += " • Re-enable with -optin ai"
		case "Profiles", "Achievements":
			text += " • Re-enable with -optin profile"
		case "Stats":
			text += " • Re-enable with -optin stats"
		case "Cookies":
			text += " • Re-enable with -optin cookies"
		case "Reminders":
			text += " • Recipients can disable incoming reminders"
		}
	}
	if s.Name == "optin" {
		text += " • Use all or a command name, e.g. -optin linecount. Use incoming for reminders."
	}
	if s.Mode != "Both" {
		text += " • " + string(s.Mode) + " only"
	}
	if s.Access == "Owner" {
		text += " • Owner only"
	}
	return text + fmt.Sprintf(" • Cooldown %ds per user, %ds shared", s.UserSeconds, s.GlobalSeconds)
}
