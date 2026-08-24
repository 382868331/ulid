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

func TestTaskUlid007Primary(t *testing.T) {
 id:=ULID{15:7}; got,err:=id.MarshalBinary(); if err!=nil || len(got)!=16 || !bytes.Equal(got,id[:]) { t.Fatalf("binary=%v err=%v",got,err) }
}

func TestTaskUlid007Boundary(t *testing.T) {
 got,err:=Zero.MarshalBinary(); if err!=nil || len(got)!=16 { t.Fatalf("zero binary len=%d err=%v",len(got),err) }
}
