package withdrawtarget

const HelpText = `Tool: withdraw-target

Calculate the regular withdrawal needed to reach a target capital.

Determines how much can be withdrawn at each withdrawal interval so that the
capital ends at the ending capital, given the starting capital and interest
rate.

Usage:
  clinance withdraw-target --starting-capital <starting-capital>
                           --ending-capital <ending-capital>
                           --interest-rate <interest-rate>
                           --withdrawal-mode <withdrawal-mode>
                           [--withdrawal-increase <withdrawal-increase>]
                           [--format <output-format>]

Required arguments:
  --starting-capital <starting-capital>
      Capital at the beginning of the calculation, e.g. 10000 or 2500.50.

  --ending-capital <ending-capital>
      Target capital at the end of the calculation, e.g. 0 or 2500.50.

  --interest-rate <interest-rate>
      Annual interest rate. Accepted formats:
        <number>%                     single rate, e.g. 5%
        <number>%:<interval>          rate plus crediting interval, e.g. 5%:1m
        <rate>,<rate>,...             multiple rates, applied in order
        <rate>,<rate>,...:<interval>  multiple rates plus interval,
                                      e.g. 2%,2.5%,3%:1y

  --withdrawal-mode <withdrawal-mode>
      How withdrawals are applied:
        abs
            fixed amount, withdrawn monthly
        abs:<interval>
            fixed amount, withdrawn at a custom interval, e.g. abs:1y
        rel
            percentage of capital, withdrawn monthly based on capital at the
            start of each year
        rel:<withdrawal-interval>:<reference-interval>
            percentage with custom timing, e.g. rel:1m:1y

Optional arguments:
  --withdrawal-increase <withdrawal-increase>
      Percentage increase of the withdrawal (default: 0%):
        <number>%             increase once per year, e.g. 2%
        <number>%:<interval>  increase at a custom interval, e.g. 1%:6m

  --format <output-format>
      Output format (default: table): table, csv or yaml.
      The output additionally shows the withdrawal per month.

Example:
  clinance withdraw-target --starting-capital 100000 --ending-capital 0 --interest-rate 3% --withdrawal-mode abs
`
