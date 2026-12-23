package stochastic

import (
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
	Seed uint64
	Workers int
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

// Values extracts one number per result
func Values[T any](results []T, f func(T) float64) []float64 {
	values := make([]float64, len(results))
	for i, r := range results {
		values[i] = f(r)
	}
	return values
}

// Fraction returns the share of results for which pred is true
func Fraction[T any](results []T, pred func(T) bool) float64 {
	if len(results) == 0 {
		return math.NaN()
	}
	n := 0
	for _, r := range results {
		if pred(r) {
			n++
		}
	}
	return float64(n) / float64(len(results))
}

// Percentile returns the p-th percentile (0..100) of values using linear
// interpolation. values is not modified. 
func Percentile(values []float64, p float64) float64 {
	if len(values) == 0 || math.IsNaN(p) {
		return math.NaN()
	}
	p = math.Min(math.Max(p, 0), 100)

	sorted := slices.Clone(values)
	slices.Sort(sorted)

	pos := p / 100 * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if sorted[lo] == sorted[hi] { // also avoids Inf-Inf = NaN
		return sorted[lo]
	}
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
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