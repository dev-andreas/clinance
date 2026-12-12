package model

// Period is the state at the end of one interest payment interval.
type Period struct {
	Index         int     `json:"period"`
	Month         int     `json:"month"`
	Rate          float64 `json:"rate"`
	Deposits      float64 `json:"deposits"`
	Withdrawals   float64 `json:"withdrawals"`
	Interest      float64 `json:"interest"`
	Contributions float64 `json:"contributions"`
	Balance       float64 `json:"balance"`
}

type Unit int

const (
	UnitAmount Unit = iota
	UnitMonths
	UnitPercent
)

type Finding struct {
	Key   string
	Label string
	Value float64
	Unit  Unit
}

type Result struct {
	StartCapital float64
	Periods      []Period
	Finding      *Finding
}

// Final returns the final balance.
func (r Result) Final() float64 {
	if len(r.Periods) == 0 {
		return r.StartCapital
	}

	return r.Periods[len(r.Periods)-1].Balance
}

// TotalContributed includes starting capital and recurring deposits.
func (r Result) TotalContributed() float64 {
	if len(r.Periods) == 0 {
		return r.StartCapital
	}

	return r.Periods[len(r.Periods)-1].Contributions
}

// TotalWithdrawn returns cumulative withdrawals.
func (r Result) TotalWithdrawn() float64 {
	var total float64
	for _, p := range r.Periods {
		total += p.Withdrawals
	}
	return total
}

// TotalInterest returns the cumulative interest earned.
func (r Result) TotalInterest() float64 {
	var total float64

	for _, p := range r.Periods {
		total += p.Interest
	}

	return total
}
