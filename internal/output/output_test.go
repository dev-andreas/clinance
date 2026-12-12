package output

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/model"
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

func sampleResult() model.Result {
	return model.Result{
		StartCapital: 1000,
		Finding: &model.Finding{
			Key:   "required_savings",
			Label: "Required savings",
			Value: 123.456,
			Unit:  model.UnitAmount,
		},
		Periods: []model.Period{
			{
				Index:         1,
				Month:         12,
				Rate:          0.05,
				Deposits:      100,
				Interest:      55,
				Contributions: 1100,
				Balance:       1155,
			},
		},
	}
}

func TestCSVWithFindingAndPeriods(t *testing.T) {
	w, err := New("csv", 2)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := w.Write(&buf, sampleResult()); err != nil {
		t.Fatal(err)
	}

	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("got %d records:\n%s", len(records), buf.String())
	}
	if len(records[0]) != 13 || len(records[1]) != 13 || len(records[2]) != 13 {
		t.Fatalf("unexpected column counts: %v", records)
	}
	if records[1][0] != "finding" || records[1][1] != "required_savings" || records[1][3] != "123.46" || records[1][4] != "amount" {
		t.Fatalf("finding row = %v", records[1])
	}
	// period row: type, name,label,value,unit, period,month,rate,deposits,withdrawals,interest,contributions,balance
	if records[2][0] != "period" || records[2][5] != "1" || records[2][8] != "100.00" || records[2][9] != "0.00" || records[2][12] != "1155.00" {
		t.Fatalf("period row = %v", records[2])
	}
}

func TestJSONWithoutFinding(t *testing.T) {
	w, err := New("json", 2)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := w.Write(&buf, model.Result{StartCapital: 500}); err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["finding"]; ok {
		t.Fatalf("unexpected finding: %s", buf.String())
	}
	periods, ok := doc["periods"].([]any)
	if !ok || len(periods) != 0 {
		t.Fatalf("periods = %v", doc["periods"])
	}
}

func TestJSONRoundsValues(t *testing.T) {
	w, err := New("json", 1)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := w.Write(&buf, sampleResult()); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Finding struct {
			Value float64 `json:"value"`
		} `json:"finding"`
		Periods []struct {
			Balance float64 `json:"balance"`
		} `json:"periods"`
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Finding.Value != 123.5 || doc.Periods[0].Balance != 1155 {
		t.Fatalf("unexpected values: %+v", doc)
	}
}

func TestNewUnknownFormat(t *testing.T) {
	if _, err := New("xml", 2); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := New("TABLE", 2); err != nil {
		t.Fatalf("format lookup should be case-insensitive: %v", err)
	}
}

func TestFormattingHelpers(t *testing.T) {
	if got := formatMonths(0); got != "0 months (already reached)" {
		t.Fatalf("formatMonths(0) = %q", got)
	}
	if got := formatMonths(1); got != "1 month (1 month)" {
		t.Fatalf("formatMonths(1) = %q", got)
	}
	if got := formatMonths(12); got != "1 year (12 months)" {
		t.Fatalf("formatMonths(12) = %q", got)
	}
	if got := formatMonths(18); got != "1 year 6 months (18 months)" {
		t.Fatalf("formatMonths(18) = %q", got)
	}
	if got := formatFinding(model.Finding{Value: 12.345, Unit: model.UnitAmount}, 2); got != "12.35" {
		t.Fatalf("amount = %q", got)
	}
	if got := roundFinding(model.Finding{Value: 12.345, Unit: model.UnitAmount}, 2); got != 12.35 {
		t.Fatalf("rounded amount = %v", got)
	}
	if got := roundFinding(model.Finding{Value: 18, Unit: model.UnitMonths}, 2); got != 18 {
		t.Fatalf("rounded months = %v", got)
	}
}

func TestTableNoPeriods(t *testing.T) {
	w, err := New("table", 2)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	res := model.Result{
		StartCapital: 1000,
		Finding: &model.Finding{
			Key:   "months_to_target",
			Label: "Time to reach target",
			Value: 0,
			Unit:  model.UnitMonths,
		},
	}
	if err := w.Write(&buf, res); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "already reached") {
		t.Fatalf("output = %q", buf.String())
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
