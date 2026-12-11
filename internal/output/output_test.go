package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dev-andreas/finance-planner/internal/model"
)

func TestJSONFindingIncludesUnit(t *testing.T) {
	w, err := New("json", 2)
	if err != nil {
		t.Fatal(err)
	}
	res := model.Result{
		Finding: &model.Finding{
			Key:   "months_to_target",
			Label: "Time to reach target",
			Value: 18,
			Unit:  model.UnitMonths,
		},
	}
	var buf bytes.Buffer
	if err := w.Write(&buf, res); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	finding, ok := doc["finding"].(map[string]any)
	if !ok {
		t.Fatalf("missing finding: %s", buf.String())
	}
	if finding["unit"] != "months" {
		t.Fatalf("unit = %v, want months", finding["unit"])
	}
}

func TestTableFormatsMonthsFinding(t *testing.T) {
	w, err := New("table", 2)
	if err != nil {
		t.Fatal(err)
	}
	res := model.Result{
		Finding: &model.Finding{
			Key:   "months_to_target",
			Label: "Time to reach target",
			Value: 18,
			Unit:  model.UnitMonths,
		},
	}
	var buf bytes.Buffer
	if err := w.Write(&buf, res); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "1 year 6 months (18 months)") {
		t.Fatalf("unexpected output:\n%s", buf.String())
	}
}
