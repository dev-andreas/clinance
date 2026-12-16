package invest

const HelpText = `Tool: invest

Calculate capital growth from regular contributions and interest.

Projects capital development over time based on a starting amount, an
interest rate, and recurring contributions.

Usage:
  clinance invest --starting-capital <starting-capital> --duration <duration>
                  --interest-rate <interest-rate> --contribution <regular-contribution>
                  [--contribution-increase <contribution-increase>]
                  [--stop-at <stop-condition>] [--format <output-format>]

Required arguments:
  --starting-capital <starting-capital>
      Capital at the beginning of the calculation, e.g. 10000 or 2500.50.

  --duration <duration>
      Total length of the calculation period: <number>y or <number>m,
      e.g. 10y, 120m, 6m.

  --interest-rate <interest-rate>
      Annual interest rate. Accepted formats:
        <number>%                     single rate, e.g. 5%
        <number>%:<interval>          rate plus crediting interval, e.g. 5%:1m
        <rate>,<rate>,...             multiple rates, applied in order
        <rate>,<rate>,...:<interval>  multiple rates plus interval,
                                      e.g. 2%,2.5%,3%:1y

  --contribution <regular-contribution>
      Amount contributed at regular intervals:
        <amount>             fixed amount every month, e.g. 100
        <amount>:<interval>  fixed amount at a custom interval, e.g. 500:1y

Optional arguments:
  --contribution-increase <contribution-increase>
      Percentage increase of the contribution (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --stop-at <stop-condition>
      Optional early stop (default: none):
        none                 run for the full duration
        capital:<amount>     stop when capital >= amount, e.g. capital:1000000

  --format <output-format>
      Output format (default: table): table, csv or yaml.

Example:
  clinance invest --starting-capital 1000 --duration 10y --interest-rate 5% --contribution 100
`
