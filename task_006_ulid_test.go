package ulid

import (
 "bytes"
 "strings"
 "testing"
 "time"
)

var _ = bytes.Equal
var _ = strings.ToLower
var _ = time.Unix

func TestTaskUlid006Primary(t *testing.T) {
 if got:=Zero.String(); len(got)!=EncodedSize { t.Fatalf("String len=%d",len(got)) }
}
