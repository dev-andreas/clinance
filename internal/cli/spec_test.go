package cli

import (
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/simulation"
)

func sampleTool(name string, args ...ArgSpec) Tool {
	return Tool{
		Name:        name,
		Summary:     name + " summary",
		Description: name + " description",
		Args:        args,
		Run: func(values map[string]string) (simulation.CapitalProjectionResult, Format, error) {
			return simulation.CapitalProjectionResult{}, FormatTable, nil
		},
	}
}

func TestToolRequiredAndOptionalArgs(t *testing.T) {
	tool := sampleTool("demo",
		ArgSpec{Name: "req-a", DisplayName: "Req A", Required: true},
		ArgSpec{Name: "opt-a", DisplayName: "Opt A", Required: false, Default: "x"},
		ArgSpec{Name: "req-b", DisplayName: "Req B", Required: true},
		ArgSpec{Name: "opt-b", DisplayName: "Opt B", Required: false},
	)

	req := tool.RequiredArgs()
	opt := tool.OptionalArgs()

	if len(req) != 2 || req[0].Name != "req-a" || req[1].Name != "req-b" {
		t.Fatalf("unexpected required args: %#v", req)
	}
	if len(opt) != 2 || opt[0].Name != "opt-a" || opt[1].Name != "opt-b" {
		t.Fatalf("unexpected optional args: %#v", opt)
	}
}

func TestToolArgLookup(t *testing.T) {
	tool := sampleTool("demo", ArgSpec{Name: "duration", DisplayName: "Duration", Required: true})

	got, ok := tool.Arg("duration")
	if !ok || got.Name != "duration" {
		t.Fatalf("expected to find arg, got ok=%v arg=%#v", ok, got)
	}

	_, ok = tool.Arg("missing")
	if ok {
		t.Fatal("expected missing arg lookup to return false")
	}
}

func TestToolUsageLine(t *testing.T) {
	tool := sampleTool("invest",
		ArgSpec{Name: "starting-capital", DisplayName: "Starting capital", Required: true},
		ArgSpec{Name: "duration", DisplayName: "Duration", Required: true},
		ArgSpec{Name: "format", DisplayName: "Output format", Required: false, Default: "table"},
	)

	got := tool.UsageLine("clinance")
	want := "clinance invest --starting-capital <starting-capital> --duration <duration> [--format <output-format>]"
	if got != want {
		t.Fatalf("usage line mismatch:\n got: %s\nwant: %s", got, want)
	}
}

func TestRegistryLookupAndNames(t *testing.T) {
	r := NewRegistry(
		sampleTool("withdraw"),
		sampleTool("invest"),
	)

	tools := r.Tools()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
	// Tools preserves registration order.
	if tools[0].Name != "withdraw" || tools[1].Name != "invest" {
		t.Fatalf("unexpected tool order: %#v", []string{tools[0].Name, tools[1].Name})
	}

	got, ok := r.Lookup("invest")
	if !ok || got.Name != "invest" {
		t.Fatalf("lookup failed: ok=%v got=%#v", ok, got)
	}
	if _, ok := r.Lookup("unknown"); ok {
		t.Fatal("expected unknown lookup to fail")
	}

	names := r.Names()
	if strings.Join(names, ",") != "invest,withdraw" {
		t.Fatalf("unexpected names: %v", names)
	}
}
