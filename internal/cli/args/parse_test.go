package args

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
			got, err := ParseInterval(tt.input)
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

func TestParsePositiveInt(t *testing.T) {
	tests := []struct {
		input   string
		want    int
		wantErr bool
	}{
		{input: "1", want: 1},
		{input: "10000", want: 10000},
		{input: " 42 ", want: 42},
		{input: "0", wantErr: true},
		{input: "-1", wantErr: true},
		{input: "1.5", wantErr: true},
		{input: "abc", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParsePositiveInt(tt.input)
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

func TestParsePositiveFloat(t *testing.T) {
	tests := []struct {
		input   string
		want    float64
		wantErr bool
	}{
		{input: "0.01", want: 0.01},
		{input: " 1e-6 ", want: 1e-6},
		{input: "0", wantErr: true},
		{input: "-1", wantErr: true},
		{input: "NaN", wantErr: true},
		{input: "Inf", wantErr: true},
		{input: "abc", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParsePositiveFloat(tt.input)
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
			got, err := ParseAmount(tt.input, tt.allowZero)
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
			got, err := ParsePercent(tt.input)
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
			rates, interval, err := ParseRates(tt.input)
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
			rate, interval, err := ParseIncrease(tt.input)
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
