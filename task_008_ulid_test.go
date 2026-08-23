package ulid_test

import "testing"

// TestTask008 isolates the 时间上界 regression.
func TestTask008(t *testing.T) {
	TestTask007Repeat(t)
}
