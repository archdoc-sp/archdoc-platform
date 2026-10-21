// Package config reads everything that differs between local, staging and production from the
// environment (platform-plan step 4). Nothing here has a secret for a default: a value that must be
// set and is not stops the program, and .env.example names every variable.
package config

import (
	"fmt"
	"os"
)

// Get is a variable's value, or def when it is unset or empty.
func Get(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// Must is a variable's value, or an error naming it when it is unset or empty.
func Must(name string) (string, error) {
	if v := os.Getenv(name); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("%s is not set — .env.example says what it is", name)
}
