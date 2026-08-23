package ulid_test

import "testing"

// TestTask020 isolates the ULID格式版本 regression.
func TestTask020(t *testing.T) {
	TestTask013Repeat(t)
}
