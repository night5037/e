// Package preview provides a read-only console and a simulated dashboard channel.
package preview

import (
	"context"
	"fmt"
	"strings"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/api"
	"github.com/night5037/e/internal/commands/general"
)

const (
	CommandDirectory = "https://ragegpt-production.up.railway.app/?view=all#commands"
	Channel          = "yourragegaming"
	BroadcasterID    = "36926489"
	Prefix           = command.Prefix
)

func Catalog() []string   { return command.Directory(true) }
func Directory() []string { return command.Directory(false) }

func describe(r command.Request, console bool) string {
	if len(r.Args) == 0 {
		return "Dashboard commands • Try -help -optin for details • " + CommandDirectory
	}
	s, ok := command.Lookup(strings.TrimPrefix(r.Args[0], Prefix))
	if !ok {
		return ""
	}
	if s.Access == api.Owner {
		return ""
	}
	if s.Stage != api.Preview {
		if s.Access != api.Anyone {
			return ""
		}
		return s.Describe() + " (" + string(s.Stage) + ")"
	}
	if !console {
		return fmt.Sprintf("%s · Cooldown %ds per user, %ds shared", s.Describe(), s.UserSeconds, s.GlobalSeconds)
	}
	if s.Name != "commands" && s.Name != "ping" {
		return s.Describe() + " (Dashboard only)"
	}
	return s.Describe()
}

func help(_ context.Context, r command.Request) (string, error) { return describe(r, true), nil }

func router(ping, commands bool) command.Router {
	disabled := func(context.Context, command.Request) (string, error) { return "", command.ErrDisabled }
	handlers := map[string]command.Handler{"commands": disabled, "ping": disabled}
	if commands {
		handlers["commands"] = help
	}
	if ping {
		handlers["ping"] = func(context.Context, command.Request) (string, error) {
			reply, _ := general.Ping{}.Execute(api.Context{})
			return reply, nil
		}
	}
	r, err := command.New(handlers)
	if err != nil {
		panic(err)
	}
	return r
}

var routes = map[[2]bool]command.Router{
	{false, false}: router(false, false), {false, true}: router(false, true),
	{true, false}: router(true, false), {true, true}: router(true, true),
}

// Try returns separate bot output and local-only diagnostics. Neither echoes
// user arguments. The console consumes only the reply.
func Try(ctx context.Context, line string, ping, commands bool) (reply, diagnostic string) {
	r, answer, err := routes[[2]bool{ping, commands}].Dispatch(ctx, command.Input{Text: line})
	switch err {
	case command.ErrUsage:
		return "", "Usage: " + r.Command.Syntax()
	case command.ErrPlanned:
		if r.Command.Stage == api.Preview {
			return "", "-" + r.Command.Name + " is available in the dashboard."
		}
		noun := "arguments"
		if len(r.Args) == 1 {
			noun = "argument"
		}
		return "", fmt.Sprintf("-%s | %d %s | Planned, no action taken", r.Command.Name, len(r.Args), noun)
	case command.ErrDisabled:
		return "", "-" + r.Command.Name + " is switched off."
	default:
		return answer, ""
	}
}

func Reply(line string) string {
	reply, _ := Try(context.Background(), line, true, true)
	return reply
}
