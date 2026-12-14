package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteToolList(t *testing.T) {
	reg := NewRegistry(
		sampleTool("invest", ArgSpec{Name: "duration", DisplayName: "Duration", Required: true}),
		sampleTool("withdraw", ArgSpec{Name: "duration", DisplayName: "Duration", Required: true}),
	)

	var buf bytes.Buffer
	WriteToolList(&buf, reg)
	out := buf.String()

	for _, want := range []string{
		"clinance - a command-line tool for savings and withdrawal calculations",
		"Usage:",
		"clinance <tool> [arguments]",
		"Available tools:",
		"invest",
		"withdraw",
		"clinance help <tool>",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestWriteToolHelpGroupsAndRendersArgMetadata(t *testing.T) {
	tool := sampleTool("invest",
		ArgSpec{
			Name:        "starting-capital",
			DisplayName: "Starting capital",
			Description: "The capital amount at the beginning of the calculation.",
			Required:    true,
			FormatOptions: []FormatOption{
				{Form: "<number>", Meaning: "a positive number"},
			},
			Examples: []string{"10000"},
		},
		ArgSpec{
			Name:        "format",
			DisplayName: "Output format",
			Description: "The format used for the calculation output.",
			Required:    false,
			Default:     "table",
			FormatOptions: []FormatOption{
				{Form: "table", Meaning: "a formatted text table for terminal output"},
			},
			Examples: []string{"table", "csv"},
		},
	)

	var buf bytes.Buffer
	WriteToolHelp(&buf, tool)
	out := buf.String()

	// Metadata-driven content
	for _, want := range []string{
		"Tool: invest",
		"Usage:",
		"Required arguments:",
		"Optional arguments:",
		"--starting-capital",
		"Name: Starting capital",
		"Meaning: The capital amount at the beginning of the calculation.",
		"Required: yes",
		"Default: none (a value is required)",
		"Accepted formats:",
		"- <number>: a positive number",
		"Examples: 10000",
		"--format",
		"Required: no",
		"Default: table",
		"Examples: table, csv",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}

	// Required section should appear before optional section.
	if strings.Index(out, "Required arguments:") > strings.Index(out, "Optional arguments:") {
		t.Fatalf("required arguments should appear before optional arguments:\n%s", out)
	}
	// Required arg should appear before optional arg.
	if strings.Index(out, "--starting-capital") > strings.Index(out, "--format") {
		t.Fatalf("required arg should appear before optional arg:\n%s", out)
	}
}
