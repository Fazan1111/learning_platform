package utils

import "testing"

func TestBoundedInt(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		value    int
		accepted bool
	}{
		{"fallback", "", 20, true},
		{"minimum", "1", 1, true},
		{"maximum", "100", 100, true},
		{"below range", "0", 0, false},
		{"above range", "101", 101, false},
		{"not a number", "many", 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			value, accepted := BoundedInt(tc.raw, 1, 100, 20)
			if value != tc.value || accepted != tc.accepted {
				t.Fatalf("BoundedInt(%q) = (%d, %v), want (%d, %v)", tc.raw, value, accepted, tc.value, tc.accepted)
			}
		})
	}
}
