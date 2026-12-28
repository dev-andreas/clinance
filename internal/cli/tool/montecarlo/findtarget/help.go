package findtarget

const HelpText = `TOOL: monte-carlo/find-target

Run many calculations to find the recurring transaction needed to reach a
target capital. Each run uses a different sequence of interest rates.
Positive results add money. Negative results take money out.

USAGE:
  clinance monte-carlo/find-target --starting-capital <amount>
                                   --ending-capital <amount> --duration <duration>
                                   --interest-rate <distribution>
                                   [--transaction <schedule>]
                                   [--max-iterations <count>] [--tolerance <amount>]
                                   [--runs <count>]
                                   [--seed <number>] [--workers <count>]
                                   [--percentiles <values>] [--verbose]

REQUIRED ARGUMENTS:
  --starting-capital <amount>
      Capital at the beginning of every run. For example, 10000 or 0.

  --ending-capital <amount>
      Capital to reach at the end of every run. For example, 100000 or 0.

  --duration <duration>
      Calculation length in years or months, such as 10y or 120m.

  --interest-rate <distribution>
      Mean and standard deviation of the annual interest rate, followed by
      an optional sampling interval. Rates are sampled once per interval.
      The interval defaults to one year. For example:
        5%:10%       mean 5%, standard deviation 10%, sampled yearly
        4%:8%:1m     sampled monthly

OPTIONAL ARGUMENTS:
  --transaction <schedule>
      Syntax: <interval>[/<increase>%[:<increase-interval>]]. This sets
      how often the found amount is applied and how it changes over time.
      The interval is required when this option is supplied. The increase is
      optional and defaults to no increase. Its interval defaults to once per
      year. The whole option defaults to 1m/0%. For example:
        1m                  every month with no increase
        1y/2%               once a year, increasing 2% each year
        6m/1%:6m            every six months, increasing 1% every six months

  --max-iterations <count>
      Maximum number of attempts for each run (default: 10000).

  --tolerance <amount>
      Absolute precision for the found transaction amount (default: 0.01).

  --runs <count>
      Number of independent runs (default: 10000).

  --seed <number>
      Non-negative whole number used to make results repeatable. A new random
      seed is chosen when this option is omitted.

  --workers <count>
      Maximum number of runs calculated in parallel. Defaults to the number
      of processors available to the program.

  --percentiles <values>
      Comma-separated whole-number percentiles from 0 to 100. Defaults to
      5,10,20,30,40,50,60,70,80,90,95.

  --verbose
      Include the result of every run in the output. By default, output
      contains summaries only.

EXAMPLE:
  clinance monte-carlo/find-target --starting-capital 10000 --ending-capital 100000 --duration 10y --interest-rate 5%:10% --runs 1000 --seed 42
`
