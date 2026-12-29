# clinance

`clinance` is a command-line tool for estimating how an investment or savings balance changes over time. Given a starting balance, interest rate, duration, and regular deposits or withdrawals, it calculates monthly balances and the final balance.

It also calculates the regular deposit or withdrawal needed to reach a target balance. For uncertain interest rates, the Monte Carlo tools run many simulations and summarize the range of possible results.

## How to install

Requires Go.
Clone this repository:
```sh
git clone https://github.com/dev-andreas/clinance.git
cd clinance
```

Checkout the correct version:
```sh
git fetch --tags
git tag --list --sort=-version:refname
git checkout v1.0.0
```
Replace `v1.0.0` in the checkout command with the tag you want to install.

Then install the executable to `/usr/local/bin` with:
```sh
sudo make install
```

Then run `clinance --help`.

You can choose another installation prefix, for example:

```sh
make install PREFIX="$HOME/.local"
```

To uninstall it, run

```sh
make uninstall
```

## Usage

```sh
./clinance --help
./clinance <tool> [arguments]
./clinance <tool> --help
```

## Tools

- `project` - project a balance with fixed or scheduled interest rates and recurring transactions.
- `find-target` - calculate the recurring deposit or withdrawal needed to reach a target balance.
- `monte-carlo/project` - run many projections with randomly varying interest rates.
- `monte-carlo/find-target` - calculate target transactions across many varying interest-rate scenarios.

Positive transactions are deposits and negative transactions are withdrawals. Transactions can repeat monthly or yearly and may increase or decrease over time.

### Examples

```sh
# Add 100 per month for 10 years at 5% annual interest
./clinance project --starting-capital 1000 --duration 10y --interest-rate 5% --transaction 100

# Take out 1000 every month
./clinance project --starting-capital 100000 --duration 30y --interest-rate 3% --transaction -1000

# Find the monthly transaction needed to reach 100000 in 10 years
./clinance find-target --starting-capital 1000 --ending-capital 100000 --interest-rate 5% --duration 10y

# Simulate 1000 projections with a repeatable random seed
./clinance monte-carlo/project --starting-capital 10000 --duration 10y --interest-rate 5%:10% --transaction 100 --runs 1000 --seed 42
```

For full argument details (required/optional, defaults, accepted formats), run `./clinance <tool> --help`.
Calculation results are written as YAML to standard output. Redirect the output to save it as a file.
