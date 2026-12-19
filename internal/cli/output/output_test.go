package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/simulation"
)

func sampleResult() simulation.CapitalProjectionResult {
	return simulation.CapitalProjectionResult{
		Months: []simulation.CapitalProjectionMonth{
			{Capital: 1000},
			{Capital: 1100, Transaction: 100},
			{Capital: 1050, Transaction: -50},
		},
	}
}

func TestWriteOutputCSV(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatCSV, sampleResult()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := strings.Join([]string{
		"month,capital,transaction",
		"0,1000.00,0.00",
		"1,1100.00,100.00",
		"2,1050.00,-50.00",
	}, "\n") + "\n"

	if got := buf.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteOutputYAML(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatYAML, sampleResult()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := strings.Join([]string{
		"months:",
		"  - month: 0",
		"    capital: 1000.00",
		"    transaction: 0.00",
		"  - month: 1",
		"    capital: 1100.00",
		"    transaction: 100.00",
		"  - month: 2",
		"    capital: 1050.00",
		"    transaction: -50.00",
	}, "\n") + "\n"

	if got := buf.String(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWriteOutputTable(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, FormatTable, sampleResult()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	for _, want := range []string{"Month", "Capital", "Transaction", "1000.00", "1050.00", "-50.00"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestWriteInvestment(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteInvestment(&buf, 123.456); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := buf.String(), "123.46\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestParseFormat(t *testing.T) {
	for _, input := range []string{"table", "csv", "yaml", "investment"} {
		got, err := ParseFormat(input)
		if err != nil {
			t.Fatalf("ParseFormat(%q) unexpected error: %v", input, err)
		}
		if string(got) != input {
			t.Errorf("got %q, want %q", got, input)
		}
	}

	if _, err := ParseFormat("json"); err == nil {
		t.Error("expected error for unsupported format")
	}
}
