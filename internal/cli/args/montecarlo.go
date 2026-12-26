package args

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"

	"github.com/dev-andreas/clinance/internal/stochastic"
	ucli "github.com/urfave/cli/v3"
)

const defaultMonteCarloRuns = "10000"
const defaultMonteCarloPercentiles = "5,10,20,30,40,50,60,70,80,90,95"

func runtimeWorkers() int { return runtime.NumCPU() }

func MonteCarloFlags() []ucli.Flag {
	return []ucli.Flag{
		&ucli.StringFlag{Name: "runs", Value: defaultMonteCarloRuns},
		&ucli.StringFlag{Name: "seed"},
		&ucli.StringFlag{Name: "workers", Value: strconv.Itoa(runtimeWorkers())},
		&ucli.StringFlag{Name: "percentiles", Value: defaultMonteCarloPercentiles},
	}
}

func ParseMonteCarloPercentiles(cmd *ucli.Command) ([]float64, error) {
	parts := strings.Split(cmd.String("percentiles"), ",")
	percentiles := make([]float64, len(parts))
	for i, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 100 {
			return nil, FlagError(cmd, "percentiles", fmt.Errorf("expected comma-separated numbers from 0 to 100"))
		}
		percentiles[i] = value
	}
	return percentiles, nil
}

func ParseMonteCarloConfig(cmd *ucli.Command) (stochastic.MonteCarloConfig, error) {
	runs, err := ParsePositiveInt(cmd.String("runs"))
	if err != nil {
		return stochastic.MonteCarloConfig{}, FlagError(cmd, "runs", err)
	}
	workers, err := ParsePositiveInt(cmd.String("workers"))
	if err != nil {
		return stochastic.MonteCarloConfig{}, FlagError(cmd, "workers", err)
	}

	seedText := cmd.String("seed")
	var seed uint64
	if seedText == "" {
		var data [8]byte
		if _, err := rand.Read(data[:]); err != nil {
			return stochastic.MonteCarloConfig{}, fmt.Errorf("generate a random seed: %w", err)
		}
		seed = binary.LittleEndian.Uint64(data[:])
	} else {
		seed, err = strconv.ParseUint(seedText, 10, 64)
		if err != nil {
			return stochastic.MonteCarloConfig{}, FlagError(cmd, "seed", fmt.Errorf("expected a non-negative whole number"))
		}
	}
	return stochastic.MonteCarloConfig{Runs: runs, Seed: seed, Workers: workers}, nil
}
