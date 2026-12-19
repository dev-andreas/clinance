package numeric

import (
	"errors"
	"math"
	"testing"
)

func TestBisectSqrt(t *testing.T) {
	f := func(x float64) (float64, int, error) { return x*x - 2, 10, nil }
	got, val, err := Bisect(f, 0, 2, 1e-9, 200)
	if err != nil || math.Abs(got-math.Sqrt2) > 1e-8 || val != 10 {
		t.Fatalf("got %v, %v, %v", got, val, err)
	}
}

func TestBisectDecreasing(t *testing.T) {
	f := func(x float64) (float64, int, error) { return 10 - x, 10, nil }
	got, val, err := Bisect(f, 20, 0, 1e-9, 200) // swapped bounds too
	if err != nil || math.Abs(got-10) > 1e-8 || val != 10 {
		t.Fatalf("got %v, %v, %v", got, val, err)
	}
}

func TestNoSignChange(t *testing.T) {
	f := func(x float64) (float64, int, error) { return x + 1, 10, nil }
	if _, _, err := Bisect(f, 0, 5, 1e-6, 100); !errors.Is(err, ErrNoSignChange) {
		t.Fatalf("got %v", err)
	}
}
