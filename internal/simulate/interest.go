package simulate

// FixedInterestRate applies a fixed interest rate over the entire simulation duration.
func FixedInterestRate(rate float64) InterestRate {
	return func(int, *SimulationResult) float64 { return rate }
}
