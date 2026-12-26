package stochastic

import (
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func draw(rng *rand.Rand, _ int) (float64, error) { return rng.Float64(), nil }

func TestRunReproducibleIndependentOfWorkers(t *testing.T) {
	a, err := RunMonteCarlo(MonteCarloConfig{Runs: 1000, Seed: 5, Workers: 1}, draw)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := RunMonteCarlo(MonteCarloConfig{Runs: 1000, Seed: 5, Workers: 8}, draw)
	c, _ := RunMonteCarlo(MonteCarloConfig{Runs: 1000, Seed: 6, Workers: 8}, draw)
	if !slices.Equal(a, b) {
		t.Fatal("results depend on worker count")
	}
	if slices.Equal(a, c) {
		t.Fatal("different seeds gave identical results")
	}
}

func TestRunReturnsLowestFailingRun(t *testing.T) {
	boom := errors.New("boom")
	_, err := RunMonteCarlo(MonteCarloConfig{Runs: 100, Seed: 1, Workers: 1}, func(_ *rand.Rand, run int) (int, error) {
		if run >= 10 {
			return 0, boom
		}
		return run, nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("expected boom, got %v", err)
	}
}

func TestRunInvalidConfig(t *testing.T) {
	if _, err := RunMonteCarlo(MonteCarloConfig{Runs: 0}, draw); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("got %v", err)
	}
}

func TestGetPercentilesInterpolatesWithoutModifyingValues(t *testing.T) {
	values := []float64{4, 1, 3, 2, 5}
	original := slices.Clone(values)
	got, err := GetPercentiles(values, []float64{50, 25, 0, 100})
	if err != nil {
		t.Fatal(err)
	}

	want := []Percentile{
		{Percentile: 50, Value: 3},
		{Percentile: 25, Value: 2},
		{Percentile: 0, Value: 1},
		{Percentile: 100, Value: 5},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !slices.Equal(values, original) {
		t.Fatal("input values were modified")
	}
}

func TestGetPercentilesLinearlyInterpolates(t *testing.T) {
	got, err := GetPercentiles([]float64{20, 10}, []float64{25, 75})
	if err != nil {
		t.Fatal(err)
	}
	want := []Percentile{
		{Percentile: 25, Value: 12.5},
		{Percentile: 75, Value: 17.5},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGetPercentilesHandlesDegenerateInputs(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		ps     []float64
		want   []Percentile
	}{
		{
			name:   "single value",
			values: []float64{7},
			ps:     []float64{0, 50, 100},
			want: []Percentile{
				{Percentile: 0, Value: 7},
				{Percentile: 50, Value: 7},
				{Percentile: 100, Value: 7},
			},
		},
		{
			name:   "duplicate values",
			values: []float64{4, 4, 4},
			ps:     []float64{25, 50, 75},
			want: []Percentile{
				{Percentile: 25, Value: 4},
				{Percentile: 50, Value: 4},
				{Percentile: 75, Value: 4},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetPercentiles(tt.values, tt.ps)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}

	got, err := GetPercentiles([]float64{1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("got %v, want an empty result", got)
	}
}

func TestGetPercentilesHandlesExtremeAndInfiniteValues(t *testing.T) {
	got, err := GetPercentiles([]float64{-math.MaxFloat64, math.MaxFloat64}, []float64{50})
	if err != nil {
		t.Fatal(err)
	}
	if want := (Percentile{Percentile: 50, Value: 0}); !slices.Equal(got, []Percentile{want}) {
		t.Fatalf("got %v, want %v", got, want)
	}

	got, err = GetPercentiles([]float64{math.Inf(-1), 0, math.Inf(1)}, []float64{25, 75})
	if err != nil {
		t.Fatal(err)
	}
	want := []Percentile{
		{Percentile: 25, Value: math.Inf(-1)},
		{Percentile: 75, Value: math.Inf(1)},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	if _, err := GetPercentiles([]float64{math.Inf(-1), math.Inf(1)}, []float64{50}); err == nil {
		t.Fatal("expected an error interpolating between opposite infinities")
	}
}

func TestGetPercentilesClampsAndHandlesInfinities(t *testing.T) {
	got, err := GetPercentiles([]float64{1, math.Inf(1), math.Inf(1)}, []float64{-1, 90, 101})
	if err != nil {
		t.Fatal(err)
	}
	want := []Percentile{
		{Percentile: 0, Value: 1},
		{Percentile: 90, Value: math.Inf(1)},
		{Percentile: 100, Value: math.Inf(1)},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGetPercentilesRejectsInvalidInputs(t *testing.T) {
	if _, err := GetPercentiles(nil, []float64{50}); err == nil {
		t.Fatal("expected an error for empty values")
	}
	if _, err := GetPercentiles([]float64{1, 2}, []float64{math.NaN()}); err == nil {
		t.Fatal("expected an error for a NaN percentile")
	}
	if _, err := GetPercentiles([]float64{1, math.NaN()}, []float64{50}); err == nil {
		t.Fatal("expected an error for NaN values")
	}
}
