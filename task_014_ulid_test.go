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

func TestTaskUlid014Primary(t *testing.T) {
 tm:=time.Unix(123,456*int64(time.Millisecond)); if got:=Timestamp(tm); got!=123456 { t.Fatalf("timestamp=%d",got) }
}

func TestTaskUlid014Boundary(t *testing.T) {
 tm:=time.Unix(1,999*int64(time.Millisecond)); if got:=Timestamp(tm); got!=1999 { t.Fatalf("timestamp=%d",got) }
}
