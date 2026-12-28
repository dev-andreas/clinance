package project

const HelpText = `TOOL: monte-carlo/project

Run many capital projections with interest rates that vary randomly between
runs. Each run uses the same starting capital and transaction schedule.

USAGE:
  clinance monte-carlo/project --starting-capital <amount> --duration <duration>
                               --interest-rate <distribution> --transaction <schedule>
                               [--stop-at <condition>] [--runs <count>]
                               [--seed <number>] [--workers <count>]
                               [--percentiles <values>] [--verbose]

REQUIRED ARGUMENTS:
  --starting-capital <amount>
      Capital at the beginning of every run. For example, 10000 or 0.

  --duration <duration>
      Maximum projection length in years or months, such as 10y or 120m.

  --interest-rate <distribution>
      Mean and standard deviation of the annual interest rate, followed by
      an optional sampling interval. Rates are sampled once per interval.
      The interval defaults to one year. For example:
        5%:10%       mean 5%, standard deviation 10%, sampled yearly
        4%:8%:1m     sampled monthly

  --transaction <schedule>
      Syntax: <amount>[:<interval>][/<increase>%[:<increase-interval>]].
      The amount may be positive or negative. The interval sets how often it
      is applied and defaults to 1m. The optional increase changes the amount
      over time and defaults to once per year. For example:
        100                 add 100 every month
        -500:1y             take out 500 once a year
        100:2m/1%:6m        add 100 every two months and increase transaction by 1% every six months

OPTIONAL ARGUMENTS:
  --stop-at <condition>
      Stop a run when capital reaches the target (default: none):
        none                 continue for the full duration
        capital:<amount>     stop when capital reaches the amount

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
  clinance monte-carlo/project --starting-capital 10000 --duration 10y --interest-rate 5%:10% --transaction 100 --runs 1000 --seed 42
`
