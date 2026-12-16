package investtarget

const HelpText = `Tool: invest-target

Calculate the regular contribution needed to reach a target capital.

Determines how much must be contributed at each contribution interval so that
the capital reaches the ending capital, given the starting capital and interest
rate.

Usage:
  clinance invest-target --starting-capital <starting-capital>
                         --ending-capital <ending-capital>
                         --interest-rate <interest-rate>
                         [--contribution-interval <interval>]
                         [--contribution-increase <contribution-increase>]
                         [--format <output-format>]

Required arguments:
  --starting-capital <starting-capital>
      Capital at the beginning of the calculation, e.g. 10000 or 2500.50.

  --ending-capital <ending-capital>
      Target capital at the end of the calculation, e.g. 100000 or 2500.50.

  --interest-rate <interest-rate>
      Annual interest rate. Accepted formats:
        <number>%                     single rate, e.g. 5%
        <number>%:<interval>          rate plus crediting interval, e.g. 5%:1m
        <rate>,<rate>,...             multiple rates, applied in order
        <rate>,<rate>,...:<interval>  multiple rates plus interval,
                                      e.g. 2%,2.5%,3%:1y

Optional arguments:
  --contribution-interval <interval>
      Interval between contributions (default: 1m):
        <number>m  every <number> months, e.g. 1m, 6m
        <number>y  every <number> years, e.g. 1y

  --contribution-increase <contribution-increase>
      Percentage increase of the contribution (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --format <output-format>
      Output format (default: table): table, csv or yaml.
      The output additionally shows the contribution per month.

Example:
  clinance invest-target --starting-capital 1000 --ending-capital 100000 --interest-rate 5% --contribution-interval 1m
`
