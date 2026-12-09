package model

// Period is the state at the end of one interest payment interval.
type Period struct {
	Index         int     `json:"period"`        // 1-based
	Month         int     `json:"month"`         // months elapsed at the end of this period
	Rate          float64 `json:"rate"`          // fraction, 0.05 = 5%
	Deposits      float64 `json:"deposits"`      // savings paid in during this period
	Interest      float64 `json:"interest"`      // interest paid at the end of this period
	Contributions float64 `json:"contributions"` // cumulative: start capital + all deposits so far
	Balance       float64 `json:"balance"`       // accumulated capital after interest payment
}

// Result is the full output of a calculation.
type Result struct {
	StartCapital float64
	Periods      []Period
}

// Final returns the accumulated capital at the end.
func (r Result) Final() float64 {
	if len(r.Periods) == 0 {
		return r.StartCapital
	}
	return r.Periods[len(r.Periods)-1].Balance
}

// TotalContributed returns start capital plus all deposits.
func (r Result) TotalContributed() float64 {
	if len(r.Periods) == 0 {
		return r.StartCapital
	}
	return r.Periods[len(r.Periods)-1].Contributions
}

// TotalInterest returns everything earned through interest.
func (r Result) TotalInterest() float64 {
	return r.Final() - r.TotalContributed()
}