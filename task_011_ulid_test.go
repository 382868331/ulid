package ulid_test

import "testing"

// TestTask011 isolates the 并发生成 regression.
func TestTask011(t *testing.T) {
	TestTask009(t)
}
