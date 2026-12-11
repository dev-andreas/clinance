package model

import (
	"math"
	"strings"
	"testing"
)

func validParams() Params {
	return Params{
		Rate:             RateSpec{Fixed: 0.05},
		InterestInterval: 12,
		StartCapital:     1000,
		Savings:          100,
		SavingsInterval:  1,
		Increase:         Increase{Kind: IncreasePercent, Value: 0.03, Interval: 12},
		Duration:         120,
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Params)
		wantErr string
	}{
		{name: "valid"},
		{name: "zero interest interval", mutate: func(p *Params) { p.InterestInterval = 0 }, wantErr: "interest interval must be positive"},
		{name: "negative interest interval", mutate: func(p *Params) { p.InterestInterval = -1 }, wantErr: "interest interval must be positive"},
		{name: "zero duration", mutate: func(p *Params) { p.Duration = 0 }, wantErr: "duration must be positive"},
		{name: "duration not multiple", mutate: func(p *Params) { p.Duration = 18 }, wantErr: "multiple of the interest interval"},
		{name: "zero savings interval", mutate: func(p *Params) { p.SavingsInterval = 0 }, wantErr: "savings interval must be positive"},
		{name: "negative savings interval", mutate: func(p *Params) { p.SavingsInterval = -1 }, wantErr: "savings interval must be positive"},
		{name: "negative capital", mutate: func(p *Params) { p.StartCapital = -1 }, wantErr: "starting capital must not be negative"},
		{name: "negative savings", mutate: func(p *Params) { p.Savings = -1 }, wantErr: "savings must not be negative"},
		{name: "increase without interval", mutate: func(p *Params) { p.Increase.Interval = 0 }, wantErr: "savings increase interval must be positive"},
		{name: "percent increase of -100%", mutate: func(p *Params) { p.Increase.Value = -1 }, wantErr: "greater than -100%"},
		{name: "negative fixed increase", mutate: func(p *Params) {
			p.Increase = Increase{Kind: IncreaseFixed, Value: -1, Interval: 12}
		}, wantErr: "fixed savings increase must not be negative"},
		{name: "NaN capital", mutate: func(p *Params) { p.StartCapital = math.NaN() }, wantErr: "starting capital must be finite"},
		{name: "infinite capital", mutate: func(p *Params) { p.StartCapital = math.Inf(1) }, wantErr: "starting capital must be finite"},
		{name: "NaN savings", mutate: func(p *Params) { p.Savings = math.NaN() }, wantErr: "savings must be finite"},
		{name: "infinite increase", mutate: func(p *Params) { p.Increase.Value = math.Inf(1) }, wantErr: "savings increase must be finite"},
		{name: "NaN rate", mutate: func(p *Params) { p.Rate = RateSpec{Fixed: math.NaN()} }, wantErr: "interest rates must be finite"},
		{name: "rate of -100%", mutate: func(p *Params) { p.Rate = RateSpec{Fixed: -1} }, wantErr: "interest rates must be greater than -100%"},
		{name: "wrong rate count", mutate: func(p *Params) {
			p.Rate = RateSpec{PerInterval: []float64{0.1}}
			p.Duration = 24
		}, wantErr: "got 1 interest rates"},
		{name: "invalid rate in list", mutate: func(p *Params) {
			p.Rate = RateSpec{PerInterval: []float64{0.1, -1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1, 0.1}}
		}, wantErr: "interest rates must be greater than -100%"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validParams()
			if tt.mutate != nil {
				tt.mutate(&p)
			}
			err := p.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error %q does not contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestRateSpecAt(t *testing.T) {
	fixed := RateSpec{Fixed: 0.02}
	if got := fixed.At(7); got != 0.02 {
		t.Fatalf("fixed rate = %v", got)
	}
	list := RateSpec{PerInterval: []float64{0.01, 0.02, 0.03}}
	if got := list.At(1); got != 0.02 {
		t.Fatalf("list rate = %v", got)
	}
}

func TestIncreaseApply(t *testing.T) {
	if got := (Increase{}).Apply(100); got != 100 {
		t.Fatalf("none = %v", got)
	}
	if got := (Increase{Kind: IncreaseFixed, Value: 50}).Apply(100); got != 150 {
		t.Fatalf("fixed = %v", got)
	}
	if got := (Increase{Kind: IncreasePercent, Value: 0.03}).Apply(100); got != 103 {
		t.Fatalf("percent = %v", got)
	}
	if got := (Increase{Kind: IncreasePercent, Value: -0.5}).Apply(100); got != 50 {
		t.Fatalf("negative percent = %v", got)
	}
}

func TestResultAccessors(t *testing.T) {
	empty := Result{StartCapital: 500}
	if empty.Final() != 500 || empty.TotalContributed() != 500 || empty.TotalInterest() != 0 {
		t.Fatalf("empty result: %+v", empty)
	}

	res := Result{
		StartCapital: 500,
		Periods: []Period{
			{Interest: 10, Contributions: 600, Balance: 610},
			{Interest: 15, Contributions: 700, Balance: 715},
		},
	}
	if got := res.Final(); got != 715 {
		t.Fatalf("final = %v", got)
	}
	if got := res.TotalContributed(); got != 700 {
		t.Fatalf("contributed = %v", got)
	}
	if got := res.TotalInterest(); got != 25 {
		t.Fatalf("interest = %v", got)
	}
}

func TestPeriods(t *testing.T) {
	p := Params{InterestInterval: 3, Duration: 12}
	if got := p.Periods(); got != 4 {
		t.Fatalf("periods = %d", got)
	}
}
