// Package command resolves chat triggers and parses arguments before dispatch.
// A catalog entry alone never grants access or enables an action.
package command

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/night5037/e/internal/commands"
	"github.com/night5037/e/internal/commands/api"
)

//go:generate go run ../../cmd/catalog
const Prefix = api.Prefix

type Spec = api.Spec

//go:embed planned.json
var planned []byte

type registry struct {
	entries  []Spec
	triggers map[string]int
	active   map[string]api.Command
}

func buildRegistry(raw []byte, active []api.Command) (registry, error) {
	r := registry{triggers: make(map[string]int)}
	if err := json.Unmarshal(raw, &r.entries); err != nil {
		return registry{}, err
	}
	if r.entries == nil {
		return registry{}, errors.New("missing planned directory")
	}
	for _, s := range r.entries {
		if s.Stage != api.Planned && s.Stage != api.Review {
			return registry{}, fmt.Errorf("invalid unimplemented stage for %q", s.Name)
		}
	}
	r.active = make(map[string]api.Command)
	for _, cmd := range active {
		if cmd == nil {
			return registry{}, errors.New("nil command")
		}
		spec := cmd.Spec()
		spec.Stage = api.Preview
		r.entries = append(r.entries, spec)
		r.active[spec.Name] = cmd
	}
	slices.SortFunc(r.entries, func(a, b Spec) int { return a.Number - b.Number })
	for i, s := range r.entries {
		if s.Number != i+1 || s.Purpose == "" || s.Category == "" || s.GlobalSeconds < 0 || s.UserSeconds < 0 {
			return registry{}, fmt.Errorf("invalid command specification at row %d", i+1)
		}
		switch s.Access {
		case api.Anyone, api.Self, api.Owner, api.OptIn:
		default:
			return registry{}, fmt.Errorf("invalid permission for %q", s.Name)
		}
		switch s.Mode {
		case api.Both, api.Offline, api.Live:
		default:
			return registry{}, fmt.Errorf("invalid mode for %q", s.Name)
		}
		for _, key := range append([]string{s.Name}, s.Aliases...) {
			_, exists := r.triggers[key]
			if exists || key == "" || normalize(key) != key || key == "rem" {
				return registry{}, fmt.Errorf("invalid, reserved or duplicate command %q", key)
			}
			r.triggers[key] = i
		}
	}
	if len(r.entries) == 0 {
		return registry{}, errors.New("empty command catalog")
	}
	return r, nil
}

var index = func() registry {
	r, err := buildRegistry(planned, commands.Active())
	if err != nil {
		panic(err)
	}
	return r
}()

func normalize(name string) string {
	for _, c := range name {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return ""
		}
	}
	return strings.ToLower(name)
}

func Lookup(name string) (Spec, bool) {
	i, ok := index.triggers[normalize(name)]
	if !ok {
		return Spec{}, false
	}
	s := index.entries[i]
	s.Aliases = slices.Clone(s.Aliases)
	return s, true
}

func Implementation(name string) (api.Command, bool) {
	cmd, ok := index.active[name]
	return cmd, ok
}

func Specs() []Spec {
	result := slices.Clone(index.entries)
	for i := range result {
		result[i].Aliases = slices.Clone(result[i].Aliases)
	}
	return result
}

func ActiveNames() []string {
	var names []string
	for _, s := range index.entries {
		if s.Stage == api.Preview {
			names = append(names, Prefix+s.Name)
		}
	}
	return names
}

// Specs are immutable after startup. Dashboard polls only need independent
// slice headers and backing arrays. Description strings can be shared.
var allDescriptions = descriptions(false)
var activeDescriptions = descriptions(true)

func Directory(activeOnly bool) []string {
	if activeOnly {
		return slices.Clone(activeDescriptions)
	}
	return slices.Clone(allDescriptions)
}
func descriptions(activeOnly bool) []string {
	var out []string
	for _, s := range index.entries {
		if !activeOnly || s.Stage == api.Preview {
			out = append(out, s.Describe())
		}
	}
	return out
}

type Input struct {
	ID, DeliveryID, UserID, Text, Login string
	Received                            time.Time
	Generation                          uint64
}

type Request struct {
	ID, DeliveryID, UserID, Login string
	// SubjectID is the affected account. PeerID identifies the other party
	// for self-owned block settings. Neither comes directly from chat text.
	SubjectID, PeerID string
	Command           Spec
	Args              []string
}

var (
	ErrUnknown  = errors.New("no command recognized")
	ErrUsage    = errors.New("invalid command arguments")
	ErrPlanned  = errors.New("no handler registered")
	ErrDisabled = errors.New("handler disabled")
)

// Parse accepts a single initial ASCII command. Only the trigger is folded.
// On ErrUsage the caller may display the trusted syntax, never the input.
func Parse(in Input) (Request, error) {
	line := in.Text
	if len(line) > 2048 || !utf8.ValidString(line) || !strings.HasPrefix(line, Prefix) ||
		strings.IndexFunc(line, func(r rune) bool { return (r != '\t' && unicode.IsControl(r)) || r == '\u2028' || r == '\u2029' }) >= 0 {
		return Request{}, ErrUnknown
	}
	name, tail := line[len(Prefix):], ""
	if i := strings.IndexFunc(name, unicode.IsSpace); i >= 0 {
		name, tail = name[:i], strings.TrimSpace(name[i:])
	}
	spec, ok := Lookup(name)
	if !ok {
		return Request{}, ErrUnknown
	}
	args, ok := parseArgs(spec.Name, spec.Pattern, tail)
	if !ok {
		return Request{Command: spec}, ErrUsage
	}
	return Request{ID: in.ID, Login: in.Login, DeliveryID: in.DeliveryID, UserID: in.UserID, Command: spec, Args: args}, nil
}

type Handler func(context.Context, Request) (string, error)
type Router struct {
	handlers map[string]Handler
	live     bool
}

// New requires canonical registration so aliases can never bypass a switch.
func New(handlers map[string]Handler) (Router, error) {
	r := Router{handlers: make(map[string]Handler, len(handlers))}
	for k, h := range handlers {
		s, ok := Lookup(k)
		if !ok || s.Name != k || h == nil {
			return Router{}, fmt.Errorf("invalid handler key %q", k)
		}
		r.handlers[k] = h
	}
	return r, nil
}

// Resolve does not invoke the handler. Chat workers must authorize first.
func (r Router) Resolve(in Input) (Request, Handler, error) {
	parse := Parse
	if r.live {
		parse = LiveParse
	}
	req, err := parse(in)
	if err != nil {
		return req, nil, err
	}
	h := r.handlers[req.Command.Name]
	if h == nil {
		return req, nil, ErrPlanned
	}
	return req, h, nil
}

// Dispatch is for the isolated local preview. EventSub uses policy.Worker.
func (r Router) Dispatch(ctx context.Context, in Input) (Request, string, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, "", err
	}
	req, h, err := r.Resolve(in)
	if err != nil {
		return req, "", err
	}
	reply, err := h(ctx, req)
	if err != nil {
		return req, "", err
	}
	return req, reply, nil
}
