package findtarget

const HelpText = `TOOL: find-target

Find the recurring transaction that reaches a target capital by the end of
the calculation period. A positive result adds money. A negative result takes
money out.

USAGE:
  clinance find-target --starting-capital <amount> --ending-capital <amount>
                       --duration <duration> --interest-rate <rates>
                       [--transaction <schedule>]
                       [--max-iterations <count>] [--tolerance <amount>]

REQUIRED ARGUMENTS:
  --starting-capital <amount>
      Capital at the beginning of the calculation. For example, 10000 or 0.

  --ending-capital <amount>
      Capital to reach at the end of the calculation. For example, 100000.

  --duration <duration>
      Calculation length in years or months, such as 10y or 120m.

  --interest-rate <rates>
      Annual interest rate. Use one rate or a comma-separated sequence.
      Rates apply yearly unless an interval is provided. For example:
        5%                  one rate applied yearly
        5%:1m               one rate applied monthly
        2%,2.5%,3%:1y       rates for successive years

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
      Maximum number of attempts to find an amount (default: 10000).

  --tolerance <amount>
      Absolute precision for the found transaction amount (default: 0.01).

EXAMPLE:
  clinance find-target --starting-capital 1000 --ending-capital 100000 --duration 10y --interest-rate 5% --transaction 1m
`
