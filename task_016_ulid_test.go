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

func TestTaskUlid016Primary(t *testing.T) {
 const ms uint64=0x010203040506; var id ULID; if err:=id.SetTime(ms); err!=nil || id.Time()!=ms { t.Fatalf("time=%x err=%v",id.Time(),err) }
}
