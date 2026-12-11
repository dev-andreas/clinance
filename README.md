# finance-planner

CLI toolbox for savings and interest calculations. Currency agnostic: all amounts are plain numbers.

## Build

```
go build -o finance-planner ./cmd/finance-planner
```

## Usage

```
./finance-planner <tool> [flags]
```

| tool | question it answers |
|---|---|
| `compound` | How much money do I have after a given time with a given savings amount? |
| `required-savings` | What initial savings amount do I need to reach a target sum in a given time? |
| `time-to-target` | How long does it take to reach a target sum with a given savings amount? |

Run `./finance-planner help` for the list of tools and `./finance-planner <tool> -h` for the flags of a tool.

### Examples

```
./finance-planner compound \
  -rate 5 -interest-interval yearly \
  -capital 1000 \
  -savings 100 -savings-interval monthly \
  -savings-increase 3% -savings-increase-interval 1y \
  -duration 10y

./finance-planner required-savings \
  -rate 5 -interest-interval yearly \
  -capital 1000 -savings-interval monthly \
  -duration 10y -target 30000

./finance-planner time-to-target \
  -rate 5 -interest-interval yearly \
  -capital 1000 -savings 100 -savings-interval monthly \
  -target 30000
```

## Common flags

| flag | meaning |
|---|---|
| `-rate` | percent **per interest interval**. One value = fixed; `1.5,2,2.5` = one per interval (count must match) |
| `-interest-interval` | `monthly`, `quarterly`, `semiannually`, `yearly`, or `<n>m` / `<n>y` |
| `-capital` | starting capital (default 0) |
| `-savings-interval` | same formats; defaults to the interest interval |
| `-savings-increase` | `50` = fixed amount added, `3%` = percentage increase |
| `-savings-increase-interval` | how often the increase applies (default `yearly`) |
| `-format` | `table` (default), `csv`, `json` |
| `-precision` | decimal places in output (default 2) |

Tool-specific flags:

| tool | flag | meaning |
|---|---|---|
| `compound` | `-savings` | amount saved each savings interval (default 0) |
| `compound` | `-duration` | e.g. `10y`, `120m`; must be a multiple of the interest interval |
| `required-savings` | `-target` | sum to reach at the end of the duration |
| `required-savings` | `-duration` | time available; must be a multiple of the interest interval |
| `time-to-target` | `-savings` | amount saved each savings interval |
| `time-to-target` | `-target` | sum to reach |
| `time-to-target` | `-max-duration` | give up after this time (default `100y`, ignored with a rate list) |

## Calculation rules

- Deposits happen at the **end** of each savings interval.
- Interest per interval = rate × (opening balance + deposits made inside the interval, each weighted by the fraction of the interval it was invested). A deposit on the last month of an interval earns nothing until the next one.
- A savings increase takes effect from the month after an increase interval ends.
- Each table/CSV period row is the balance after that interval's interest payment.
- `time-to-target` reports the first **month** at the end of which the target is reached, so monthly deposits can reach the target between two interest payments. Its table still lists the regular interest-payment periods.
- `required-savings` solves for the savings amount per savings interval (the amount is what grows by `-savings-increase`, if set). If the starting capital alone is enough, it returns 0.

## Test

```
go test ./...
```
