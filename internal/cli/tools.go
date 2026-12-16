// This file defines the built-in CLI tools (invest and withdraw).
// It declares each tool's metadata/arguments and maps validated input values
// to the corresponding simulation package calls.
package cli

import (
	"github.com/dev-andreas/clinance/internal/simulation"
)

// Common argument specs used by multiple tools.
func startingCapitalArg() ArgSpec {
	return ArgSpec{
		Name:        "starting-capital",
		DisplayName: "Starting capital",
		Description: "The capital amount at the beginning of the calculation.",
		Required:    true,
		FormatOptions: []FormatOption{
			{Form: "<number>", Meaning: "a positive number, for example 10000 or 10000.50"},
		},
		Examples: []string{"10000", "2500.50"},
	}
}

func durationArg() ArgSpec {
	return ArgSpec{
		Name:        "duration",
		DisplayName: "Duration",
		Description: "The total length of the calculation period.",
		Required:    true,
		FormatOptions: []FormatOption{
			{Form: "<number>y", Meaning: "duration in years (for example 10y = 10 years)"},
			{Form: "<number>m", Meaning: "duration in months (for example 120m = 120 months)"},
		},
		Examples: []string{"10y", "120m", "6m"},
	}
}

func interestArg() ArgSpec {
	return ArgSpec{
		Name:        "interest-rate",
		DisplayName: "Interest rate",
		Description: "The annual interest rate applied to capital. A single rate can be used for the full period, or multiple rates can be provided to model changes over time.",
		Required:    true,
		FormatOptions: []FormatOption{
			{Form: "<number>%", Meaning: "a single annual interest rate for the full calculation period (for example 5% = 5 percent per year)"},
			{Form: "<number>%:<interval>", Meaning: "an annual interest rate plus the interest crediting interval. The interval is a number followed by m (months) or y (years), for example 5%:1m or 5%:1y"},
			{Form: "<rate>,<rate>,...", Meaning: "a comma-separated list of annual interest rates. Rates are applied in order per interest interval (first rate for the first interval, second for the next, and so on). Example: 2%,2.5%,3%"},
			{Form: "<rate>,<rate>,...:<interval>", Meaning: "a comma-separated list of annual interest rates plus the interval each rate applies to. Example: 2%,2.5%,3%:1y applies 2% in year 1, 2.5% in year 2, and 3% in year 3"},
		},
		Examples: []string{"5%", "3.5%:1m", "2%,2.5%,3%:1y"},
	}
}

func formatArg() ArgSpec {
	return ArgSpec{
		Name:        "format",
		DisplayName: "Output format",
		Description: "The format used for the calculation output.",
		Required:    false,
		Default:     "table",
		FormatOptions: []FormatOption{
			{Form: "table", Meaning: "a formatted text table for terminal output"},
			{Form: "csv", Meaning: "comma-separated values (suitable for spreadsheets)"},
			{Form: "yaml", Meaning: "YAML format (suitable for further processing)"},
		},
		Examples: []string{"table", "csv", "yaml"},
	}
}

func stopAtCapitalArg(directionWord string, example string) ArgSpec {
	return ArgSpec{
		Name:        "stop-at",
		DisplayName: "Stop condition",
		Description: "An optional condition that ends the calculation before the full duration is reached. " + directionWord,
		Required:    false,
		Default:     "none",
		FormatOptions: []FormatOption{
			{Form: "none", Meaning: "no early stop; the calculation runs for the full duration"},
			{Form: "capital:<amount>", Meaning: "stop when capital reaches the specified target amount"},
		},
		Examples: []string{"none", example},
	}
}

func investArg() ArgSpec {
	return ArgSpec{
		Name:        "invest",
		DisplayName: "Regular contribution",
		Description: "The amount contributed at regular intervals.",
		Required:    true,
		FormatOptions: []FormatOption{
			{Form: "<amount>", Meaning: "a fixed amount contributed every month (for example 100 = 100 per month)"},
			{Form: "<amount>:<interval>", Meaning: "a fixed amount contributed at a custom interval. The interval is a number followed by m (months) or y (years). Example: 500:1y = 500 once per year"},
		},
		Examples: []string{"100", "100:1m", "1200:1y"},
	}
}

