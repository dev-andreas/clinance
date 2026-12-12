package output

import (
	"fmt"
	"math"
	"strings"

	"github.com/dev-andreas/clinance/internal/model"
)

func formatFinding(f model.Finding, precision int) string {
	switch f.Unit {
	case model.UnitMonths:
		return formatMonths(int(math.Round(f.Value)))
	case model.UnitPercent:
		return fmt.Sprintf("%.*f%%", precision, f.Value*100)
	default:
		return fmt.Sprintf("%.*f", precision, f.Value)
	}
}

func roundFinding(f model.Finding, precision int) float64 {
	if f.Unit == model.UnitMonths {
		return f.Value
	}
	s := math.Pow10(precision)
	return math.Round(f.Value*s) / s
}

func formatMonths(m int) string {
	if m == 0 {
		return "0 months (already reached)"
	}
	var parts []string
	if y := m / 12; y > 0 {
		parts = append(parts, plural(y, "year"))
	}
	if r := m % 12; r > 0 {
		parts = append(parts, plural(r, "month"))
	}
	return fmt.Sprintf("%s (%s)", strings.Join(parts, " "), plural(m, "month"))
}

func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
