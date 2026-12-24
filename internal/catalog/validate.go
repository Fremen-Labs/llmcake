package catalog

import "fmt"

// Validate checks one cake against the catalog schema.
func Validate(c *Cake) error {
	if c == nil {
		return fmt.Errorf("catalog: nil cake")
	}
	return validate(c)
}
