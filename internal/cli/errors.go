package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dev-andreas/clinance/internal/simulation"
)

var (
	// ErrInvalidArgument indicates that an argument value is missing, malformed, or out of range.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnknownArgument indicates that an unsupported flag was provided.
	ErrUnknownArgument = errors.New("unknown argument")
	// ErrUnexpectedArguments indicates that unexpected positional arguments were provided.
	ErrUnexpectedArguments = errors.New("unexpected arguments")
)

func invalidArg(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidArgument, fmt.Sprintf(format, args...))
}

func unknownArg(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrUnknownArgument, fmt.Sprintf(format, args...))
}

// userFacingError returns a safe message for CLI output.
// It maps known simulation/CLI errors and hides internal details.
func userFacingError(err error) string {
	if err == nil {
		return ""
	}

	switch {
	case errors.Is(err, simulation.ErrInvalidDuration):
		return "duration is not valid. Use a whole number greater than 0 followed by m (months) or y (years), for example 10y or 120m."
	case errors.Is(err, simulation.ErrInvalidInterestRateInterval):
		return "interest-rate interval is not valid. Use a whole number greater than 0 followed by m (months) or y (years), for example 1m or 1y."
	case errors.Is(err, ErrInvalidArgument):
		return strings.TrimPrefix(err.Error(), ErrInvalidArgument.Error()+": ")
	case errors.Is(err, ErrUnknownArgument):
		return strings.TrimPrefix(err.Error(), ErrUnknownArgument.Error()+": ")
	case errors.Is(err, ErrUnexpectedArguments):
		return "unexpected argument(s): " + strings.TrimPrefix(err.Error(), ErrUnexpectedArguments.Error()+": ")
	default:
		return "the calculation could not be completed."
	}
}
