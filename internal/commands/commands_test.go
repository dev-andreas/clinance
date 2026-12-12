package commands

import (
	"bytes"
	"strings"
	"testing"
)

func run(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Dispatch(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestDispatchNoArgs(t *testing.T) {
	code, stdout, stderr := run()
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q", stdout)
	}
	if !strings.Contains(stderr, "Usage:") || !strings.Contains(stderr, "Tools:") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDispatchHelp(t *testing.T) {
	code, stdout, stderr := run("help")
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q", stderr)
	}
	for _, tool := range []string{"compound", "required-savings", "time-to-target"} {
		if !strings.Contains(stdout, tool) {
			t.Fatalf("stdout does not mention %s:\n%s", tool, stdout)
		}
	}
}

func TestDispatchUnknownTool(t *testing.T) {
	code, _, stderr := run("nope")
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stderr, `unknown tool "nope"`) {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDispatchCompound(t *testing.T) {
	code, stdout, stderr := run("compound",
		"-rate", "5", "-interest-interval", "yearly",
		"-capital", "1000", "-savings", "100", "-savings-interval", "monthly",
		"-duration", "10y")
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Period") || !strings.Contains(stdout, "Final:") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestDispatchRequiredSavings(t *testing.T) {
	code, stdout, stderr := run("required-savings",
		"-rate", "5", "-interest-interval", "yearly",
		"-capital", "1000", "-savings-interval", "monthly",
		"-duration", "10y", "-target", "30000")
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Required initial savings") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestDispatchTimeToTarget(t *testing.T) {
	code, stdout, stderr := run("time-to-target",
		"-rate", "5", "-interest-interval", "yearly",
		"-capital", "1000", "-savings", "100", "-savings-interval", "monthly",
		"-target", "30000")
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Time to reach target") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestDispatchRuntimeError(t *testing.T) {
	code, stdout, stderr := run("time-to-target",
		"-rate", "0", "-interest-interval", "yearly",
		"-capital", "0", "-savings", "100", "-savings-interval", "monthly",
		"-target", "5000", "-max-duration", "1y")
	if code != 1 {
		t.Fatalf("code = %d", code)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q", stdout)
	}
	if !strings.Contains(stderr, "not reached") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDispatchUsageError(t *testing.T) {
	code, _, stderr := run("compound", "-capital", "0", "-savings", "0", "-interest-interval", "yearly", "-duration", "1y")
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stderr, "rate") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDispatchInvalidFormat(t *testing.T) {
	code, _, stderr := run("compound",
		"-rate", "5", "-interest-interval", "yearly", "-capital", "0", "-savings", "0", "-duration", "1y", "-format", "xml")
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(stderr, "unknown output format") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestDispatchToolHelp(t *testing.T) {
	code, stdout, stderr := run("compound", "-h")
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q", stdout)
	}
	if !strings.Contains(stderr, "Usage: clinance compound") {
		t.Fatalf("stderr = %q", stderr)
	}
}
