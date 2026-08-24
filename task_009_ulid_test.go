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

func TestTaskUlid009Primary(t *testing.T) {
 src:=[]byte{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15}; var id ULID; if err:=id.UnmarshalBinary(src); err!=nil || !bytes.Equal(id[:],src) { t.Fatalf("id=%v err=%v",id,err) }
}

func TestTaskUlid009Boundary(t *testing.T) {
 var id ULID; if err:=id.UnmarshalBinary(make([]byte,15)); err!=ErrDataSize { t.Fatalf("err=%v",err) }
}
