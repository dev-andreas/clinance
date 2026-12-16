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
		{"list"},
		{"-h"},
		{"--help"},
	}

	for _, args := range variants {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, out, errOut := runCLI(args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
			}
			for _, want := range []string{"Available tools:", "invest", "withdraw"} {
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
		{args: []string{"help", "withdraw"}, contains: "Tool: withdraw"},
		{args: []string{"withdraw", "--help"}, contains: "Tool: withdraw"},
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
				"--contribution", "100",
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
				"--contribution", "100",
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
			name: "invalid duration",
			args: []string{
				"withdraw",
				"--starting-capital", "1000",
				"--duration", "0y",
				"--interest-rate", "3%",
				"--withdrawal", "abs:100",
			},
			wantStderr: "--duration",
			wantHelp:   "Tool: withdraw",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, errOut := runCLI(tt.args...)
			if code != 2 {
				t.Fatalf("exit code = %d, want 2 (stderr: %s)", code, errOut)
			}
			if !strings.Contains(errOut, tt.wantStderr) {
				t.Errorf("stderr does not contain %q:\n%s", tt.wantStderr, errOut)
			}
			if !strings.Contains(errOut, tt.wantHelp) {
				t.Errorf("stderr does not contain %q:\n%s", tt.wantHelp, errOut)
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
		"--contribution", "100",
		"--format", "csv",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 14 {
		t.Fatalf("got %d lines, want 14", len(lines))
	}
	if lines[0] != "month,capital,deposits,withdrawals" {
		t.Errorf("header = %q", lines[0])
	}
	if lines[1] != "0,1000.00,0.00,0.00" {
		t.Errorf("first row = %q", lines[1])
	}
	if lines[2] != "1,1100.00,100.00,0.00" {
		t.Errorf("second row = %q", lines[2])
	}
}

func TestRunInvestStopAt(t *testing.T) {
	code, out, errOut := runCLI(
		"invest",
		"--starting-capital", "1000",
		"--duration", "1y",
		"--interest-rate", "0%",
		"--contribution", "100",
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
	if lines[4] != "3,1300.00,300.00,0.00" {
		t.Errorf("last row = %q", lines[4])
	}
}

func TestRunWithdrawRelativePaidMonthly(t *testing.T) {
	code, out, errOut := runCLI(
		"withdraw",
		"--starting-capital", "100000",
		"--duration", "1m",
		"--interest-rate", "0%",
		"--withdrawal", "rel:4%",
		"--format", "csv",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}

	if !strings.Contains(out, "1,99666.67,0.00,333.33") {
		t.Errorf("expected 4%% per year paid monthly, got:\n%s", out)
	}
}

func TestRunWithdrawStopAtZero(t *testing.T) {
	code, out, errOut := runCLI(
		"withdraw",
		"--starting-capital", "100",
		"--duration", "1y",
		"--interest-rate", "0%",
		"--withdrawal", "abs:100",
		"--stop-at", "capital:0",
		"--format", "csv",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3:\n%s", len(lines), out)
	}
	if lines[2] != "1,0.00,0.00,100.00" {
		t.Errorf("last row = %q", lines[2])
	}
}

func TestRunWithdrawYAML(t *testing.T) {
	code, out, errOut := runCLI(
		"withdraw",
		"--starting-capital", "1000",
		"--duration", "6m",
		"--interest-rate", "3%",
		"--withdrawal", "abs:100:1m",
		"--format", "yaml",
	)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, errOut)
	}
	if !strings.HasPrefix(out, "months:\n  - month: 0\n") {
		t.Errorf("unexpected YAML output:\n%s", out)
	}
}
