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

func TestTaskUlid012Primary(t *testing.T) {
 raw:=[]byte("01ARZ3NDEKTSV4RRFFQ69G5FAO"); var id ULID; if err:=id.UnmarshalText(raw); err!=nil { t.Fatalf("non-strict alias err=%v",err) }
}

func TestTaskUlid012Boundary(t *testing.T) {
 var id ULID; if err:=id.UnmarshalText([]byte("00000000000000000000000000")); err!=nil || !id.IsZero() { t.Fatalf("id=%v err=%v",id,err) }
}
