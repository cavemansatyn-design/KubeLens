package policy

import (
	"fmt"
	"os"
)

// ValidateFile validates a policy file without evaluating it.
func ValidateFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}
	_, err = Parse(data)
	return err
}
