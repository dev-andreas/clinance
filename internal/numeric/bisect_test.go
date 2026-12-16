package numeric

import (
	"errors"
	"math"
	"testing"
)

func TestBisectSqrt(t *testing.T) {
	f := func(x float64) (float64, error) { return x*x - 2, nil }
	got, err := Bisect(f, 0, 2, 1e-9, 200)
	if err != nil || math.Abs(got-math.Sqrt2) > 1e-8 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestBisectDecreasing(t *testing.T) {
	f := func(x float64) (float64, error) { return 10 - x, nil }
	got, err := Bisect(f, 20, 0, 1e-9, 200) // swapped bounds too
	if err != nil || math.Abs(got-10) > 1e-8 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestNoSignChange(t *testing.T) {
	f := func(x float64) (float64, error) { return x + 1, nil }
	if _, err := Bisect(f, 0, 5, 1e-6, 100); !errors.Is(err, ErrNoSignChange) {
		t.Fatalf("got %v", err)
	}
}

func TestExpandThenBisect(t *testing.T) {
	f := func(x float64) (float64, error) { return 3*x - 1000, nil }
	lo, hi, err := ExpandBracket(f, 0, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Bisect(f, lo, hi, 1e-9, 200)
	if err != nil || math.Abs(got-1000.0/3) > 1e-8 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestExpandUnreachable(t *testing.T) {
	f := func(x float64) (float64, error) { return -1, nil }
	if _, _, err := ExpandBracket(f, 0, 1, 20); !errors.Is(err, ErrNoSignChange) {
		t.Fatalf("got %v", err)
	}
}
