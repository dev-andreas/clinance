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

func TestRunToolListAndHelp(t *testing.T) {
	code, out, errOut := runCLI()
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, errOut)
	}
	for _, want := range []string{"project", "find-target", "monte-carlo/project", "monte-carlo/find-target"} {
		if !strings.Contains(out, want) {
			t.Errorf("tool list does not contain %q:\n%s", want, out)
		}
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"project", "-h"}, "TOOL: project"},
		{[]string{"find-target", "--help"}, "TOOL: find-target"},
		{[]string{"monte-carlo/project", "--help"}, "TOOL: monte-carlo/project"},
		{[]string{"monte-carlo/find-target", "-h"}, "TOOL: monte-carlo/find-target"},
	} {
		code, out, errOut = runCLI(test.args...)
		if code != 0 {
			t.Errorf("%v returned %d, stderr: %s", test.args, code, errOut)
			continue
		}
		if !strings.Contains(out, test.want) {
			t.Errorf("%v output does not contain %q:\n%s", test.args, test.want, out)
		}
	}
}

func TestFindTargetRejectsInvalidTolerance(t *testing.T) {
	for _, test := range []struct {
		command      string
		interestRate string
	}{
		{command: "find-target", interestRate: "0%"},
		{command: "monte-carlo/find-target", interestRate: "0%:0%"},
	} {
		code, _, errOut := runCLI(test.command, "--starting-capital", "1000", "--ending-capital", "1300",
			"--duration", "3m", "--interest-rate", test.interestRate, "--tolerance", "0")
		if code != 1 {
			t.Errorf("%s: exit code = %d, want 1", test.command, code)
		}
		if !strings.Contains(errOut, "--tolerance") {
			t.Errorf("%s: error does not identify --tolerance:\n%s", test.command, errOut)
		}
	}
}

func TestInvalidArgumentsUseToolHelp(t *testing.T) {
	code, _, errOut := runCLI("project", "--starting-capital", "1000", "--duration", "1y",
		"--interest-rate", "5%", "--transaction", "not-an-amount")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "--transaction") || !strings.Contains(errOut, "For more details, run clinance project --help") || strings.Contains(errOut, "TOOL: project") {
		t.Errorf("unexpected error output:\n%s", errOut)
	}
}

func TestMissingArgumentHintUsesFullCommandPath(t *testing.T) {
	code, _, errOut := runCLI("monte-carlo/project")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "missing required flag --starting-capital") ||
		!strings.Contains(errOut, "For more details, run clinance monte-carlo/project --help") {
		t.Errorf("unexpected error output:\n%s", errOut)
	}
	if strings.Contains(errOut, "TOOL: monte-carlo/project") {
		t.Errorf("error output contains full help:\n%s", errOut)
	}
}
