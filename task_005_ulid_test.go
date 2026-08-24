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

func TestTaskUlid005Primary(t *testing.T) {
 id:=ULID{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15}; got:=id.Bytes(); if len(got)!=16 || !bytes.Equal(got,id[:]) { t.Fatalf("Bytes=%v",got) }
}

func TestTaskUlid005Boundary(t *testing.T) {
 if got:=Zero.Bytes(); len(got)!=16 { t.Fatalf("zero bytes len=%d",len(got)) }
}
