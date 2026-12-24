// Package preview describes the first release without connecting to Twitch.
package preview

import "strings"

const (
	Channel       = "yourragegaming"
	BroadcasterID = "36926489"
	Prefix        = "~"
)

type entry struct {
	name, alias, args, description string
}

// Names here document the design. Listing an entry never enables a handler.
var catalog = [...]entry{
	{"commands", "help", "[command]", "Show the starter list or inspect one command."},
	{"ping", "", "", "Check the local preview."},
	{"afk", "away", "[reason]", "Set a public away status."},
	{"gn", "goodnight", "[note]", "Set a goodnight status until you return."},
	{"rafk", "", "", "Restore a status within 60 seconds of an accidental return."},
	{"remind", "remindme", "<duration> <note>", "Plan a personal timer. Chat input is public."},
	{"reminders", "myreminders", "[page]", "List your pending reminder IDs and due times."},
	{"unset", "cancel", "<id>", "Cancel a reminder you own."},
	{"block", "", "<@user> <feature>", "Block targeted bot interactions."},
	{"unblock", "", "<@user> <feature>", "Remove a block while keeping opt-outs."},
	{"optout", "", "<feature>", "Turn off a targeted interaction."},
	{"optin", "", "<feature>", "Enable a feature while keeping blocks."},
}

func describe(name string) string {
	name = strings.ToLower(strings.TrimPrefix(name, Prefix))
	for _, cmd := range catalog {
		if cmd.name == name || (cmd.alias != "" && cmd.alias == name) {
			label := Prefix + cmd.name
			if cmd.args != "" {
				label += " " + cmd.args
			}
			if cmd.alias != "" {
				label += " (" + Prefix + cmd.alias + ")"
			}
			return label + " — " + cmd.description
		}
	}
	return ""
}

// Reply only handles synthetic input. Neither user-provided text nor command
// arguments are copied into the response.
func Reply(line string) string {
	if len(line) > 2048 || !strings.HasPrefix(line, Prefix) || strings.ContainsAny(line, "\r\n") {
		return ""
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	switch strings.ToLower(fields[0]) {
	case "~ping":
		if len(fields) == 1 {
			return "Pong! Local preview only."
		}
	case "~commands", "~help":
		if len(fields) == 1 {
			names := make([]string, 0, len(catalog))
			for _, cmd := range catalog {
				names = append(names, Prefix+cmd.name)
			}
			return "Starter command catalog — " + strings.Join(names, " ")
		}
		if len(fields) == 2 {
			return describe(fields[1])
		}
	}
	return ""
}

// Catalog returns descriptions in display order without exposing the registry.
func Catalog() []string {
	out := make([]string, 0, len(catalog))
	for _, item := range catalog {
		out = append(out, describe(item.name))
	}
	return out
}

// EnabledReply checks canonical feature switches before evaluating a command.
func EnabledReply(line string, ping, help bool) string {
	if len(line) > 2048 {
		return ""
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	switch strings.ToLower(fields[0]) {
	case "~ping":
		if !ping {
			return ""
		}
	case "~help", "~commands":
		if !help {
			return ""
		}
	}
	return Reply(line)
}
