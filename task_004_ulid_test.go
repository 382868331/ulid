package ulid_test

import "testing"

// TestTask004 isolates the 生成取消 regression.
func TestTask004(t *testing.T) {
	TestMustNewDefault(t)
}
