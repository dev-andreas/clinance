// This file renders command-line help text.
// It generates the tool list and per-tool argument documentation from tool
// metadata so required/optional flags, defaults, and formats stay in sync.
package cli

import (
	"fmt"
	"io"
	"strings"
)

const programName = "clinance"

// WriteToolList writes a plain-language overview of all available tools.
func WriteToolList(w io.Writer, reg *Registry) {
	fmt.Fprintln(w, "clinance - a command-line tool for savings and withdrawal calculations")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintf(w, "  %s <tool> [arguments]\n", programName)
	fmt.Fprintf(w, "  %s help\n", programName)
	fmt.Fprintf(w, "  %s help <tool>\n", programName)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Available tools:")
	for _, t := range reg.Tools() {
		fmt.Fprintf(w, "  %-12s %s\n", t.Name, t.Summary)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "To see the arguments for a tool, run:")
	fmt.Fprintf(w, "  %s help <tool>\n", programName)
}

// WriteToolHelp writes detailed help for one tool, derived from its ArgSpec.
func WriteToolHelp(w io.Writer, t Tool) {
	fmt.Fprintf(w, "Tool: %s\n", t.Name)
	fmt.Fprintln(w)
	fmt.Fprintln(w, t.Summary)
	if t.Description != "" {
		fmt.Fprintln(w)
		fmt.Fprintln(w, t.Description)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintf(w, "  %s\n", t.UsageLine(programName))
	fmt.Fprintln(w)

	required := t.RequiredArgs()
	optional := t.OptionalArgs()

	if len(required) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Required arguments:")
		for _, a := range required {
			writeArgHelp(w, a)
		}
	}
	if len(optional) > 0 {
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Optional arguments:")
		for _, a := range optional {
			writeArgHelp(w, a)
		}
	}
}

func writeArgHelp(w io.Writer, a ArgSpec) {
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  --%s\n", a.Name)
	fmt.Fprintf(w, "    Name: %s\n", a.DisplayName)
	fmt.Fprintf(w, "    Meaning: %s\n", a.Description)
	if a.Required {
		fmt.Fprintln(w, "    Required: yes")
	} else {
		fmt.Fprintln(w, "    Required: no")
	}
	if a.Default != "" {
		fmt.Fprintf(w, "    Default: %s\n", a.Default)
	} else {
		fmt.Fprintln(w, "    Default: none (a value is required)")
	}
	if len(a.FormatOptions) > 0 {
		fmt.Fprintln(w, "    Accepted formats:")
		for _, fo := range a.FormatOptions {
			fmt.Fprintf(w, "      - %s: %s\n", fo.Form, fo.Meaning)
		}
	}
	if len(a.Examples) > 0 {
		fmt.Fprintf(w, "    Examples: %s\n", strings.Join(a.Examples, ", "))
	}
}
