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

func TestPercentileAndFraction(t *testing.T) {
	v := []float64{4, 1, 3, 2, 5}
	if got := Percentile(v, 50); got != 3 {
		t.Fatalf("median %v", got)
	}
	if got := Percentile(v, 25); got != 2 {
		t.Fatalf("p25 %v", got)
	}
	if v[0] != 4 {
		t.Fatal("input modified")
	}
	if got := Percentile([]float64{1, math.Inf(1), math.Inf(1)}, 90); !math.IsInf(got, 1) {
		t.Fatalf("expected +Inf, got %v", got)
	}
	if got := Fraction(v, func(x float64) bool { return x > 2 }); got != 0.6 {
		t.Fatalf("fraction %v", got)
	}
}
