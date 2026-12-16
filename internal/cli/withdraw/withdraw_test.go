package withdraw

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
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
