package cli

import (
	"io"
	"testing"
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
