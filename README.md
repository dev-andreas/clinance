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
| `time-to-target` | How long does it take to reach a target sum with a given savings amount? |
| `withdraw` | How much capital is left after a given withdrawal plan and duration? |
| `withdrawal-duration` | How long does the capital last for a given withdrawal plan? |

Run `./clinance help` for the list of tools and `./clinance <tool> -h` for the flags of a tool.

## Usage Per Tool

### `compound`

starting
