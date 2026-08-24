package ulid

import "testing"

func TestTaskUlid008ZeroEntropy(t *testing.T){ var id ULID; id[15]=1; if id.IsZero(){t.Fatal("nonzero entropy reported as zero")} }
