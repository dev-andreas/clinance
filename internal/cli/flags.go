package cli

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

// flagSpec records what a flag needs in order to be rendered consistently in
// the help output: whether it is required or has a default, and any enum values.
type flagSpec struct {
	name        string
	placeholder string
	description string
	required    bool
	defaultText string
	options     []string
	note        string
}

func (s flagSpec) usage() string {
	usage := s.description
	if len(s.options) > 0 {
		usage += ". One of " + strings.Join(s.options, ", ")
	}
	if s.note != "" {
		usage += ". " + s.note
	}
	if s.required {
		return usage + " (required)"
	}
	return usage + " (default: " + s.defaultText + ")"
}

// Flags wraps flag.FlagSet and keeps the metadata needed for a help output that
// separates required from optional flags. All flags must be registered through
// the Required*/Optional* helpers so that the help output stays complete.
type Flags struct {
	*flag.FlagSet
	specs       []flagSpec
	stderr      io.Writer
	tool        string
	description string
}

// newFlagSet creates a quiet FlagSet whose -h output goes to stderr.
func newFlagSet(tool, description string, stderr io.Writer) *Flags {
	fs := flag.NewFlagSet(tool, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	f := &Flags{
		FlagSet:     fs,
		stderr:      stderr,
		tool:        tool,
		description: description,
	}
	fs.Usage = f.printUsage
	return f
}

func (f *Flags) record(name, placeholder, description string, required bool, def string, options []string) string {
	return f.recordNote(name, placeholder, description, required, def, options, "")
}

func (f *Flags) recordNote(name, placeholder, description string, required bool, def string, options []string, note string) string {
	spec := flagSpec{
		name:        name,
		placeholder: placeholder,
		description: description,
		required:    required,
		defaultText: def,
		options:     options,
		note:        note,
	}
	f.specs = append(f.specs, spec)
	return spec.usage()
}

func (f *Flags) printUsage() {
	fmt.Fprintf(f.stderr, "Usage: clinance %s [flags]\n\n%s\n\n", f.tool, f.description)
	f.printGroup("Required flags", true)
	f.printGroup("Optional flags", false)
}

func (f *Flags) printGroup(title string, required bool) {
	group := make([]flagSpec, 0, len(f.specs))
	for _, spec := range f.specs {
		if spec.required == required {
			group = append(group, spec)
		}
	}
	if len(group) == 0 {
		return
	}

	fmt.Fprintf(f.stderr, "%s:\n", title)
	tw := tabwriter.NewWriter(f.stderr, 0, 0, 2, ' ', 0)
	for _, spec := range group {
		fmt.Fprintf(tw, "  -%s %s\t%s\n", spec.name, spec.placeholder, spec.usage())
	}
	tw.Flush()
	fmt.Fprintln(f.stderr)
}

// RequiredString registers a required string flag.
func (f *Flags) RequiredString(name, description string) *string {
	usage := f.record(name, "string", description, true, "", nil)
	return f.FlagSet.String(name, "", usage)
}

// RequiredStringVar registers a required string flag and stores it in p.
func (f *Flags) RequiredStringVar(p *string, name, description string) {
	usage := f.record(name, "string", description, true, "", nil)
	f.FlagSet.StringVar(p, name, "", usage)
}

// RequiredFloat64 registers a required numeric flag. It is stored as a string so
// that a missing flag can be distinguished from an explicit zero; parse it with
// parseRequiredFloat after fs.Parse.
func (f *Flags) RequiredFloat64(name, description string) *string {
	usage := f.record(name, "float", description, true, "", nil)
	return f.FlagSet.String(name, "", usage)
}

// RequiredFloat64Var registers a required numeric flag and stores its raw value
// in p. Parse it with parseRequiredFloat after fs.Parse.
func (f *Flags) RequiredFloat64Var(p *string, name, description string) {
	usage := f.record(name, "float", description, true, "", nil)
	f.FlagSet.StringVar(p, name, "", usage)
}

// OptionalString registers an optional string flag.
func (f *Flags) OptionalString(name, def, description string) *string {
	usage := f.record(name, "string", description, false, def, nil)
	return f.FlagSet.String(name, def, usage)
}

// OptionalStringVar registers an optional string flag and stores it in p.
func (f *Flags) OptionalStringVar(p *string, name, def, description string) {
	usage := f.record(name, "string", description, false, def, nil)
	f.FlagSet.StringVar(p, name, def, usage)
}

// OptionalEnum registers an optional string flag with a fixed set of values.
func (f *Flags) OptionalEnum(name, def, description string, options []string) *string {
	usage := f.record(name, "string", description, false, def, options)
	return f.FlagSet.String(name, def, usage)
}

// OptionalEnumVar registers an optional enum flag and stores it in p.
func (f *Flags) OptionalEnumVar(p *string, name, def, description string, options []string) {
	usage := f.record(name, "string", description, false, def, options)
	f.FlagSet.StringVar(p, name, def, usage)
}

// OptionalInterval registers an optional interval flag.
func (f *Flags) OptionalInterval(name, def, description string) *string {
	usage := f.recordNote(name, "string", description, false, def, intervalNames, "Also accepts <n>m or <n>y")
	return f.FlagSet.String(name, def, usage)
}

// OptionalIntervalVar registers an optional interval flag and stores it in p.
// The named interval aliases come from intervalNames so that adding one updates
// every help text.
func (f *Flags) OptionalIntervalVar(p *string, name, def, description string) *string {
	usage := f.recordNote(name, "string", description, false, def, intervalNames, "Also accepts <n>m or <n>y")
	f.FlagSet.StringVar(p, name, def, usage)
	return p
}

// OptionalFloat64 registers an optional float flag.
func (f *Flags) OptionalFloat64(name string, def float64, description string) *float64 {
	usage := f.record(name, "float", description, false, strconv.FormatFloat(def, 'f', -1, 64), nil)
	return f.FlagSet.Float64(name, def, usage)
}

// OptionalFloat64Var registers an optional float flag and stores it in p.
func (f *Flags) OptionalFloat64Var(p *float64, name string, def float64, description string) {
	usage := f.record(name, "float", description, false, strconv.FormatFloat(def, 'f', -1, 64), nil)
	f.FlagSet.Float64Var(p, name, def, usage)
}

// OptionalIntVar registers an optional int flag and stores it in p.
func (f *Flags) OptionalIntVar(p *int, name string, def int, description string) {
	usage := f.record(name, "int", description, false, strconv.Itoa(def), nil)
	f.FlagSet.IntVar(p, name, def, usage)
}
