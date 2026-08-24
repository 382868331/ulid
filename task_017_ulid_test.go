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

func TestTaskUlid017Primary(t *testing.T) {
 id:=ULID{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15}; want:=[]byte{6,7,8,9,10,11,12,13,14,15}; if got:=id.Entropy(); !bytes.Equal(got,want) { t.Fatalf("entropy=%v",got) }
}

func TestTaskUlid017Boundary(t *testing.T) {
 if got:=Zero.Entropy(); len(got)!=10 || !bytes.Equal(got,make([]byte,10)) { t.Fatalf("entropy=%v",got) }
}
