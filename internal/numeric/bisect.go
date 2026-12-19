// Package numeric contains small, dependency-free numerical helpers.
package numeric

import (
	"errors"
	"fmt"
	"math"
)

var (
	// ErrInvalidArgument indicates invalid bracket, tolerance or iteration limit.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrNoSignChange indicates that f does not change sign over the interval,
	// so no root is guaranteed to lie inside it.
	ErrNoSignChange = errors.New("function does not change sign over interval")
	// ErrNotConverged indicates that the iteration limit was reached first.
	ErrNotConverged = errors.New("did not converge within iteration limit")
)

// FloatFunc is a one-dimensional function whose root is searched.
// It may fail, e.g. because an underlying simulation rejects its input.
// To solve for one argument of a multi-argument function, bind the other
// arguments in a closure.
type FloatFunc [T any]func(x float64) (float64, T, error)

// Bisect finds an x in [lo, hi] with f(x) ≈ 0 using the bisection method.
//
// Requirements:
//   - f must be continuous on [lo, hi].
//   - f(lo) and f(hi) must have opposite signs (or one of them is exactly 0).
//     Works for increasing and decreasing functions alike.
//
// The search stops once the bracket is no wider than tolerance (absolute, in x),
// so the returned x is within tolerance/2 of a root. If maxIterations is
// reached first, the best estimate is returned together with ErrNotConverged.
//
// Cost: at most 2 + ceil(log2((hi-lo)/tolerance)) evaluations of f.
func Bisect[T any](f FloatFunc[T], lo, hi, tolerance float64, maxIterations int) (float64, T, error) {
	var zero T
	if f == nil || math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return 0, zero, fmt.Errorf("%w: need a function and finite bounds", ErrInvalidArgument)
	}
	if tolerance <= 0 || math.IsNaN(tolerance) {
		return 0, zero, fmt.Errorf("%w: tolerance must be > 0", ErrInvalidArgument)
	}
	if maxIterations <= 0 {
		return 0, zero, fmt.Errorf("%w: maxIterations must be > 0", ErrInvalidArgument)
	}
	if lo > hi {
		lo, hi = hi, lo
	}

	fLo, t, err := eval(f, lo)
	if err != nil {
		return 0, zero, err
	}
	if fLo == 0 {
		return lo, t, nil
	}
	fHi, t, err := eval(f, hi)
	if err != nil {
		return 0, zero, err
	}
	if fHi == 0 {
		return hi, t, nil
	}
	if (fLo < 0) == (fHi < 0) {
		return 0, zero, fmt.Errorf("%w: f(%g)=%g, f(%g)=%g", ErrNoSignChange, lo, fLo, hi, fHi)
	}

	for range maxIterations {
		mid := lo + (hi-lo)/2 // avoids overflow of lo+hi
		fMid, t, err := eval(f, mid)

		if hi-lo <= tolerance {
			return lo + (hi-lo)/2, t, nil
		}

		if err != nil {
			return 0, zero, err
		}
		if fMid == 0 {
			return mid, t, nil
		}
		if (fMid < 0) == (fLo < 0) {
			lo = mid // root is in the upper half
		} else {
			hi = mid // root is in the lower half
		}
	}
	return lo + (hi-lo)/2, zero, ErrNotConverged
}

// eval calls f and rejects NaN results, which would silently break the
// sign comparisons in the search.
func eval[T any](f FloatFunc[T], x float64) (float64, T, error) {
	var zero T
	y, t, err := f(x)
	if err != nil {
		return 0, zero, err
	}
	if math.IsNaN(y) {
		return 0, zero, fmt.Errorf("%w: f(%g) is NaN", ErrInvalidArgument, x)
	}
	return y, t, nil
}