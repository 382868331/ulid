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

func TestTaskUlid020Primary(t *testing.T) {
 var id ULID; if err:=id.Scan(nil); err!=nil { t.Fatalf("nil scan err=%v",err) }
}

func TestTaskUlid020Boundary(t *testing.T) {
 var id ULID; if err:=id.Scan(123); err!=ErrScanValue { t.Fatalf("err=%v",err) }
}
