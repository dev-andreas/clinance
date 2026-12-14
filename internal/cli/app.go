// This file provides CLI command dispatch and runtime orchestration.
// It resolves commands (help/tool execution), parses flags, checks required
// arguments, executes the selected tool, and writes results or errors.
package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// Run executes the CLI with the given arguments (excluding program name).
// It returns an exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	reg := NewDefaultRegistry()
	return runWithRegistry(reg, args, stdout, stderr)
}

func runWithRegistry(reg *Registry, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		WriteToolList(stdout, reg)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) == 1 {
			WriteToolList(stdout, reg)
			return 0
		}
		if len(args) > 2 {
			fmt.Fprintln(stderr, "Error: 'help' takes at most one tool name.")
			fmt.Fprintln(stderr)
			WriteToolList(stderr, reg)
			return 2
		}
		toolName := args[1]
		tool, ok := reg.Lookup(toolName)
		if !ok {
			fmt.Fprintf(stderr, "Error: unknown tool %q.\n\n", toolName)
			WriteToolList(stderr, reg)
			return 2
		}
		WriteToolHelp(stdout, tool)
		return 0
	}

	toolName := args[0]
	tool, ok := reg.Lookup(toolName)
	if !ok {
		// Maybe they asked for help in a different form
		if toolName == "list" {
			WriteToolList(stdout, reg)
			return 0
		}
		fmt.Fprintf(stderr, "Error: unknown tool %q.\n\n", toolName)
		WriteToolList(stderr, reg)
		return 2
	}

	// Parse flags for the tool.
	values, helpRequested, err := parseToolArgs(tool, args[1:])
	if helpRequested {
		WriteToolHelp(stdout, tool)
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "Error: %s\n\n", userFacingError(err))
		WriteToolHelp(stderr, tool)
		return 2
	}

	// Validate required args are present.
	missing := missingRequiredArgs(tool, values)
	if len(missing) > 0 {
		fmt.Fprintf(stderr, "Error: %s\n\n", userFacingError(invalidArg("missing required argument(s): %s", strings.Join(missing, ", "))))
		WriteToolHelp(stderr, tool)
		return 2
	}

	result, format, err := tool.Run(values)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %s\n", userFacingError(err))
		return 1
	}

	if err := Render(stdout, format, result); err != nil {
		fmt.Fprintf(stderr, "Error: the result could not be written to the output.\n")
		return 1
	}
	return 0
}

func parseToolArgs(tool Tool, args []string) (map[string]string, bool, error) {
	fs := flag.NewFlagSet(tool.Name, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // we print our own errors

	// Register flags based on spec.
	stringPtrs := map[string]*string{}
	for _, a := range tool.Args {
		p := new(string)
		stringPtrs[a.Name] = p
		fs.StringVar(p, a.Name, "", a.DisplayName)
	}
	// help flags
	var help bool
	fs.BoolVar(&help, "h", false, "show help")
	fs.BoolVar(&help, "help", false, "show help")

	// Reorder args is not needed; flag package stops at first non-flag by default.
	// But our CLI is flag-based so this is fine.
	if err := fs.Parse(args); err != nil {
		return nil, false, normalizeFlagError(tool, err)
	}
	if help {
		return nil, true, nil
	}
	// Reject unexpected positional args.
	if fs.NArg() > 0 {
		return nil, false, fmt.Errorf("%w: %s", ErrUnexpectedArguments, strings.Join(fs.Args(), " "))
	}

	values := map[string]string{}
	for name, p := range stringPtrs {
		if *p != "" {
			values[name] = *p
		}
	}
	return values, false, nil
}

func normalizeFlagError(tool Tool, err error) error {
	msg := err.Error()
	// flag package messages like "flag provided but not defined: -foo"
	// make them a bit more user friendly.
	stripped := strings.TrimPrefix(msg, "flag provided but not defined: ")
	if stripped != msg {
		return unknownArg("unknown argument %s. Run '%s help %s' to see the available arguments.", stripped, programName, tool.Name)
	}
	stripped = strings.TrimPrefix(msg, "invalid value ")
	if stripped != msg {
		return invalidArg("%s", stripped)
	}
	if strings.Contains(msg, "flag needs an argument") {
		return invalidArg("%s", msg)
	}
	return invalidArg("%s", msg)
}

func missingRequiredArgs(tool Tool, values map[string]string) []string {
	var missing []string
	for _, a := range tool.RequiredArgs() {
		if strings.TrimSpace(values[a.Name]) == "" {
			missing = append(missing, "--"+a.Name)
		}
	}
	return missing
}
