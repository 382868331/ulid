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

func TestTaskUlid015Primary(t *testing.T) {
 tm:=Time(1999); if tm.Unix()!=1 || tm.Nanosecond()!=999000000 { t.Fatalf("time=%v",tm) }
}

func TestTaskUlid015Boundary(t *testing.T) {
 tm:=Time(999); if tm.Unix()!=0 || tm.Nanosecond()!=999000000 { t.Fatalf("time=%v",tm) }
}
