// Package cli implements the clinance command-line interface.
//
// This file defines the programmatic CLI model: tool and argument metadata,
// the tool registry, and usage helpers. Help output and command handling are
// derived from these definitions so new tools can be added consistently.
package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/dev-andreas/clinance/internal/simulation"
)

// Tool defines a CLI tool that can be listed and executed.
type Tool struct {
	Name        string
	Summary     string
	Description string
	Args        []ArgSpec
	Run         func(values map[string]string) (simulation.CapitalProjectionResult, Format, error)
}

// ArgSpec describes a single argument in a programmatic, help-friendly way.
// Help text is rendered from these fields (not hardcoded per tool).
type ArgSpec struct {
	Name          string         // internal key / flag name (kebab-case)
	DisplayName   string         // human-facing name
	Description   string         // plain-language description
	Required      bool           // whether the user must provide it
	Default       string         // default value shown to user; empty means no default
	FormatOptions []FormatOption // accepted input shapes, explained in plain language
	Examples      []string       // example values (not the only accepted forms)
}

// FormatOption explains one accepted input shape.
type FormatOption struct {
	Form    string
	Meaning string
}

// RequiredArgs returns required args in declaration order.
func (t Tool) RequiredArgs() []ArgSpec {
	out := make([]ArgSpec, 0, len(t.Args))
	for _, a := range t.Args {
		if a.Required {
			out = append(out, a)
		}
	}
	return out
}

// OptionalArgs returns optional args in declaration order.
func (t Tool) OptionalArgs() []ArgSpec {
	out := make([]ArgSpec, 0, len(t.Args))
	for _, a := range t.Args {
		if !a.Required {
			out = append(out, a)
		}
	}
	return out
}

// Arg returns an arg spec by name.
func (t Tool) Arg(name string) (ArgSpec, bool) {
	for _, a := range t.Args {
		if a.Name == name {
			return a, true
		}
	}
	return ArgSpec{}, false
}

// Registry holds available tools.
type Registry struct {
	tools []Tool
	index map[string]Tool
}

func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{index: map[string]Tool{}}
	for _, t := range tools {
		r.tools = append(r.tools, t)
		r.index[t.Name] = t
	}
	return r
}

func (r *Registry) Tools() []Tool {
	out := make([]Tool, len(r.tools))
	copy(out, r.tools)
	return out
}

func (r *Registry) Lookup(name string) (Tool, bool) {
	t, ok := r.index[name]
	return t, ok
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.tools))
	for _, t := range r.tools {
		names = append(names, t.Name)
	}
	sort.Strings(names)
	return names
}

// UsageLine returns a short usage line for a tool.
func (t Tool) UsageLine(program string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s", program, t.Name)
	for _, a := range t.RequiredArgs() {
		fmt.Fprintf(&b, " --%s <%s>", a.Name, argPlaceholder(a))
	}
	for _, a := range t.OptionalArgs() {
		fmt.Fprintf(&b, " [--%s <%s>]", a.Name, argPlaceholder(a))
	}
	return b.String()
}

func argPlaceholder(a ArgSpec) string {
	// Use a compact placeholder derived from the display name.
	p := strings.ToLower(a.DisplayName)
	p = strings.ReplaceAll(p, " ", "-")
	p = strings.ReplaceAll(p, "(", "")
	p = strings.ReplaceAll(p, ")", "")
	return p
}
