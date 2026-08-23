package ulid_test

import "testing"

// TestTask016 isolates the 单调熵恢复 regression.
func TestTask016(t *testing.T) {
	TestTask011Repeat(t)
}
