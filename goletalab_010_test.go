package ulid

import "testing"

func TestTaskUlid010TextScan(t *testing.T){ const s="01ARZ3NDEKTSV4RRFFQ69G5FAV"; var id ULID; if err:=id.Scan([]byte(s));err!=nil{t.Fatalf("Scan returned %v",err)};if id.String()!=s{t.Fatalf("got=%s,want=%s",id.String(),s)} }
