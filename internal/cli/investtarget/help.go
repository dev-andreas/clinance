package investtarget

const HelpText = `Tool: invest-target

Calculate the regular investment needed to reach a target capital.

Determines how much must be invested at each investment interval so that
the capital reaches the ending capital, given the starting capital and interest
rate.

Usage:
  clinance invest-target --starting-capital <starting-capital>
                         --ending-capital <ending-capital>
                         --interest-rate <interest-rate>
                         --duration <duration>
                         [--max-iterations <max-iterations>]
                         [--investment-interval <interval>]
                         [--investment-increase <investment-increase>]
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

  --duration <duration>
      Time period over which the target should be reached: <number>y or
      <number>m, e.g. 10y or 18m.

Optional arguments:
  --max-iterations <max-iterations>
      Maximum number of calculation attempts before giving up (default: 10000).
      The result is normally found well before this limit; it only prevents
      the calculation from running indefinitely when no result can be found.

  --investment-interval <interval>
      Interval between investments (default: 1m):
        <number>m  every <number> months, e.g. 1m, 6m
        <number>y  every <number> years, e.g. 1y

  --investment-increase <investment-increase>
      Percentage increase of the investment (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --format <output-format>
      Output format (default: investment):
        investment            the required investment per investment interval
        table, csv, yaml      full projection history, including the
                              investment per month

Example:
  clinance invest-target --starting-capital 1000 --ending-capital 100000 --interest-rate 5% --duration 10y --investment-interval 1m
`
