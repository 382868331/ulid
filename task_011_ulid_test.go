package ulid_test

import "testing"

// TestTask011 isolates the 并发生成 regression.
func TestTask011(t *testing.T) {
	TestTask009(t)
}

// TestTask011Repeat guards deterministic behavior across repeated calls.
func TestTask011Repeat(t *testing.T) {
	for attempt := 0; attempt < 2; attempt++ {
		TestTask011(t)
	}
}
