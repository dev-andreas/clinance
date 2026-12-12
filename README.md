# clinance

CLI toolbox for savings and interest calculations.

## Build

```
go build -o clinance ./cmd/clinance
```

## Usage

```
./clinance <tool> [flags]
```

| tool | question it answers |
|---|---|
| `compound` | How much money do I have after a given time with a given savings amount? |
| `required-savings` | What initial savings amount do I need to reach a target sum in a given time? |
| `time-to-target` | How long does it take to reach a target sum with a given savings amount? |
| `withdraw` | How much capital is left after a given withdrawal plan and duration? |
| `withdrawal-duration` | How long does the capital last for a given withdrawal plan? |
| `required-withdrawal` | What initial withdrawal is needed to end at a target balance after a given time? |

Run `./clinance help` for the list of tools and `./clinance <tool> -h` for the flags of a tool.

### Examples

```bash
./clinance compound \
  -rate 5 \
  -capital 1000 \
  -savings 100 \
  -savings-increase 3% \
  -duration 10y

./clinance required-savings \
  -rate 5 \
  -capital 1000 \
  -duration 10y \
  -target 30000

./clinance time-to-target \
  -rate 5 \
  -capital 1000 \
  -savings 100 \
  -target 30000
```

## Common flags

| flag | meaning |
|---|---|
| `-rate` | **required.** Nominal annual interest rate in percent. One value = fixed. `1.5,2,2.5` = one per interest interval (count must match). For calculations it is adjusted to the interest interval (e.g. 6% yearly with quarterly interval => 1.5% per quarter). |
| `-interest-interval` | interval at which interest is paid: `monthly`, `quarterly`, `semiannually`, `yearly`, `annually`, or `<n>m` / `<n>y` (default `yearly`) |
| `-capital` | **required.** Capital at the start of the calculation |
| `-savings-interval` | interval at which savings are added: `monthly`, `quarterly`, `semiannually`, `yearly`, `annually`, or `<n>m` / `<n>y` (default `monthly`) |
| `-savings-increase` | increase of the savings amount at each savings-increase interval: fixed amount (`50`) or percentage of the current amount (`3%`). `0` means no increase (default `0`) |
| `-savings-increase-interval` | interval at which the savings increase applies: `monthly`, `quarterly`, `semiannually`, `yearly`, `annually`, or `<n>m` / `<n>y` (default `yearly`) |
| `-format` | output format: `table`, `csv`, `json` (default `table`) |
| `-precision` | number of decimal places shown in the output (default `2`) |

Tool-specific flags:

| tool | flag | meaning |
|---|---|---|
| `compound` | `-savings` | amount saved at the end of every savings interval (default `0`) |
| `compound` | `-duration` | **required.** Length of the calculation, e.g. `10y`, `120m`. must be a multiple of the interest interval |
| `required-savings` | `-target` | **required.** Capital to have at the end of the duration |
| `required-savings` | `-duration` | **required.** Time available. must be a multiple of the interest interval |
| `time-to-target` | `-savings` | **required.** Amount saved at the end of every savings interval |
| `time-to-target` | `-target` | **required.** Capital to reach |
| `time-to-target` | `-max-duration` | give up after this time (default `100y`, ignored with a rate list) |

### Withdrawal examples

```sh
# Static/risk-free: 4% of initial capital per year, no return, 30 years
./clinance withdraw \
  -capital 500000 -withdrawal 4% -withdrawal-basis initial \
  -withdrawal-interval yearly \
  -rate 0 -interest-interval yearly -duration 30y

# Static with risk: 4% of initial capital, 5% annual return
./clinance withdraw \
  -capital 500000 -withdrawal 4% -withdrawal-basis initial \
  -withdrawal-interval yearly \
  -rate 5 -interest-interval yearly -duration 30y

# Flexible: 4% of current balance (recalculated each year)
./clinance withdraw \
  -capital 500000 -withdrawal 4% -withdrawal-basis current \
  -withdrawal-interval yearly \
  -rate 5 -interest-interval yearly -duration 30y

# How long does capital last (stops at depletion, capped by -max-duration)?
./clinance withdrawal-duration \
  -capital 500000 -withdrawal 4% -withdrawal-basis initial \
  -withdrawal-interval yearly \
  -rate 5 -interest-interval yearly -max-duration 120y

# Required starting withdrawal to end at 0 after 30 years (with 2% yearly withdrawal increase)
./clinance required-withdrawal \
  -capital 500000 -withdrawal 0% -withdrawal-basis initial \
  -withdrawal-interval yearly \
  -rate 3 -interest-interval yearly \
  -withdrawal-increase 2% -withdrawal-increase-interval 1y \
  -duration 30y -target-balance 0
```

Withdrawal-specific flags:

| flag | meaning |
|---|---|
| `-withdrawal` | amount withdrawn at the end of every withdrawal interval: fixed (`1000`) or percentage (`4%`). Required by `withdraw` and `withdrawal-duration`. optional for `required-withdrawal`, where it only selects the mode (default `0%`) |
| `-withdrawal-interval` | interval at which withdrawals are made: `monthly`, `quarterly`, `semiannually`, `yearly`, `annually`, or `<n>m` / `<n>y` (default `monthly`) |
| `-withdrawal-basis` | meaning of the withdrawal percentage: `initial` (static, % of starting capital) or `current` (flexible, % of current balance) (default `initial`) |
| `-withdrawal-increase` | increase of the withdrawal amount at each withdrawal-increase interval: fixed (`100`) or percentage of the current amount (`2%`). `0` means no increase (default `0`) |
| `-withdrawal-increase-interval` | interval at which the withdrawal increase applies: `monthly`, `quarterly`, `semiannually`, `yearly`, `annually`, or `<n>m` / `<n>y` (default `yearly`) |
| `-interest-factor` | for percentage withdrawals: adds `factor * annual interest rate` to the withdrawal percentage (e.g. withdraw more in high-rate periods) (default `0`) |
| `-target-balance` | balance to reach/keep at the end. `0` means depletion (default `0`, used by withdrawal solvers) |
| `-max-duration` | upper limit for `withdrawal-duration` search (default `120y`) |
