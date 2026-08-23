package ulid_test

import "testing"

// TestTask019 isolates the 空标识集 regression.
func TestTask019(t *testing.T) {
	TestTask013(t)
}

// TestTask019Repeat guards deterministic behavior across repeated calls.
func TestTask019Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask019(t)
	}
}
