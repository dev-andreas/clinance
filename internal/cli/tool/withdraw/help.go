package withdraw

const HelpText = `Tool: withdraw

Calculate capital depletion from regular withdrawals and interest.

Projects capital development over time based on a starting amount, an
interest rate, and recurring withdrawals.

Usage:
  clinance withdraw --starting-capital <starting-capital> --duration <duration>
                    --interest-rate <interest-rate> --withdrawal <regular-withdrawal>
                    [--withdrawal-increase <withdrawal-increase>]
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

  --withdrawal <regular-withdrawal>
      Amount withdrawn at regular intervals:
        abs:<amount>[:<interval>]
            fixed amount, e.g. abs:1000 or abs:12000:1y
        rel:<percent>%
            percentage of capital, withdrawn monthly based on capital at the
            start of each year, e.g. rel:4%
        rel:<percent>%:<withdrawal-interval>:<reference-interval>
            percentage with custom timing, e.g. rel:4%:1m:1y

Optional arguments:
  --withdrawal-increase <withdrawal-increase>
      Percentage increase of the withdrawal (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --stop-at <stop-condition>
      Optional early stop (default: none):
        none                 run for the full duration
        capital:<amount>     stop when capital <= amount, e.g. capital:0

  --format <output-format>
      Output format (default: table): table, csv or yaml.

Example:
  clinance withdraw --starting-capital 100000 --duration 30y --interest-rate 3% --withdrawal abs:1000:1m
`
