package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/simulation"
)

func stubTool(name string, run func(map[string]string) (simulation.CapitalProjectionResult, Format, error)) Tool {
	return Tool{
		Name:        name,
		Summary:     "Stub tool summary.",
		Description: "Stub tool description.",
		Args: []ArgSpec{
			{Name: "required", DisplayName: "Required", Description: "required arg", Required: true, FormatOptions: []FormatOption{{Form: "<v>", Meaning: "value"}}},
			{Name: "optional", DisplayName: "Optional", Description: "optional arg", Required: false, Default: "dflt", FormatOptions: []FormatOption{{Form: "<v>", Meaning: "value"}}},
		},
		Run: run,
	}
}

func TestRunWithRegistryNoArgsShowsToolList(t *testing.T) {
	reg := NewRegistry(stubTool("demo", nil))
	var out, err bytes.Buffer
	code := runWithRegistry(reg, nil, &out, &err)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d stderr=%s", code, err.String())
	}
	if !strings.Contains(out.String(), "Available tools:") || !strings.Contains(out.String(), "demo") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
}

func TestRunWithRegistryHelpRoutes(t *testing.T) {
	reg := NewRegistry(stubTool("demo", nil))

	var out, err bytes.Buffer
	code := runWithRegistry(reg, []string{"help"}, &out, &err)
	if code != 0 || !strings.Contains(out.String(), "Available tools:") {
		t.Fatalf("help list failed: code=%d out=%s err=%s", code, out.String(), err.String())
	}

	out.Reset()
	err.Reset()
	code = runWithRegistry(reg, []string{"help", "demo"}, &out, &err)
	if code != 0 || !strings.Contains(out.String(), "Tool: demo") {
		t.Fatalf("help tool failed: code=%d out=%s err=%s", code, out.String(), err.String())
	}
}

func TestRunWithRegistryUnknownTool(t *testing.T) {
	reg := NewRegistry(stubTool("demo", nil))
	var out, err bytes.Buffer
	code := runWithRegistry(reg, []string{"nope"}, &out, &err)
	if code != 2 {
		t.Fatalf("expected code 2, got %d", code)
	}
	if !strings.Contains(err.String(), "unknown tool") {
		t.Fatalf("unexpected stderr:\n%s", err.String())
	}
}

func TestRunWithRegistryToolHelpFlag(t *testing.T) {
	reg := NewRegistry(stubTool("demo", nil))
	var out, err bytes.Buffer
	code := runWithRegistry(reg, []string{"demo", "-h"}, &out, &err)
	if code != 0 {
		t.Fatalf("expected code 0, got %d stderr=%s", code, err.String())
	}
	if !strings.Contains(out.String(), "Tool: demo") || !strings.Contains(out.String(), "Required arguments:") {
		t.Fatalf("unexpected help output:\n%s", out.String())
	}
}

func TestRunWithRegistryMissingRequiredArg(t *testing.T) {
	called := false
	reg := NewRegistry(stubTool("demo", func(map[string]string) (simulation.CapitalProjectionResult, Format, error) {
		called = true
		return simulation.CapitalProjectionResult{}, FormatTable, nil
	}))
	var out, err bytes.Buffer
	code := runWithRegistry(reg, []string{"demo"}, &out, &err)
	if code != 2 {
		t.Fatalf("expected code 2, got %d", code)
	}
	if called {
		t.Fatal("tool should not run when required args are missing")
	}
	if !strings.Contains(err.String(), "missing required argument(s): --required") {
		t.Fatalf("unexpected stderr:\n%s", err.String())
	}
}

func TestRunWithRegistryExecutesToolAndRenders(t *testing.T) {
	reg := NewRegistry(stubTool("demo", func(values map[string]string) (simulation.CapitalProjectionResult, Format, error) {
		if values["required"] != "abc" {
			t.Fatalf("unexpected required value: %v", values)
		}
		if _, ok := values["optional"]; ok {
			t.Fatalf("optional should be absent when not provided: %v", values)
		}
		return simulation.CapitalProjectionResult{Months: []simulation.CapitalProjectionMonth{{Capital: 42}}}, FormatCSV, nil
	}))

	var out, err bytes.Buffer
	code := runWithRegistry(reg, []string{"demo", "--required", "abc"}, &out, &err)
	if code != 0 {
		t.Fatalf("expected code 0, got %d stderr=%s", code, err.String())
	}
	// Output rendering is handled by output.go; here we only verify dispatch produced output.
	if strings.TrimSpace(out.String()) == "" {
		t.Fatalf("expected output, got empty stdout")
	}
}

func TestRunWithRegistryToolError(t *testing.T) {
	reg := NewRegistry(stubTool("demo", func(map[string]string) (simulation.CapitalProjectionResult, Format, error) {
		return simulation.CapitalProjectionResult{}, "", errors.New("boom")
	}))
	var out, errBuf bytes.Buffer
	code := runWithRegistry(reg, []string{"demo", "--required", "x"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected code 1, got %d", code)
	}
	if strings.TrimSpace(errBuf.String()) != "Error: the calculation could not be completed." {
		t.Fatalf("unexpected stderr: %q", errBuf.String())
	}
}

func TestRunWithRegistryMapsSimulationDomainError(t *testing.T) {
	reg := NewRegistry(stubTool("demo", func(map[string]string) (simulation.CapitalProjectionResult, Format, error) {
		return simulation.CapitalProjectionResult{}, "", simulation.ErrInvalidDuration
	}))
	var out, errBuf bytes.Buffer
	code := runWithRegistry(reg, []string{"demo", "--required", "x"}, &out, &errBuf)
	if code != 1 {
		t.Fatalf("expected code 1, got %d", code)
	}
	stderr := errBuf.String()
	if strings.Contains(stderr, "duration must be greater than 0") || strings.Contains(strings.ToLower(stderr), "simulation") {
		t.Fatalf("simulation-domain details leaked to stderr: %q", stderr)
	}
	if !strings.Contains(stderr, "duration is not valid") {
		t.Fatalf("expected user-facing duration message, got: %q", stderr)
	}
}

func TestRunWithRegistryUnknownFlag(t *testing.T) {
	reg := NewRegistry(stubTool("demo", func(map[string]string) (simulation.CapitalProjectionResult, Format, error) {
		return simulation.CapitalProjectionResult{}, FormatTable, nil
	}))
	var out, err bytes.Buffer
	code := runWithRegistry(reg, []string{"demo", "--nope", "x"}, &out, &err)
	if code != 2 {
		t.Fatalf("expected code 2, got %d", code)
	}
	if !strings.Contains(err.String(), "unknown argument") {
		t.Fatalf("unexpected stderr:\n%s", err.String())
	}
}
