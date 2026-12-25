package stochastic

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
)

var ErrInvalidConfig = errors.New("invalid monte carlo config")

type MonteCarloConfig struct {
	Runs int
	// Seed makes a batch reproducible. The same seed always yields the same
	// results, independent of Workers.
	Seed    uint64
	Workers int
}

type Percentile struct {
	Percentile float64
	Value      float64
}

// Trial runs one Monte Carlo simulation. rng is seeded from the config's Seed
// and the 0-based run index, whose result is stored at results[run].
type Trial[T any] func(rng *rand.Rand, run int) (T, error)

// RunMonteCarlo executes cfg.Runs trials in parallel and returns their results in run
// order. If any trial fails, remaining trials are skipped and the error of the
// lowest failing run index is returned.
func RunMonteCarlo[T any](cfg MonteCarloConfig, trial Trial[T]) ([]T, error) {
	if cfg.Runs <= 0 {
		return nil, fmt.Errorf("%w: runs must be greater than 0", ErrInvalidConfig)
	}
	if cfg.Workers < 0 {
		return nil, fmt.Errorf("%w: workers must not be negative", ErrInvalidConfig)
	}
	if trial == nil {
		return nil, fmt.Errorf("%w: trial must not be nil", ErrInvalidConfig)
	}

	workers := cfg.Workers
	if workers == 0 {
		workers = runtime.NumCPU()
	}
	workers = min(workers, cfg.Runs)

	results := make([]T, cfg.Runs)
	errs := make([]error, cfg.Runs)

	var failed atomic.Bool
	jobs := make(chan int)
	var wg sync.WaitGroup

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if failed.Load() {
					continue // drain remaining jobs without work
				}
				rng := rand.New(rand.NewPCG(cfg.Seed, uint64(i)))
				res, err := trial(rng, i)
				if err != nil {
					errs[i] = err
					failed.Store(true)
					continue
				}
				results[i] = res
			}
		}()
	}

	for i := range cfg.Runs {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("run %d: %w", i, err)
		}
	}
	return results, nil
}

// GetValues extracts one number per result
func GetValues[T any, U cmp.Ordered](results []T, f func(T) U) []U {
	values := make([]U, len(results))
	for i, r := range results {
		values[i] = f(r)
	}
	return values
}

// GetPercentiles returns the requested percentiles (0..100) of values using
// linear interpolation. Values is not modified.
func GetPercentiles(values []float64, percentiles []float64) ([]Percentile, error) {
	if len(values) == 0 {
		return nil, errors.New("cannot calculate percentiles of empty values")
	}

	sorted := slices.Clone(values)
	for _, value := range sorted {
		if math.IsNaN(value) {
			return nil, errors.New("cannot calculate percentiles with NaN values")
		}
	}
	slices.Sort(sorted)

	results := make([]Percentile, len(percentiles))
	for i, p := range percentiles {
		if math.IsNaN(p) {
			return nil, fmt.Errorf("percentile at index %d is NaN", i)
		}
		p = math.Min(math.Max(p, 0), 100)
		position := p / 100 * float64(len(sorted)-1)
		low := int(math.Floor(position))
		high := int(math.Ceil(position))

		value := sorted[low]
		if low != high && sorted[low] != sorted[high] {
			if math.IsInf(sorted[low], -1) {
				if math.IsInf(sorted[high], 1) {
					return nil, errors.New("cannot interpolate between -Inf and +Inf")
				}
				value = math.Inf(-1)
			} else {
				fraction := position-float64(low)
				value = sorted[low]*(1-fraction) + sorted[high]*fraction
			}
		}
		results[i] = Percentile{Percentile: p, Value: value}
	}
	return results, nil
}

type RateGenerator func(rng *rand.Rand, periods int) []float64

func LogNormalGenerator(mean, stddev float64) RateGenerator {
	m := 1 + mean
	sigma2 := math.Log(1 + (stddev*stddev)/(m*m))
	sigma := math.Sqrt(sigma2)
	mu := math.Log(m) - sigma2/2

	return func(rng *rand.Rand, periods int) []float64 {
		rates := make([]float64, periods)
		for i := range rates {
			rates[i] = math.Exp(mu+sigma*rng.NormFloat64()) - 1
		}
		return rates
	}
}
