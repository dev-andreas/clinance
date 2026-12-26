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
	code, out, errOut := runCLI("help")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, errOut)
	}
	for _, want := range []string{"project", "find-target", "monte-carlo project", "monte-carlo find-target"} {
		if !strings.Contains(out, want) {
			t.Errorf("tool list does not contain %q:\n%s", want, out)
		}
	}

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"help", "project"}, "Tool: project"},
		{[]string{"project", "-h"}, "Tool: project"},
		{[]string{"help", "find-target"}, "Tool: find-target"},
		{[]string{"help", "monte-carlo", "project"}, "Tool: monte-carlo project"},
		{[]string{"monte-carlo", "find-target", "-h"}, "Tool: monte-carlo find-target"},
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

func TestProjectAndFindTarget(t *testing.T) {
	code, out, errOut := runCLI("project", "--starting-capital", "1000", "--duration", "2m",
		"--interest-rate", "0%", "--transaction", "-100")
	if code != 0 {
		t.Fatalf("project returned %d, stderr: %s", code, errOut)
	}
	for _, want := range []string{"ending_capital: 800", "duration: 2", "transaction: -100"} {
		if !strings.Contains(out, want) {
			t.Errorf("project output does not contain %q:\n%s", want, out)
		}
	}

	code, out, errOut = runCLI("find-target", "--starting-capital", "1000", "--ending-capital", "1300",
		"--duration", "3m", "--interest-rate", "0%")
	if code != 0 {
		t.Fatalf("find-target returned %d, stderr: %s", code, errOut)
	}
	if !strings.Contains(out, "starting_transaction:") {
		t.Errorf("unexpected find-target output:\n%s", out)
	}
}

func TestMonteCarloCommands(t *testing.T) {
	projectArgs := []string{"monte-carlo", "project", "--starting-capital", "1000", "--duration", "2m",
		"--interest-rate", "0%:0%:1m", "--transaction", "0", "--runs", "4", "--seed", "42", "--workers", "1"}
	code, out, errOut := runCLI(projectArgs...)
	if code != 0 {
		t.Fatalf("monte-carlo project returned %d, stderr: %s", code, errOut)
	}
	if !strings.Contains(out, "starting_transaction:") || strings.Contains(out, "results:") {
		t.Errorf("unexpected monte-carlo project output:\n%s", out)
	}
	verboseProjectArgs := append(append([]string(nil), projectArgs...), "--verbose")
	code, out, errOut = runCLI(verboseProjectArgs...)
	if code != 0 {
		t.Fatalf("verbose monte-carlo project returned %d, stderr: %s", code, errOut)
	}
	if !strings.Contains(out, "results:") {
		t.Errorf("verbose project output does not contain results:\n%s", out)
	}

	findArgs := []string{"monte-carlo", "find-target", "--starting-capital", "1000", "--ending-capital", "1200",
		"--duration", "2m", "--interest-rate", "0%:0%:1m", "--runs", "3", "--seed", "42", "--workers", "1"}
	code, out, errOut = runCLI(findArgs...)
	if code != 0 {
		t.Fatalf("monte-carlo find-target returned %d, stderr: %s", code, errOut)
	}
	if !strings.Contains(out, "mean:") || strings.Contains(out, "results:") {
		t.Errorf("unexpected monte-carlo find-target output:\n%s", out)
	}
	verboseFindArgs := append(append([]string(nil), findArgs...), "--verbose")
	code, out, errOut = runCLI(verboseFindArgs...)
	if code != 0 {
		t.Fatalf("verbose monte-carlo find-target returned %d, stderr: %s", code, errOut)
	}
	if !strings.Contains(out, "results:") {
		t.Errorf("verbose find-target output does not contain results:\n%s", out)
	}
}

func TestInvalidArgumentsUseToolHelp(t *testing.T) {
	code, _, errOut := runCLI("project", "--starting-capital", "1000", "--duration", "1y",
		"--interest-rate", "5%", "--transaction", "not-an-amount")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "--transaction") || !strings.Contains(errOut, "Tool: project") {
		t.Errorf("unexpected error output:\n%s", errOut)
	}
}
