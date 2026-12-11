package cli

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/dev-andreas/finance-planner/internal/model"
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
	if cfg.Params.Periods() != 10 || cfg.Params.Rate.At(3) != 0.05 || cfg.Params.SavingsInterval != 1 {
		t.Fatalf("unexpected params: %+v", cfg.Params)
	}
	if cfg.Output.Format != "json" || cfg.Output.Precision != 3 {
		t.Fatalf("unexpected output: %+v", cfg.Output)
	}
}

func TestParseRateList(t *testing.T) {
	cfg, err := ParseCompound([]string{
		"-rate", "1,2,3", "-interest-interval", "yearly", "-duration", "3y",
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
		{"-rate", "1,2", "-interest-interval", "yearly", "-duration", "3y"}, // wrong list length
		{"-rate", "1", "-interest-interval", "yearly", "-duration", "18m"},  // not a multiple
		{"-rate", "1", "-interest-interval", "yearly"},                      // missing duration
		{"-rate", "1", "-interest-interval", "yearly", "-duration", "1y", "-precision", "-1"},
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
		"-savings-interval", "monthly", "-target", "30000",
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
		"-rate", "5", "-interest-interval", "yearly",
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
		"-rate", "1,2,3", "-interest-interval", "yearly",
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
			"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-target", target,
		}, io.Discard); err == nil {
			t.Errorf("required-savings accepted target %q", target)
		}
		if _, err := ParseTimeToTarget([]string{
			"-rate", "5", "-interest-interval", "yearly", "-target", target,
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

func TestParseRate(t *testing.T) {
	fixed, err := parseRate("5")
	if err != nil {
		t.Fatal(err)
	}
	if fixed.PerInterval != nil || fixed.Fixed != 0.05 {
		t.Fatalf("fixed = %+v", fixed)
	}

	list, err := parseRate(" 1% , 2% , 3% ")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.PerInterval) != 3 || list.PerInterval[2] != 0.03 {
		t.Fatalf("list = %+v", list)
	}

	for _, in := range []string{"", "1,,2", "1,x"} {
		if _, err := parseRate(in); err == nil {
			t.Errorf("parseRate(%q) succeeded, want error", in)
		}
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
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.SavingsInterval != 3 {
		t.Fatalf("savings interval = %v, want 3", cfg.Params.SavingsInterval)
	}
	if cfg.Params.Increase.Kind != model.IncreaseNone {
		t.Fatalf("increase = %+v, want none", cfg.Params.Increase)
	}

	cfg, err = ParseCompound([]string{
		"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-savings-increase", "3%",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Increase.Kind != model.IncreasePercent || cfg.Params.Increase.Interval != 12 {
		t.Fatalf("increase = %+v", cfg.Params.Increase)
	}
}

func TestParseCompoundValidationErrors(t *testing.T) {
	bad := [][]string{
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "-1"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-savings", "-1"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-capital", "NaN"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-savings", "Inf"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-savings-increase", "-50"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-savings-increase", "-100%"},
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-savings-interval", "0m"},
		{"-rate", "5", "-interest-interval", "0m", "-duration", "1y"},
	}
	for _, args := range bad {
		if _, err := ParseCompound(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestParseRequiredSavingsErrors(t *testing.T) {
	bad := [][]string{
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y"},                     // missing target
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "1y", "-target", "0"},     // zero target
		{"-rate", "5", "-interest-interval", "yearly", "-target", "1000"},                     // missing duration
		{"-rate", "5", "-interest-interval", "yearly", "-duration", "18m", "-target", "1000"}, // not a multiple
	}
	for _, args := range bad {
		if _, err := ParseRequiredSavings(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestParseTimeToTargetMaxDuration(t *testing.T) {
	cfg, err := ParseTimeToTarget([]string{
		"-rate", "5", "-interest-interval", "yearly", "-target", "1000", "-max-duration", "121m",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Duration != 120 {
		t.Fatalf("duration = %v, want 120", cfg.Params.Duration)
	}

	if _, err := ParseTimeToTarget([]string{
		"-rate", "5", "-interest-interval", "yearly", "-target", "1000", "-max-duration", "11m",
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
	if !strings.Contains(buf.String(), "Usage: finance-planner compound") {
		t.Fatalf("help output = %q", buf.String())
	}
}

func TestUnknownFlag(t *testing.T) {
	if _, err := ParseCompound([]string{"-nope"}, io.Discard); err == nil {
		t.Fatal("expected an error")
	}
}
