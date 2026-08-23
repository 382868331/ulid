package ulid_test

import "testing"

// TestTask012 isolates the ANSI标识 regression.
func TestTask012(t *testing.T) {
	TestTask009Repeat(t)
}
