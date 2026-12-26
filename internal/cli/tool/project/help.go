package project

const HelpText = `Tool: project

Project how capital changes over time with interest and regular transactions.
Positive transactions add money. Negative transactions take money out.

Usage:
  clinance project --starting-capital <amount> --duration <duration>
                   --interest-rate <rates> --transaction <schedule>
                   [--stop-at <condition>]

Required arguments:
  --starting-capital <amount>
      Capital at the beginning of the projection. For example, 10000.

  --duration <duration>
      Projection length in years or months, such as 10y or 120m.

  --interest-rate <rates>
      Annual interest rate. Use one rate or a comma-separated sequence.
      Rates apply yearly unless an interval is provided. For example:
        5%                  one rate applied yearly
        5%:1m               one rate applied monthly
        2%,2.5%,3%:1y       rates for successive years

  --transaction <schedule>
      Syntax: <amount>[:<interval>][/<increase>%[:<increase-interval>]].
      The amount may be positive or negative. The interval sets how often it
      is applied and defaults to 1m. The optional increase changes the amount
      over time and defaults to once per year. For example:
        100                 add 100 every month
        -500:1y             take out 500 once a year
        100:1m/3%           add 100 monthly, increasing 3% each year
        100/1%:6m           add 100 monthly, increasing 1% every six months

Optional arguments:
  --stop-at <condition>
      Stop early when capital reaches the target (default: none):
        none                 continue for the full duration
        capital:<amount>     stop when capital reaches the amount

Example:
  clinance project --starting-capital 1000 --duration 10y --interest-rate 5% --transaction 100
`
