package ulid_test

import "testing"

// TestTask018 isolates the 熵缓存 regression.
func TestTask018(t *testing.T) {
	TestTask012Repeat(t)
}
