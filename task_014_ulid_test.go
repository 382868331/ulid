package ulid_test

import "testing"

// TestTask014 isolates the 时间字段映射 regression.
func TestTask014(t *testing.T) {
	TestTask010Repeat(t)
}

// TestTask014Repeat guards deterministic behavior across repeated calls.
func TestTask014Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask014(t)
	}
}
