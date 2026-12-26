package args

import ucli "github.com/urfave/cli/v3"

func RequireString(cmd *ucli.Command, name string) (string, error) {
	value := cmd.String(name)
	if value == "" {
		return "", Usagef(cmd, "missing required flag --%s", name)
	}
	return value, nil
}

func RequireAmount(cmd *ucli.Command, name string, allowZero bool) (float64, error) {
	value, err := RequireString(cmd, name)
	if err != nil {
		return 0, err
	}

	amount, err := ParseAmount(value, allowZero)
	if err != nil {
		return 0, FlagError(cmd, name, err)
	}
	return amount, nil
}

func RequireInterval(cmd *ucli.Command, name string) (int, error) {
	value, err := RequireString(cmd, name)
	if err != nil {
		return 0, err
	}

	interval, err := ParseInterval(value)
	if err != nil {
		return 0, FlagError(cmd, name, err)
	}
	return interval, nil
}

func RequireRates(cmd *ucli.Command, name string) ([]float64, int, error) {
	value, err := RequireString(cmd, name)
	if err != nil {
		return nil, 0, err
	}

	rates, interval, err := ParseRates(value)
	if err != nil {
		return nil, 0, FlagError(cmd, name, err)
	}
	return rates, interval, nil
}
