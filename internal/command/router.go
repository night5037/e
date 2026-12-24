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
	"unicode"
	"unicode/utf8"
)

const Prefix = "~"

//go:embed catalog.json
var catalog []byte

type Spec struct {
	Name          string   `json:"command"`
	Aliases       []string `json:"aliases"`
	Pattern       string   `json:"arguments"`
	Purpose       string   `json:"purpose"`
	Stage         string   `json:"stage"`
	Mode          string   `json:"mode"`
	Access        string   `json:"access"`
	GlobalSeconds int      `json:"global_s"`
	UserSeconds   int      `json:"user_s"`
}

func (s Spec) Syntax() string {
	if s.Pattern == "" {
		return Prefix + s.Name
	}
	return Prefix + s.Name + " " + s.Pattern
}

func (s Spec) Describe() string {
	label := s.Syntax()
	if len(s.Aliases) > 0 {
		label += " (" + Prefix + strings.Join(s.Aliases, ", "+Prefix) + ")"
	}
	return label + " — " + s.Purpose
}

type registry struct {
	entries  []Spec
	triggers map[string]int
}

func buildRegistry(raw []byte) (registry, error) {
	r := registry{triggers: make(map[string]int)}
	if err := json.Unmarshal(raw, &r.entries); err != nil {
		return registry{}, err
	}
	for i, s := range r.entries {
		if s.Purpose == "" || s.Stage == "" || s.Access == "" || s.Mode == "" || s.GlobalSeconds < 0 || s.UserSeconds < 0 {
			return registry{}, fmt.Errorf("invalid command specification at row %d", i+1)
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
	r, err := buildRegistry(catalog)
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

func StarterNames() []string {
	var names []string
	for _, s := range index.entries {
		if s.Stage == "First 12" {
			names = append(names, Prefix+s.Name)
		}
	}
	return names
}

func Directory(starterOnly bool) []string {
	var out []string
	for _, s := range index.entries {
		if !starterOnly || s.Stage == "First 12" {
			out = append(out, s.Describe())
		}
	}
	return out
}

type Input struct {
	ID, DeliveryID, UserID, Text string
}

type Request struct {
	ID, DeliveryID, UserID string
	Command                Spec
	Args                   []string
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
	return Request{in.ID, in.DeliveryID, in.UserID, spec, args}, nil
}

type Handler func(context.Context, Request) (string, error)
type Router struct{ handlers map[string]Handler }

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

// Dispatch returns the parsed request for local inspection. Do not log Args.
func (r Router) Dispatch(ctx context.Context, in Input) (Request, string, error) {
	if err := ctx.Err(); err != nil {
		return Request{}, "", err
	}
	req, err := Parse(in)
	if err != nil {
		return req, "", err
	}
	h := r.handlers[req.Command.Name]
	if h == nil {
		return req, "", ErrPlanned
	}
	reply, err := h(ctx, req)
	if err != nil {
		return req, "", err
	}
	return req, reply, nil
}

// Consume runs on the consumer side of the bounded EventSub queue. A local
// sink receives only successful replies, never raw input or usage errors.
// No production caller starts this worker until access policies are in place.
func (r Router) Consume(ctx context.Context, queue <-chan Input, sink func(context.Context, string) error) error {
	if queue == nil || sink == nil {
		return errors.New("missing command queue or sink")
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case in, ok := <-queue:
			if !ok {
				return ctx.Err()
			}
			_, reply, err := r.Dispatch(ctx, in)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			switch err {
			case ErrUnknown, ErrUsage, ErrPlanned, ErrDisabled:
				continue
			case nil:
				if reply != "" {
					if err := sink(ctx, reply); err != nil {
						return err
					}
				}
			default:
				return err
			}
		}
	}
}
