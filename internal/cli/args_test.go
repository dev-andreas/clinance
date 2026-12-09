package cli

import (
	"io"
	"testing"
)

func TestParseFixedRate(t *testing.T) {
	cfg, err := Parse([]string{"-rate", "5", "-interest-interval", "yearly", "-duration", "10y",
		"-capital", "1000", "-savings", "100", "-savings-interval", "monthly", "-savings-increase", "3%"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Periods() != 10 || cfg.Params.Rate.At(3) != 0.05 || cfg.Params.SavingsInterval != 1 {
		t.Fatalf("unexpected: %+v", cfg.Params)
	}
}

func TestParseRateList(t *testing.T) {
	cfg, err := Parse([]string{"-rate", "1,2,3", "-interest-interval", "yearly", "-duration", "3y"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Params.Rate.At(2) != 0.03 {
		t.Fatalf("unexpected: %+v", cfg.Params.Rate)
	}
}

func TestParseErrors(t *testing.T) {
	bad := [][]string{
		{"-rate", "1,2", "-interest-interval", "yearly", "-duration", "3y"}, // wrong list length
		{"-rate", "1", "-interest-interval", "yearly", "-duration", "18m"},  // not a multiple
		{"-rate", "1", "-interest-interval", "yearly"},                      // missing duration
	}
	for _, args := range bad {
		if _, err := Parse(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}