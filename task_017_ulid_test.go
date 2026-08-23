package ulid_test

import "testing"

// TestTask017 isolates the 标识边界 regression.
func TestTask017(t *testing.T) {
	TestTask012(t)
}

// TestTask017Repeat guards deterministic behavior across repeated calls.
func TestTask017Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask017(t)
	}
}
