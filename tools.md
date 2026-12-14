# all tools

## invest

show how capital grows for a given savings amount and duration
How much money do I have after a given time with a given savings amount?

### arguments 

**Starting Capital:** capital at the start of the calculation.
Required: yes
Constraints: always positive float value
Format: Float

**Duration:** Length of the calculation in months or years, e.g. 10y or 120m.
Required: yes
Constraints: always positive integer value
Format: [n]y or [n]m.

**Interest:** The interest rate of the capital.
Required: yes
Format: either a float value with percent symbol suffix, or [interest-rate]%:[interest-interval]. Interest interval can be in months or years.
Alternatively, the interest rate can be a comma separated list of floats, e.g. 2%,2.1%,5.3%. If that is the case, the length of the list times the interest interval must be greater or equal than the duration.

**Invest:** Amount saved at the end of every savings interval.
Required: yes
Constraints: always positive float value
Format: Either a normal float value -> savings interval is one month
Or [savings-amount]:[savings-interval] -> savings interval is savings-interval (in months or years, i.e. with suffix m or y)

**Invest Increase:** Increase of the savings amount in percent at each savings-increase-interval.
Required: no, default: 0%
Constraints: always positive float value
Format: either [n]% -> invest increase per year.
Or [n]%:[savings-increase-interval], either in months or years

**Stop Criterion:** criterion when to stop prematurely
Required: no, default: none -> use NoStop() internally
Format: [criterion-name],(optional criterion values)
Possible criterion names:
none: Use NoStop() internally
at-capital: Use StopGreaterEquals(...) internally, with ending capital as the value, e.g. at-capital:1000000

**Format:** Output format.
Required: no, default: table
Format: either table, csv, or yaml

## withdraw

show how capital depletes for a given withdrawal plan and duration

**Starting Capital:** capital at the start of the calculation.
Required: yes
Constraints: always positive float value
Format: Float

**Duration:** Length of the calculation in months or years, e.g. 10y or 120m.
Required: yes
Constraints: always positive integer value
Format: [n]y or [n]m.

**Interest:** The interest rate of the capital.
Required: yes
Format: either a float value with percent symbol suffix, or [interest-rate]%:[interest-interval]. Interest interval can be in months or years.
Alternatively, the interest rate can be a comma separated list of floats, e.g. 2%,2.1%,5.3%. If that is the case, the length of the list times the interest interval must be greater or equal than the duration.

**Withdrawal:** Amount withdrawn at the end of every withdrawal interval
Required: yes
Constraints: always positive float value
Format: [mode]:(value)
Possible modes:
abs: a fixed amount per period. value is either just a positive float, then the withdrawal interval is 1 month. or as format [withdrawal]:[withdrawal-interval], withdrawal interval ends either with m or y.
rel: use VariableTransactionWithExponentialGrowth internally. Can either be just a positive percentage value, then referenceInterval is one year and transactionInterval is one month, or in format [withdrawal]%:[transactionInterval]:[referenceInterval]. referenceInterval and transactionInterval can be specified in months or years

**Withdrawal Increase:** Increase of the withdrawal amount in percent at each withdrawal-increase-interval.
Required: no, default: 0%
Constraints: always positive float value
Format: either [n]% -> withdrawal increase per year.
Or [n]%:[withdrawal-increase-interval], either in months or years

**Stop Criterion:** criterion when to stop prematurely
Required: no, default: none -> use NoStop() internally
Format: [criterion-name],(optional criterion values)
Possible criterion names:
none: Use NoStop() internally
at-capital: Use StopSmallerEquals(...) internally, with ending capital as the value, e.g. at-capital:0

**Format:** Output format.
Required: no, default: table
Format: either table, csv, or yaml