func investIncreaseArg() ArgSpec {
	return ArgSpec{
		Name:        "invest-increase",
		DisplayName: "Contribution increase",
		Description: "The percentage by which the regular contribution increases over time. Use 0% (or omit) to keep the contribution constant.",
		Required:    false,
		Default:     "0%",
		FormatOptions: []FormatOption{
			{Form: "<number>%", Meaning: "increase the contribution by this percentage once per year (for example 2% = +2% per year)"},
			{Form: "<number>%:<interval>", Meaning: "increase the contribution by this percentage at a custom interval. The interval is a number followed by m (months) or y (years)"},
		},
		Examples: []string{"2%", "2%:1y", "1%:6m"},
	}
}

func withdrawalArg() ArgSpec {
	return ArgSpec{
		Name:        "withdrawal",
		DisplayName: "Regular withdrawal",
		Description: "The amount withdrawn at regular intervals. The withdrawal can be a fixed amount or a percentage of capital.",
		Required:    true,
		FormatOptions: []FormatOption{
			{Form: "abs:<amount>", Meaning: "withdraw a fixed amount every month (for example abs:1000 = 1000 per month)"},
			{Form: "abs:<amount>:<interval>", Meaning: "withdraw a fixed amount at a custom interval. The interval is a number followed by m (months) or y (years). Example: abs:12000:1y = 12000 once per year"},
			{Form: "rel:<percent>%", Meaning: "withdraw a percentage of capital. By default, the reference capital is the capital at the start of each year and the withdrawal is made monthly. Example: rel:4% = 4% per year, withdrawn monthly"},
			{Form: "rel:<percent>%:<withdrawal-interval>:<reference-interval>", Meaning: "withdraw a percentage of capital with custom timing. The first interval defines how often the withdrawal is made; the second defines the reference period used to determine the capital base. Example: rel:4%:1m:1y = monthly withdrawal based on capital at the start of each year"},
		},
		Examples: []string{"abs:1000", "abs:1000:1m", "rel:4%", "rel:4%:1m:1y"},
	}
}

func withdrawalIncreaseArg() ArgSpec {
	return ArgSpec{
		Name:        "withdrawal-increase",
		DisplayName: "Withdrawal increase",
		Description: "The percentage by which the regular withdrawal increases over time. Use 0% (or omit) to keep the withdrawal constant.",
		Required:    false,
		Default:     "0%",
		FormatOptions: []FormatOption{
			{Form: "<number>%", Meaning: "increase the withdrawal by this percentage once per year (for example 2% = +2% per year)"},
			{Form: "<number>%:<interval>", Meaning: "increase the withdrawal by this percentage at a custom interval. The interval is a number followed by m (months) or y (years)"},
		},
		Examples: []string{"2%", "2%:1y", "1%:6m"},
	}
}

// NewDefaultRegistry builds the registry with all built-in tools.
func NewDefaultRegistry() *Registry {
	return NewRegistry(InvestTool(), WithdrawTool())
}

func InvestTool() Tool {
	return Tool{
		Name:        "invest",
		Summary:     "Calculate capital growth from regular contributions and interest.",
		Description: "Projects capital development over time based on a starting amount, an interest rate, and recurring contributions.",
		Args: []ArgSpec{
			startingCapitalArg(),
			durationArg(),
			interestArg(),
			investArg(),
			// optional below
			investIncreaseArg(),
			stopAtCapitalArg("For this tool, the calculation stops when capital is greater than or equal to the target amount.", "capital:1000000"),
			formatArg(),
		},
		Run: runInvest,
	}
}

func WithdrawTool() Tool {
	return Tool{
		Name:        "withdraw",
		Summary:     "Calculate capital depletion from regular withdrawals and interest.",
		Description: "Projects capital development over time based on a starting amount, an interest rate, and recurring withdrawals.",
		Args: []ArgSpec{
			startingCapitalArg(),
			durationArg(),
			interestArg(),
			withdrawalArg(),
			// optional below
			withdrawalIncreaseArg(),
			stopAtCapitalArg("For this tool, the calculation stops when capital is less than or equal to the target amount.", "capital:0"),
			formatArg(),
		},
		Run: runWithdraw,
	}
}

func getArg(values map[string]string, name string) string {
	return values[name]
}

