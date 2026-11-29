// Package utils contains small transport-independent helpers shared by backend modules.
package utils

import "strconv"

// BoundedInt parses raw as an integer within the inclusive bounds. Empty input returns fallback.
func BoundedInt(raw string, minimum, maximum, fallback int) (int, bool) {
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	return value, err == nil && value >= minimum && value <= maximum
}
