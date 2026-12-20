# clinance

CLI toolbox for savings and interest calculations.

## Build

```sh
go build -o clinance ./cmd/clinance
```

## Usage

```sh
./clinance <tool> [arguments]
./clinance help
./clinance help <tool>
./clinance <tool> -h
```

Tools:

- `invest` - calculate capital growth from regular investments and interest.
- `withdraw` - calculate capital depletion from regular withdrawals and interest.
- `invest-target` - calculate the investment needed to reach a target capital.
- `withdraw-target` - calculate the withdrawal needed to reach a target capital.

### Examples

```sh
# Invest 100 per month for 10 years at 5% annual interest
./clinance invest --starting-capital 1000 --duration 10y --interest-rate 5% --investment 100

# Withdraw a fixed 1000 every month
./clinance withdraw --starting-capital 100000 --duration 30y --interest-rate 3% --withdrawal abs:1000:1m

# Withdraw 4% per year (paid monthly), stop when capital reaches 0, output as CSV
./clinance withdraw --starting-capital 100000 --duration 30y --interest-rate 3% \
  --withdrawal rel:4%:1m:1y --stop-at capital:0 --format csv

# Calculate the monthly investment needed to reach 100000 in 10 years
./clinance invest-target --starting-capital 1000 --ending-capital 100000 --interest-rate 5% --duration 10y

# Calculate the monthly withdrawal needed to end with 0 after 30 years
./clinance withdraw-target --starting-capital 100000 --ending-capital 0 --interest-rate 3% --duration 30y --withdrawal-mode abs
```

For full argument details (required/optional, defaults, accepted formats), run `./clinance help <tool>`.
