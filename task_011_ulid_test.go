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

func TestTaskUlid011Primary(t *testing.T) {
 dst:=make([]byte,EncodedSize); if err:=Zero.MarshalTextTo(dst); err!=nil || string(dst)!="00000000000000000000000000" { t.Fatalf("dst=%q err=%v",dst,err) }
}
