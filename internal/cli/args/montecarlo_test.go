package args

import (
	"slices"
	"testing"
)

func TestParseMonteCarloPercentiles(t *testing.T) {
	tests := []struct {
		input   string
		want    []int
		wantErr bool
	}{
		{input: "5, 50,95", want: []int{5, 50, 95}},
		{input: "0,100", want: []int{0, 100}},
		{input: "99.9", wantErr: true},
		{input: "-1", wantErr: true},
		{input: "101", wantErr: true},
		{input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseMonteCarloPercentiles(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
