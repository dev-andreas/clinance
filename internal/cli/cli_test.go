package cli

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/dev-andreas/clinance/internal/model"
)

func TestParseCompound(t *testing.T) {
	cfg, err := ParseCompound([]string{
		"-rate", "5", "-interest-interval", "yearly", "-duration", "10y",
		"-capital", "1000", "-savings", "100", "-savings-interval", "monthly",
		"-savings-increase", "3%", "-format", "json", "-precision", "3",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Periods() != 10 || math.Abs(cfg.Params.Rate.At(3)-0.05) > 1e-12 || cfg.Params.SavingsInterval != 1 {
		t.Fatalf("unexpected params: %+v", cfg.Params)
	}
	if cfg.Output.Format != "json" || cfg.Output.Precision != 3 {
		t.Fatalf("unexpected output: %+v", cfg.Output)
	}
}

func TestParseCompoundConvertsAnnualRateToInterval(t *testing.T) {
	cfg, err := ParseCompound([]string{
		"-rate", "12", "-interest-interval", "monthly", "-duration", "1y",
		"-capital", "0", "-savings", "0",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(cfg.Params.Rate.At(0)-0.01) > 1e-12 {
		t.Fatalf("monthly rate = %v, want 0.01", cfg.Params.Rate.At(0))
	}

	cfg, err = ParseCompound([]string{
		"-rate", "6", "-interest-interval", "quarterly", "-duration", "1y",
		"-capital", "0", "-savings", "0",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(cfg.Params.Rate.At(0)-0.015) > 1e-12 {
		t.Fatalf("quarterly rate = %v, want 0.015", cfg.Params.Rate.At(0))
	}
}

func TestParseRateList(t *testing.T) {
	cfg, err := ParseCompound([]string{
		"-rate", "1,2,3", "-interest-interval", "yearly", "-duration", "3y",
		"-capital", "0", "-savings", "0",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Rate.At(2) != 0.03 {
		t.Fatalf("unexpected rates: %+v", cfg.Params.Rate)
	}
}

func TestParseCompoundErrors(t *testing.T) {
	bad := [][]string{
		{"-rate", "1,2", "-interest-interval", "yearly", "-duration", "3y", "-capital", "0", "-savings", "0"}, // wrong list length
		{"-rate", "1", "-interest-interval", "yearly", "-duration", "18m", "-capital", "0", "-savings", "0"},  // not a multiple
		{"-rate", "1", "-interest-interval", "yearly", "-capital", "0", "-savings", "0"},                      // missing duration
		{"-rate", "1", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-savings", "0", "-precision", "-1"},
	}
	for _, args := range bad {
		if _, err := ParseCompound(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestParseRequiredSavings(t *testing.T) {
	cfg, err := ParseRequiredSavings([]string{
		"-rate", "5", "-interest-interval", "yearly", "-duration", "10y",
		"-capital", "1000", "-savings-interval", "monthly", "-target", "30000",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Target != 30000 || cfg.Params.Duration != 120 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseTimeToTarget(t *testing.T) {
	cfg, err := ParseTimeToTarget([]string{
		"-rate", "5", "-interest-interval", "yearly", "-capital", "0",
		"-savings", "100", "-target", "30000", "-max-duration", "10y",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Duration != 120 || cfg.Params.Savings != 100 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseTimeToTargetRateListSetsDuration(t *testing.T) {
	cfg, err := ParseTimeToTarget([]string{
		"-rate", "1,2,3", "-interest-interval", "yearly", "-capital", "0",
		"-savings", "100", "-target", "30000", "-max-duration", "1y",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Duration != 36 {
		t.Fatalf("duration %v, want 36", cfg.Params.Duration)
	}
}

func TestParseMonthsRejectsOverflow(t *testing.T) {
	if _, err := parseMonths("768614336404564651y"); err == nil {
		t.Fatal("expected an overflow error")
	}
}

func TestParseTargetMustBeFinite(t *testing.T) {
	for _, target := range []string{"NaN", "Inf", "-Inf"} {
		if _, err := ParseRequiredSavings([]string{
			"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-target", target,
		}, io.Discard); err == nil {
			t.Errorf("required-savings accepted target %q", target)
		}
		if _, err := ParseTimeToTarget([]string{
			"-rate", "5", "-interest-interval", "yearly", "-capital", "0", "-savings", "100", "-target", target,
		}, io.Discard); err == nil {
			t.Errorf("time-to-target accepted target %q", target)
		}
	}
}

func TestParseMonths(t *testing.T) {
	valid := map[string]model.Months{
		"monthly":      1,
		"quarterly":    3,
		"semiannually": 6,
		"yearly":       12,
		"annually":     12,
		"1m":           1,
		"2m":           2,
		"1y":           12,
		"2y":           24,
		" 1Y ":         12,
	}
	for in, want := range valid {
		got, err := parseMonths(in)
		if err != nil {
			t.Errorf("parseMonths(%q): %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("parseMonths(%q) = %d, want %d", in, got, want)
		}
	}

	for _, in := range []string{"", "m", "0m", "0y", "-1m", "1w", "1.5y", "1", "abc", "10"} {
		if _, err := parseMonths(in); err == nil {
			t.Errorf("parseMonths(%q) succeeded, want error", in)
		}
	}
}

func TestParsePercent(t *testing.T) {
	valid := map[string]float64{
		"5":      0.05,
		"5%":     0.05,
		" 2.5 %": 0.025,
		"-10%":   -0.10,
	}
	for in, want := range valid {
		got, err := parsePercent(in)
		if err != nil {
			t.Errorf("parsePercent(%q): %v", in, err)
			continue
		}
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("parsePercent(%q) = %v, want %v", in, got, want)
		}
	}

	for _, in := range []string{"", "%", "x%", "x"} {
		if _, err := parsePercent(in); err == nil {
			t.Errorf("parsePercent(%q) succeeded, want error", in)
		}
	}
}

func TestParseAnnualRate(t *testing.T) {
	fixed, err := parseAnnualRate("5")
	if err != nil {
		t.Fatal(err)
	}
	if fixed.PerInterval != nil || fixed.Fixed != 0.05 {
		t.Fatalf("fixed = %+v", fixed)
	}

	list, err := parseAnnualRate(" 1% , 2% , 3% ")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.PerInterval) != 3 || list.PerInterval[2] != 0.03 {
		t.Fatalf("list = %+v", list)
	}

	for _, in := range []string{"", "1,,2", "1,x"} {
		if _, err := parseAnnualRate(in); err == nil {
			t.Errorf("parseAnnualRate(%q) succeeded, want error", in)
		}
	}
}

func TestConvertRateToInterval(t *testing.T) {
	monthly := convertRateToInterval(model.RateSpec{Fixed: 0.12}, 1)
	if math.Abs(monthly.Fixed-0.01) > 1e-12 {
		t.Fatalf("monthly = %v", monthly.Fixed)
	}
	quarterly := convertRateToInterval(model.RateSpec{Fixed: 0.06}, 3)
	if math.Abs(quarterly.Fixed-0.015) > 1e-12 {
		t.Fatalf("quarterly = %v", quarterly.Fixed)
	}
	semiannual := convertRateToInterval(model.RateSpec{Fixed: 0.06}, 6)
	if math.Abs(semiannual.Fixed-0.03) > 1e-12 {
		t.Fatalf("semiannual = %v", semiannual.Fixed)
	}
	list := convertRateToInterval(model.RateSpec{PerInterval: []float64{0.12, 0.06}}, 3)
	if len(list.PerInterval) != 2 || math.Abs(list.PerInterval[0]-0.03) > 1e-12 || math.Abs(list.PerInterval[1]-0.015) > 1e-12 {
		t.Fatalf("list = %+v", list.PerInterval)
	}
}

func TestParseIncrease(t *testing.T) {
	none, err := parseIncrease("", 12)
	if err != nil {
		t.Fatal(err)
	}
	if none.Kind != model.IncreaseNone {
		t.Fatalf("none = %+v", none)
	}

	fixed, err := parseIncrease("50", 12)
	if err != nil {
		t.Fatal(err)
	}
	if fixed.Kind != model.IncreaseFixed || fixed.Value != 50 || fixed.Interval != 12 {
		t.Fatalf("fixed = %+v", fixed)
	}

	percent, err := parseIncrease("3%", 6)
	if err != nil {
		t.Fatal(err)
	}
	if percent.Kind != model.IncreasePercent || percent.Value != 0.03 || percent.Interval != 6 {
		t.Fatalf("percent = %+v", percent)
	}

	if _, err := parseIncrease("x", 12); err == nil {
		t.Fatal("expected error for fixed increase x")
	}
	if _, err := parseIncrease("x%", 12); err == nil {
		t.Fatal("expected error for percent increase x%")
	}
}

func TestBaseDefaults(t *testing.T) {
	cfg, err := ParseCompound([]string{
		"-rate", "5", "-interest-interval", "quarterly", "-duration", "1y",
		"-capital", "0", "-savings", "0",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.SavingsInterval != 1 {
		t.Fatalf("savings interval = %v, want 1", cfg.Params.SavingsInterval)
	}
	if cfg.Params.Increase.Kind != model.IncreaseNone {
		t.Fatalf("increase = %+v, want none", cfg.Params.Increase)
	}

	cfg, err = ParseCompound([]string{
		"-rate", "5", "-interest-interval", "yearly", "-duration", "1y",
		"-capital", "0", "-savings", "0", "-savings-increase", "3%",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Increase.Kind != model.IncreasePercent || cfg.Params.Increase.Interval != 12 {
		t.Fatalf("increase = %+v", cfg.Params.Increase)
	}
}

func TestParseCompoundDefaults(t *testing.T) {
	cfg, err := ParseCompound([]string{
		"-rate", "5", "-duration", "1y", "-capital", "0", "-savings", "0",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.InterestInterval != 12 {
		t.Fatalf("interest interval = %v, want 12", cfg.Params.InterestInterval)
	}
	if cfg.Params.SavingsInterval != 1 {
		t.Fatalf("savings interval = %v, want 1", cfg.Params.SavingsInterval)
	}
	if cfg.Params.Increase.Kind != model.IncreaseNone {
		t.Fatalf("increase = %+v, want none", cfg.Params.Increase)
	}
	if cfg.Params.StartCapital != 0 {
		t.Fatalf("capital = %v, want 0", cfg.Params.StartCapital)
	}
	if cfg.Output.Format != "table" || cfg.Output.Precision != 2 {
		t.Fatalf("output = %+v, want table/2", cfg.Output)
	}
}

func TestParseWithdrawDefaults(t *testing.T) {
	cfg, err := ParseWithdraw([]string{
		"-rate", "5", "-capital", "0", "-withdrawal", "100", "-duration", "1y",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.WithdrawalInterval != 1 {
		t.Fatalf("withdrawal interval = %v, want 1", cfg.Params.WithdrawalInterval)
	}
	if cfg.Params.WithdrawalIncrease.Kind != model.IncreaseNone {
		t.Fatalf("withdrawal increase = %+v, want none", cfg.Params.WithdrawalIncrease)
	}
}

func TestParseRequiredSavingsTargetIsRequired(t *testing.T) {
	_, err := ParseRequiredSavings([]string{
		"-rate", "5", "-duration", "1y", "-capital", "0",
	}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-target is required") {
		t.Fatalf("err = %v, want a missing target error", err)
	}
}

func TestParseTimeToTargetSavingsIsRequired(t *testing.T) {
	_, err := ParseTimeToTarget([]string{
		"-rate", "5", "-capital", "0", "-target", "1000",
	}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-savings is required") {
		t.Fatalf("err = %v, want a missing savings error", err)
	}
}

func TestParseCompoundValidationErrors(t *testing.T) {
	bad := [][]string{
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "-1", "-savings", "0"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-savings", "-1"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "NaN", "-savings", "0"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-savings", "Inf"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-savings", "0", "-savings-increase", "-50"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-savings", "0", "-savings-increase", "-100%"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-savings", "0", "-savings-interval", "0m"},
		{"-rate", "5", "-interest-interval", "0m", "-duration", "1y", "-capital", "0", "-savings", "0"},
	}
	for _, args := range bad {
		if _, err := ParseCompound(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestParseRequiredSavingsErrors(t *testing.T) {
	bad := [][]string{
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0"},                     // missing target
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "0", "-target", "0"},     // zero target
		{"-rate", "5", "-interest-interval", "yearly", "-capital", "0", "-target", "1000"},                     // missing duration
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "18m", "-capital", "0", "-target", "1000"}, // not a multiple
	}
	for _, args := range bad {
		if _, err := ParseRequiredSavings(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestParseTimeToTargetMaxDuration(t *testing.T) {
	cfg, err := ParseTimeToTarget([]string{
		"-rate", "5", "-interest-interval", "yearly", "-capital", "0", "-savings", "100", "-target", "1000", "-max-duration", "121m",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Duration != 120 {
		t.Fatalf("duration = %v, want 120", cfg.Params.Duration)
	}

	if _, err := ParseTimeToTarget([]string{
		"-rate", "5", "-interest-interval", "yearly", "-capital", "0", "-savings", "100", "-target", "1000", "-max-duration", "11m",
	}, io.Discard); err == nil {
		t.Fatal("expected an error when max-duration is shorter than one interest interval")
	}
}

func TestToolHelp(t *testing.T) {
	var buf bytes.Buffer
	_, err := ParseCompound([]string{"-h"}, &buf)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
	if !strings.Contains(buf.String(), "Usage: clinance compound") {
		t.Fatalf("help output = %q", buf.String())
	}
}

func TestToolHelpMarksRequiredAndDefaults(t *testing.T) {
	var buf bytes.Buffer
	_, err := ParseCompound([]string{"-h"}, &buf)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
	help := buf.String()
	for _, want := range []string{
		"Required flags:",
		"Optional flags:",
		"(required)",
		"(default: yearly)",
		"(default: monthly)",
		"(default: table)",
		"(default: 2)",
		"annual interest rate in percent",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help output does not contain %q:\n%s", want, help)
		}
	}
	required := strings.Index(help, "Required flags:")
	optional := strings.Index(help, "Optional flags:")
	if required == -1 || optional == -1 || required > optional {
		t.Errorf("help output does not put required flags first:\n%s", help)
	}
}

func TestToolHelpListsAllEnumOptions(t *testing.T) {
	var buf bytes.Buffer
	_, err := ParseCompound([]string{"-h"}, &buf)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
	help := buf.String()
	for _, want := range []string{
		"monthly, quarterly, semiannually, yearly, annually",
		"table, csv, json",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help output does not contain %q:\n%s", want, help)
		}
	}

	enum := strings.Index(help, "monthly, quarterly, semiannually, yearly, annually")
	also := strings.Index(help, "Also accepts <n>m or <n>y")
	def := strings.Index(help, "(default: yearly)")
	if enum == -1 || also == -1 || def == -1 || enum > also || also > def {
		t.Errorf("help output should list enum values, then the extra formats, then the default:\n%s", help)
	}
}

func TestWithdrawHelpListsAllBases(t *testing.T) {
	var buf bytes.Buffer
	_, err := ParseWithdraw([]string{"-h"}, &buf)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
	help := buf.String()
	for _, want := range []string{
		"initial, current",
		"(default: initial)",
		"(default: monthly)",
		"(default: 0)",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("help output does not contain %q:\n%s", want, help)
		}
	}
}

func TestUnknownFlag(t *testing.T) {
	if _, err := ParseCompound([]string{"-nope"}, io.Discard); err == nil {
		t.Fatal("expected an error")
	}
}
