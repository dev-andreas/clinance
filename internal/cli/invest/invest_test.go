package invest

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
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
