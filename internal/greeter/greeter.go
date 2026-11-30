package greeter

import (
	"errors"
	"fmt"
	"strings"
)

// ErrEmptyName is a sentinel error returned when no name is provided.
var ErrEmptyName = errors.New("name cannot be empty")

// Greet returns a personalized greeting or an error if the name is blank.
func Greet(name string) (string, error) {
	cleaned := cleanName(name)
	if cleaned == "" {
		return "", ErrEmptyName
	}
	return fmt.Sprintf("Hello, %s! Welcome to Go.", cleaned), nil
}

// cleanName is unexported (lowercase) — only usable inside package greeter.
func cleanName(name string) string {
	return strings.TrimSpace(name)
}
