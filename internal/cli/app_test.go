package cli

import (
	"bytes"
	"strings"
	"testing"
)

func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunToolList(t *testing.T) {
	variants := [][]string{
		{},
		{"help"},
		{"-h"},
		{"--help"},
	}

	for _, args := range variants {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out, errOut := runCLI(args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
			}
			for _, want := range []string{"Available tools:", "invest", "invest-target"} {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestRunToolHelp(t *testing.T) {
	tests := []struct {
		args     []string
		contains string
	}{
		{args: []string{"help", "invest"}, contains: "Tool: invest"},
		{args: []string{"invest", "-h"}, contains: "Tool: invest"},
		{args: []string{"help", "invest-target"}, contains: "Tool: invest-target"},
		{args: []string{"invest-target", "-h"}, contains: "Tool: invest-target"},
	}

	for _, tt := range tests {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			code, out, errOut := runCLI(tt.args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
			}
			if !strings.Contains(out, tt.contains) {
				t.Errorf("output does not contain %q:\n%s", tt.contains, out)
			}
		})
	}
}

func TestRunUsageErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
		wantHelp   string
	}{
		{
			name:       "help with too many tool names",
			args:       []string{"help", "invest", "extra"},
			wantStderr: "at most one tool name",
			wantHelp:   "Available tools:",
		},
		{
			name:       "help with unknown tool",
			args:       []string{"help", "bogus"},
			wantStderr: "unknown tool",
			wantHelp:   "Available tools:",
		},
		{
			name:       "unknown command",
			args:       []string{"bogus"},
			wantStderr: "unexpected argument",
			wantHelp:   "Available tools:",
		},
		{
			name:       "list command removed",
			args:       []string{"list"},
			wantStderr: "unexpected argument",
			wantHelp:   "Available tools:",
		},
		{
			name:       "missing required flags",
			args:       []string{"invest"},
			wantStderr: "missing required flag",
			wantHelp:   "Tool: invest",
		},
		{
			name: "invalid argument value",
			args: []string{
				"invest",
				"--starting-capital", "abc",
				"--duration", "1y",
				"--interest-rate", "5%",
				"--investment", "100",
			},
			wantStderr: "--starting-capital",
			wantHelp:   "Tool: invest",
		},
		{
			name: "positional argument rejected",
			args: []string{
				"invest",
				"--starting-capital", "1000",
				"--duration", "1y",
				"--interest-rate", "5%",
				"--investment", "100",
				"extra",
			},
			wantStderr: "unexpected argument",
			wantHelp:   "Tool: invest",
		},
		{
			name: "unknown flag",
			args: []string{
				"invest",
				"--bogus", "1",
			},
			wantStderr: "flag provided but not defined",
			wantHelp:   "Tool: invest",
		},
		{
			name:       "invest-target missing required flags",
			args:       []string{"invest-target"},
			wantStderr: "missing required flag",
			wantHelp:   "Tool: invest-target",
		},
		{
			name: "invest-target invalid ending capital",
			args: []string{
				"invest-target",
				"--starting-capital", "1000",
				"--ending-capital", "abc",
				"--interest-rate", "5%",
			},
			wantStderr: "--ending-capital",
			wantHelp:   "Tool: invest-target",
		},
		{
			name: "invest-target invalid duration",
			args: []string{
				"invest-target",
				"--starting-capital", "1000",
				"--ending-capital", "10000",
				"--interest-rate", "5%",
				"--duration", "0y",
			},
			wantStderr: "--duration",
			wantHelp:   "Tool: invest-target",
		},
		{
			name: "invest-target missing duration",
			args: []string{
				"invest-target",
				"--starting-capital", "1000",
				"--ending-capital", "10000",
				"--interest-rate", "5%",
			},
			wantStderr: "missing required flag --duration",
			wantHelp:   "Tool: invest-target",
		},
		{
			name: "invest-target invalid max iterations",
			args: []string{
				"invest-target",
				"--starting-capital", "1000",
				"--ending-capital", "10000",
				"--interest-rate", "5%",
				"--duration", "10y",
				"--max-iterations", "0",
			},
			wantStderr: "--max-iterations",
			wantHelp:   "Tool: invest-target",
		},
		{
			name: "invest-target invalid investment interval",
			args: []string{
				"invest-target",
				"--starting-capital", "1000",
				"--ending-capital", "10000",
				"--interest-rate", "5%",
				"--duration", "10y",
				"--investment-interval", "0m",
			},
			wantStderr: "--investment-interval",
			wantHelp:   "Tool: invest-target",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, errOut := runCLI(tt.args...)
			if code != 1 {
				t.Fatalf("exit code = %d, want 1 (stderr: %s)", code, errOut)
			}
			if !strings.Contains(errOut, tt.wantStderr) {
				t.Errorf("stderr does not contain %q:\n%s", tt.wantStderr, errOut)
			}
			if !strings.Contains(errOut, tt.wantHelp) {
				t.Errorf("stderr does not contain %q:\n%s", tt.wantHelp, errOut)
			}
			if !strings.Contains(errOut, "internal error:") {
				t.Errorf("stderr does not contain internal error line:\n%s", errOut)
			}
		})
	}
}

func TestRunInvestCSV(t *testing.T) {
	code, out, errOut := runCLI(
		"invest",
		"--starting-capital", "1000",
		"--duration", "1y",
		"--interest-rate", "5%",
		"--investment", "100",
		"--format", "csv",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 14 {
		t.Fatalf("got %d lines, want 14", len(lines))
	}
	if lines[0] != "month,capital,transaction" {
		t.Errorf("header = %q", lines[0])
	}
	if lines[1] != "0,1000.00,0.00" {
		t.Errorf("first row = %q", lines[1])
	}
	if lines[2] != "1,1100.00,100.00" {
		t.Errorf("second row = %q", lines[2])
	}
}

func TestRunInvestStopAt(t *testing.T) {
	code, out, errOut := runCLI(
		"invest",
		"--starting-capital", "1000",
		"--duration", "1y",
		"--interest-rate", "0%",
		"--investment", "100",
		"--stop-at", "capital:1300",
		"--format", "csv",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 5 {
		t.Fatalf("got %d lines, want 5:\n%s", len(lines), out)
	}
	if lines[4] != "3,1300.00,100.00" {
		t.Errorf("last row = %q", lines[4])
	}
}

func TestRunInvestTargetDefaultInvestment(t *testing.T) {
	code, out, errOut := runCLI(
		"invest-target",
		"--starting-capital", "1000",
		"--ending-capital", "2200",
		"--interest-rate", "0%",
		"--duration", "200m",
		"--investment-interval", "1m",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}
	if got, want := out, "6.00\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunInvestTargetGrowingInvestment(t *testing.T) {
	code, out, errOut := runCLI(
		"invest-target",
		"--starting-capital", "1000",
		"--ending-capital", "2260",
		"--interest-rate", "0%",
		"--duration", "1y",
		"--investment-interval", "1m",
		"--investment-increase", "10%:6m",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}
	if got, want := out, "100.00\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunInvestTargetCSV(t *testing.T) {
	code, out, errOut := runCLI(
		"invest-target",
		"--starting-capital", "1000",
		"--ending-capital", "2200",
		"--interest-rate", "0%",
		"--duration", "200m",
		"--investment-interval", "1m",
		"--format", "csv",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 0 || lines[0] != "month,capital,transaction" {
		t.Fatalf("unexpected CSV output:\n%s", out)
	}
	if lines[len(lines)-1] != "200,2200.00,6.00" {
		t.Errorf("last row = %q", lines[len(lines)-1])
	}
}
