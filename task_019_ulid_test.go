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

func TestTaskUlid019Primary(t *testing.T) {
 a:=ULID{15:1}; b:=ULID{15:2}; if a.Compare(b)>=0 || b.Compare(a)<=0 || a.Compare(a)!=0 { t.Fatalf("compare=%d/%d/%d",a.Compare(b),b.Compare(a),a.Compare(a)) }
}

func TestTaskUlid019Boundary(t *testing.T) {
 if Zero.Compare(ULID{0:1})>=0 { t.Fatal("zero should sort first") }
}
