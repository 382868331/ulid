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

func TestTaskUlid018Primary(t *testing.T) {
 var id ULID; src:=[]byte{1,2,3,4,5,6,7,8,9,10}; if err:=id.SetEntropy(src); err!=nil || !bytes.Equal(id[6:],src) { t.Fatalf("id=%v err=%v",id,err) }
}

func TestTaskUlid018Boundary(t *testing.T) {
 var id ULID; if err:=id.SetEntropy(make([]byte,9)); err!=ErrDataSize { t.Fatalf("err=%v",err) }
}
