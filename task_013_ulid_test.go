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

func TestTaskUlid013Primary(t *testing.T) {
 const ms uint64=0x010203040506; var id ULID; if err:=id.SetTime(ms); err!=nil || id.Time()!=ms { t.Fatalf("time=%x err=%v",id.Time(),err) }
}

func TestTaskUlid013Boundary(t *testing.T) {
 var id ULID; if id.Time()!=0 { t.Fatalf("zero time=%d",id.Time()) }
}
