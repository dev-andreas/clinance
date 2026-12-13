package simulate

// NoStop returns a stop criterion that never stops the simulation.
func NoStop() StopCriterion {
	return func(_ *SimulationResult) bool { return false }
}

// StopGreaterEquals returns a stop criterion that stops once capital reaches endingCapital.
func StopGreaterEquals(endingCapital float64) StopCriterion {
	return func(sr *SimulationResult) bool {
		return sr.Months[len(sr.Months)-1].Capital >= endingCapital
	}
}

func StopLessEquals(endingCapital float64) StopCriterion {
	return func(sr *SimulationResult) bool {
		return sr.Months[len(sr.Months)-1].Capital <= endingCapital
	}
}
