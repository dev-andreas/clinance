package cli

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestParseInterval(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{input: "1m", want: 1},
		{input: "6m", want: 6},
		{input: "120m", want: 120},
		{input: "1y", want: 12},
		{input: "10y", want: 120},
		{input: "0m", wantErr: true},
		{input: "-1m", wantErr: true},
		{input: "1d", wantErr: true},
		{input: "m", wantErr: true},
		{input: "", wantErr: true},
		{input: "1.5y", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseInterval(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseAmount(t *testing.T) {
	tests := []struct {
		input     string
		allowZero bool
		want      float64
		wantErr   bool
	}{
		{input: "10000", want: 10000},
		{input: "2500.50", want: 2500.5},
		{input: "0", allowZero: true, want: 0},
		{input: "0", wantErr: true},
		{input: "-5", wantErr: true},
		{input: "-5", allowZero: true, wantErr: true},
		{input: "abc", wantErr: true},
		{input: "", wantErr: true},
		{input: "NaN", wantErr: true},
		{input: "Inf", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseAmount(tt.input, tt.allowZero)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParsePercent(t *testing.T) {
	tests := []struct {
		input   string
		want    float64
		wantErr bool
	}{
		{input: "0%", want: 0},
		{input: "5%", want: 0.05},
		{input: "2.5%", want: 0.025},
		{input: "-2%", want: -0.02},
		{input: "5", wantErr: true},
		{input: "%", wantErr: true},
		{input: "-100%", wantErr: true},
		{input: "-101%", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parsePercent(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseRates(t *testing.T) {
	tests := []struct {
		input        string
		wantRates    []float64
		wantInterval int
		wantErr      bool
	}{
		{input: "5%", wantRates: []float64{0.05}, wantInterval: 12},
		{input: "3.5%:1m", wantRates: []float64{0.035}, wantInterval: 1},
		{input: "2%,2.5%,3%", wantRates: []float64{0.02, 0.025, 0.03}, wantInterval: 12},
		{input: "2%,2.5%,3%:1y", wantRates: []float64{0.02, 0.025, 0.03}, wantInterval: 12},
		{input: "5", wantErr: true},
		{input: "5%:0m", wantErr: true},
		{input: "5%:", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			rates, interval, err := parseRates(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got rates=%v interval=%d", rates, interval)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if interval != tt.wantInterval {
				t.Errorf("interval: got %d, want %d", interval, tt.wantInterval)
			}
			if len(rates) != len(tt.wantRates) {
				t.Fatalf("rates: got %v, want %v", rates, tt.wantRates)
			}
			for i := range rates {
				if !almostEqual(rates[i], tt.wantRates[i]) {
					t.Errorf("rate %d: got %v, want %v", i, rates[i], tt.wantRates[i])
				}
			}
		})
	}
}

func TestParseContribution(t *testing.T) {
	tests := []struct {
		input        string
		wantAmount   float64
		wantInterval int
		wantErr      bool
	}{
		{input: "100", wantAmount: 100, wantInterval: 1},
		{input: "100:1m", wantAmount: 100, wantInterval: 1},
		{input: "500:1y", wantAmount: 500, wantInterval: 12},
		{input: "0", wantErr: true},
		{input: "-100", wantErr: true},
		{input: "100:0m", wantErr: true},
		{input: "100:", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			amount, interval, err := parseContribution(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got amount=%v interval=%d", amount, interval)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(amount, tt.wantAmount) || interval != tt.wantInterval {
				t.Errorf("got (%v, %d), want (%v, %d)", amount, interval, tt.wantAmount, tt.wantInterval)
			}
		})
	}
}

func TestParseIncrease(t *testing.T) {
	tests := []struct {
		input        string
		wantRate     float64
		wantInterval int
		wantErr      bool
	}{
		{input: "0%", wantRate: 0, wantInterval: 12},
		{input: "2%", wantRate: 0.02, wantInterval: 12},
		{input: "1%:6m", wantRate: 0.01, wantInterval: 6},
		{input: "2%:1y", wantRate: 0.02, wantInterval: 12},
		{input: "2", wantErr: true},
		{input: "2%:0m", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			rate, interval, err := parseIncrease(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got rate=%v interval=%d", rate, interval)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(rate, tt.wantRate) || interval != tt.wantInterval {
				t.Errorf("got (%v, %d), want (%v, %d)", rate, interval, tt.wantRate, tt.wantInterval)
			}
		})
	}
}

func TestParseWithdrawal(t *testing.T) {
	tests := []struct {
		input   string
		want    withdrawalSpec
		wantErr bool
	}{
		{
			input: "abs:1000",
			want:  withdrawalSpec{amount: 1000, interval: 1},
		},
		{
			input: "abs:1000:1m",
			want:  withdrawalSpec{amount: 1000, interval: 1},
		},
		{
			input: "abs:12000:1y",
			want:  withdrawalSpec{amount: 12000, interval: 12},
		},
		{
			input: "rel:4%",
			want:  withdrawalSpec{relative: true, fraction: 0.04, interval: 1, reference: 12},
		},
		{
			input: "rel:4%:1m:1y",
			want:  withdrawalSpec{relative: true, fraction: 0.04, interval: 1, reference: 12},
		},
		{
			input: "rel:4%:3m:1y",
			want:  withdrawalSpec{relative: true, fraction: 0.04, interval: 3, reference: 12},
		},
		{input: "1000", wantErr: true},
		{input: "abs:", wantErr: true},
		{input: "abs:0", wantErr: true},
		{input: "abs:1000:1y:1m", wantErr: true},
		{input: "rel:4", wantErr: true},
		{input: "rel:0%", wantErr: true},
		{input: "rel:4%:1m", wantErr: true},
		{input: "rel:4%:1m:1y:2m", wantErr: true},
		{input: "foo:1", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseWithdrawal(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.relative != tt.want.relative ||
				!almostEqual(got.amount, tt.want.amount) ||
				!almostEqual(got.fraction, tt.want.fraction) ||
				got.interval != tt.want.interval ||
				got.reference != tt.want.reference {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseStopAt(t *testing.T) {
	tests := []struct {
		input   string
		want    float64
		wantSet bool
		wantErr bool
	}{
		{input: "none", want: 0, wantSet: false},
		{input: "capital:0", want: 0, wantSet: true},
		{input: "capital:1000000", want: 1000000, wantSet: true},
		{input: "capital:-1", wantErr: true},
		{input: "capital:", wantErr: true},
		{input: "other:1", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			target, set, err := parseStopAt(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got target=%v set=%v", target, set)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if set != tt.wantSet || !almostEqual(target, tt.want) {
				t.Errorf("got (%v, %v), want (%v, %v)", target, set, tt.want, tt.wantSet)
			}
		})
	}
}

func TestParseFormat(t *testing.T) {
	for _, input := range []string{"table", "csv", "yaml"} {
		got, err := parseFormat(input)
		if err != nil {
			t.Fatalf("parseFormat(%q) unexpected error: %v", input, err)
		}
		if string(got) != input {
			t.Errorf("got %q, want %q", got, input)
		}
	}

	if _, err := parseFormat("json"); err == nil {
		t.Error("expected error for unsupported format")
	}
}
