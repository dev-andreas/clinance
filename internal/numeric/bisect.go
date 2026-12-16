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

// BisectFunc is a one-dimensional function whose root is searched.
// It may fail, e.g. because an underlying simulation rejects its input.
// To solve for one argument of a multi-argument function, bind the other
// arguments in a closure.
type BisectFunc func(x float64) (float64, error)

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
func Bisect(f BisectFunc, lo, hi, tolerance float64, maxIterations int) (float64, error) {
	if f == nil || math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return 0, fmt.Errorf("%w: need a function and finite bounds", ErrInvalidArgument)
	}
	if tolerance <= 0 || math.IsNaN(tolerance) {
		return 0, fmt.Errorf("%w: tolerance must be > 0", ErrInvalidArgument)
	}
	if maxIterations <= 0 {
		return 0, fmt.Errorf("%w: maxIterations must be > 0", ErrInvalidArgument)
	}
	if lo > hi {
		lo, hi = hi, lo
	}

	fLo, err := eval(f, lo)
	if err != nil {
		return 0, err
	}
	if fLo == 0 {
		return lo, nil
	}
	fHi, err := eval(f, hi)
	if err != nil {
		return 0, err
	}
	if fHi == 0 {
		return hi, nil
	}
	if (fLo < 0) == (fHi < 0) {
		return 0, fmt.Errorf("%w: f(%g)=%g, f(%g)=%g", ErrNoSignChange, lo, fLo, hi, fHi)
	}

	for range maxIterations {
		if hi-lo <= tolerance {
			return lo + (hi-lo)/2, nil
		}
		mid := lo + (hi-lo)/2 // avoids overflow of lo+hi
		fMid, err := eval(f, mid)
		if err != nil {
			return 0, err
		}
		if fMid == 0 {
			return mid, nil
		}
		if (fMid < 0) == (fLo < 0) {
			lo, fLo = mid, fMid // root is in the upper half
		} else {
			hi = mid // root is in the lower half
		}
	}
	return lo + (hi-lo)/2, ErrNotConverged
}

// ExpandBracket widens [lo, hi] upwards until f changes sign over it, by
// repeatedly doubling the interval width. Use it when only a lower bound and
// a rough scale of the root are known. The returned interval can be passed
// directly to Bisect.
//
// It gives up with ErrNoSignChange after maxExpansions doublings.
func ExpandBracket(f BisectFunc, lo, hi float64, maxExpansions int) (float64, float64, error) {
	if f == nil || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return 0, 0, fmt.Errorf("%w: need a function and finite lo < hi", ErrInvalidArgument)
	}
	fLo, err := eval(f, lo)
	if err != nil {
		return 0, 0, err
	}
	for range maxExpansions + 1 {
		fHi, err := eval(f, hi)
		if err != nil {
			return 0, 0, err
		}
		if fLo == 0 || fHi == 0 || (fLo < 0) != (fHi < 0) {
			return lo, hi, nil
		}
		// No sign change up to hi, so the root (if any) lies further up.
		// Move lo up too to keep the next bisection bracket tight.
		width := hi - lo
		lo, fLo = hi, fHi
		hi = lo + 2*width
	}
	return 0, 0, fmt.Errorf("%w: no sign change after %d expansions", ErrNoSignChange, maxExpansions)
}

// eval calls f and rejects NaN results, which would silently break the
// sign comparisons in the search.
func eval(f BisectFunc, x float64) (float64, error) {
	y, err := f(x)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(y) {
		return 0, fmt.Errorf("%w: f(%g) is NaN", ErrInvalidArgument, x)
	}
	return y, nil
}