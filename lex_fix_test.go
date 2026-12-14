package properties

import "testing"

func TestCRLFContinuationAndSurrogatePair(t *testing.T) {
	p, err := Load([]byte("k=v\\\r\n  w\nz=1\r\n"), UTF8)
	if err != nil || p.m["k"] != "vw" || p.m["z"] != "1" || p.Len() != 2 {
		t.Fatalf("crlf: %v %q", err, p.m)
	}
	p, err = Load([]byte("k=\\uD83D\\uDE00x\nlone=\\uD83Dy\n"), UTF8)
	if err != nil || p.m["k"] != "😀x" {
		t.Fatalf("pair: %v %q", err, p.m)
	}
	if p.m["lone"] != "\uFFFDy" {
		t.Fatalf("lone: %q", p.m["lone"])
	}
}
