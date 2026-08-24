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

func TestTaskUlid016Boundary(t *testing.T) {
 var id ULID; if err:=id.SetTime(MaxTime()); err!=nil || id.Time()!=MaxTime() { t.Fatalf("time=%d err=%v",id.Time(),err) }
}
