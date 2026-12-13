package simulate

// NoStop returns a stop criterion that never stops the simulation.
func NoStop() StopCriterion {
	return func(_ *SimulationResult) bool { return false }
}

// StopAtCapital returns a stop criterion that stops once capital reaches endingCapital.
func StopAtCapital(endingCapital float64) StopCriterion {
	return func(sr *SimulationResult) bool {
		return sr.Months[len(sr.Months)-1].Capital >= endingCapital
	}
}