func runInvest(values map[string]string) (simulation.CapitalProjectionResult, Format, error) {
	startingCapital, err := ParsePositiveFloat("starting-capital", getArg(values, "starting-capital"))
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	durationMonths, err := ParseDurationMonths("duration", getArg(values, "duration"))
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	interestSpec, err := ParseInterestSpec("interest-rate", getArg(values, "interest-rate"), durationMonths)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	savings, err := ParseSavingsSpec("invest", getArg(values, "invest"))
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	increaseRaw := getArg(values, "invest-increase")
	if increaseRaw == "" {
		increaseRaw = "0%"
	}
	increase, err := ParsePercentSpec("invest-increase", increaseRaw)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	stopRaw := getArg(values, "stop-at")
	if stopRaw == "" {
		stopRaw = "none"
	}
	stopSpec, err := ParseStopSpec("stop-at", stopRaw)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	formatRaw := getArg(values, "format")
	if formatRaw == "" {
		formatRaw = "table"
	}
	format, err := ParseFormat("format", formatRaw)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	interestRate := BuildInterestRate(interestSpec)

	var tx simulation.Transaction
	if increase.Rate == 0 {
		tx = simulation.FixedTransaction(savings.Amount, savings.IntervalMonths)
	} else {
		tx = simulation.FixedTransactionWithExponentialGrowth(
			savings.Amount,
			savings.IntervalMonths,
			increase.Rate,
			increase.IntervalMonths,
		)
	}

	stop := BuildStopCriterion(stopSpec, "up")

	res, err := simulation.ProjectCapital(
		startingCapital,
		durationMonths,
		tx,
		interestRate,
		interestSpec.IntervalMonths,
		stop,
	)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	return res, format, nil
}

func runWithdraw(values map[string]string) (simulation.CapitalProjectionResult, Format, error) {
	startingCapital, err := ParsePositiveFloat("starting-capital", getArg(values, "starting-capital"))
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	durationMonths, err := ParseDurationMonths("duration", getArg(values, "duration"))
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	interestSpec, err := ParseInterestSpec("interest-rate", getArg(values, "interest-rate"), durationMonths)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	wd, err := ParseWithdrawalSpec("withdrawal", getArg(values, "withdrawal"))
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	increaseRaw := getArg(values, "withdrawal-increase")
	if increaseRaw == "" {
		increaseRaw = "0%"
	}
	increase, err := ParsePercentSpec("withdrawal-increase", increaseRaw)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	stopRaw := getArg(values, "stop-at")
	if stopRaw == "" {
		stopRaw = "none"
	}
	stopSpec, err := ParseStopSpec("stop-at", stopRaw)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	formatRaw := getArg(values, "format")
	if formatRaw == "" {
		formatRaw = "table"
	}
	format, err := ParseFormat("format", formatRaw)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}

	interestRate := BuildInterestRate(interestSpec)

	var tx simulation.Transaction
	switch wd.Mode {
	case "abs":
		amount := -wd.Amount // withdrawals are negative
		if increase.Rate == 0 {
			tx = simulation.FixedTransaction(amount, wd.TransactionMonths)
		} else {
			tx = simulation.FixedTransactionWithExponentialGrowth(
				amount,
				wd.TransactionMonths,
				increase.Rate,
				increase.IntervalMonths,
			)
		}
	case "rel":
		// Spec states: "use VariableTransactionWithExponentialGrowth internally".
		// A 0% increase is represented as growth 0 with yearly interval (neutral).
		growth := increase.Rate
		growthInterval := increase.IntervalMonths
		tx = simulation.VariableTransactionWithExponentialGrowth(
			-wd.Fraction,
			wd.TransactionMonths,
			wd.ReferenceMonths,
			growth,
			growthInterval,
		)
	default:
		return simulation.CapitalProjectionResult{}, "", invalidArg("withdrawal: unsupported mode %q", wd.Mode)
	}

	stop := BuildStopCriterion(stopSpec, "down")

	res, err := simulation.ProjectCapital(
		startingCapital,
		durationMonths,
		tx,
		interestRate,
		interestSpec.IntervalMonths,
		stop,
	)
	if err != nil {
		return simulation.CapitalProjectionResult{}, "", err
	}
	return res, format, nil
}
