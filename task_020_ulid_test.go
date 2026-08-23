package ulid_test

import "testing"

// TestTask020 isolates the ULID格式版本 regression.
func TestTask020(t *testing.T) {
	TestTask013Repeat(t)
}

// TestTask020Repeat guards deterministic behavior across repeated calls.
func TestTask020Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask020(t)
	}
}
