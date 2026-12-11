// Package output renders a model.Result in different formats.
package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/dev-andreas/finance-planner/internal/model"
)

// Writer renders a result to w.
type Writer interface {
	Write(w io.Writer, r model.Result) error
}

// New returns the Writer for the given format name.
func New(format string, precision int) (Writer, error) {
	switch strings.ToLower(format) {
	case "table":
		return tableWriter{precision}, nil
	case "csv":
		return csvWriter{precision}, nil
	case "json":
		return jsonWriter{precision}, nil
	}
	return nil, fmt.Errorf("unknown output format %q (use table, csv or json)", format)
}
