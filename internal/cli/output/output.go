package output

import (
	"io"

	"go.yaml.in/yaml/v3"
)

// Write serializes a command viewmodel as YAML.
func Write(w io.Writer, viewmodel any) error {
	return yaml.NewEncoder(w).Encode(viewmodel)
}
