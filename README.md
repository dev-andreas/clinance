# compound

CLI that calculates the compound effect of interest plus recurring savings. Currency agnostic: all amounts are plain numbers.

## Usage

```
go run ./cmd/compound \
  -rate 5 -interest-interval yearly \
  -capital 1000 \
  -savings 100 -savings-interval monthly \
  -savings-increase 3% -savings-increase-interval 1y \
  -duration 10y
```

| flag | meaning |
|---|---|
| `-rate` | percent **per interest interval**. One value = fixed; `1.5,2,2.5` = one per interval (count must match) |
| `-interest-interval` | `monthly`, `quarterly`, `semiannually`, `yearly`, or `<n>m` / `<n>y` |
| `-capital` | starting capital (default 0) |
| `-savings` | amount saved each savings interval (default 0) |
| `-savings-interval` | same formats; defaults to the interest interval |
| `-savings-increase` | `50` = fixed amount added, `3%` = percentage increase |
| `-savings-increase-interval` | how often the increase applies (default `yearly`) |
| `-duration` | `10y`, `120m`, ... must be a multiple of the interest interval |
| `-format` | `table` (default), `csv`, `json` |
| `-precision` | decimal places in output (default 2) |

## Calculation rules

- Deposits happen at the **end** of each savings interval.
- Interest per interval = rate × (opening balance + deposits made inside the interval, each weighted by the fraction of the interval it was invested). A deposit on the last month of an interval earns nothing until the next one.
- A savings increase takes effect from the month after an increase interval ends.
- Each output row is the balance after that interval's interest payment.

## Test

```
go test ./...
```