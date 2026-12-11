// Copyright 2013-2022 Frank Schroeder. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package properties

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDecodeValues(t *testing.T) {
	type S struct {
		S   string
		BT  bool
		BF  bool
		I   int
		I8  int8
		I16 int16
		I32 int32
		I64 int64
		U   uint
		U8  uint8
		U16 uint16
		U32 uint32
		U64 uint64
		F32 float32
		F64 float64
		D   time.Duration
		TM  time.Time
	}
	in := `
	S=abc
	BT=true
	BF=false
	I=-1
	I8=-8
	I16=-16
	I32=-32
	I64=-64
	U=1
	U8=8
	U16=16
	U32=32
	U64=64
	F32=3.2
	F64=6.4
	D=5s
	TM=2015-01-02T12:34:56Z
	`
	out := &S{
		S:   "abc",
		BT:  true,
		BF:  false,
		I:   -1,
		I8:  -8,
		I16: -16,
		I32: -32,
		I64: -64,
		U:   1,
		U8:  8,
		U16: 16,
		U32: 32,
		U64: 64,
		F32: 3.2,
		F64: 6.4,
		D:   5 * time.Second,
		TM:  tm(t, time.RFC3339, "2015-01-02T12:34:56Z"),
	}
	testDecode(t, in, &S{}, out)
}

func TestDecodeValueDefaults(t *testing.T) {
	type S struct {
		S   string        `properties:",default=abc"`
		BT  bool          `properties:",default=true"`
		BF  bool          `properties:",default=false"`
		I   int           `properties:",default=-1"`
		I8  int8          `properties:",default=-8"`
		I16 int16         `properties:",default=-16"`
		I32 int32         `properties:",default=-32"`
		I64 int64         `properties:",default=-64"`
		U   uint          `properties:",default=1"`
		U8  uint8         `properties:",default=8"`
		U16 uint16        `properties:",default=16"`
		U32 uint32        `properties:",default=32"`
		U64 uint64        `properties:",default=64"`
		F32 float32       `properties:",default=3.2"`
		F64 float64       `properties:",default=6.4"`
		D   time.Duration `properties:",default=5s"`
		TM  time.Time     `properties:",default=2015-01-02T12:34:56Z"`
	}
	out := &S{
		S:   "abc",
		BT:  true,
		BF:  false,
		I:   -1,
		I8:  -8,
		I16: -16,
		I32: -32,
		I64: -64,
		U:   1,
		U8:  8,
		U16: 16,
		U32: 32,
		U64: 64,
		F32: 3.2,
		F64: 6.4,
		D:   5 * time.Second,
		TM:  tm(t, time.RFC3339, "2015-01-02T12:34:56Z"),
	}
	testDecode(t, "", &S{}, out)
}

func TestDecodeArrays(t *testing.T) {
	type S struct {
		S   []string
		B   []bool
		I   []int
		I8  []int8
		I16 []int16
		I32 []int32
		I64 []int64
		U   []uint
		U8  []uint8
		U16 []uint16
		U32 []uint32
		U64 []uint64
		F32 []float32
		F64 []float64
		D   []time.Duration
		TM  []time.Time
	}
	in := `
	S=a;b
	B=true;false
	I=-1;-2
	I8=-8;-9
	I16=-16;-17
	I32=-32;-33
	I64=-64;-65
	U=1;2
	U8=8;9
	U16=16;17
	U32=32;33
	U64=64;65
	F32=3.2;3.3
	F64=6.4;6.5
	D=4s;5s
	TM=2015-01-01T00:00:00Z;2016-01-01T00:00:00Z
	`
	out := &S{
		S:   []string{"a", "b"},
		B:   []bool{true, false},
		I:   []int{-1, -2},
		I8:  []int8{-8, -9},
		I16: []int16{-16, -17},
		I32: []int32{-32, -33},
		I64: []int64{-64, -65},
		U:   []uint{1, 2},
		U8:  []uint8{8, 9},
		U16: []uint16{16, 17},
		U32: []uint32{32, 33},
		U64: []uint64{64, 65},
		F32: []float32{3.2, 3.3},
		F64: []float64{6.4, 6.5},
		D:   []time.Duration{4 * time.Second, 5 * time.Second},
		TM:  []time.Time{tm(t, time.RFC3339, "2015-01-01T00:00:00Z"), tm(t, time.RFC3339, "2016-01-01T00:00:00Z")},
	}
	testDecode(t, in, &S{}, out)
}

func TestDecodeArrayDefaults(t *testing.T) {
	type S struct {
		S   []string        `properties:",default=a;b"`
		B   []bool          `properties:",default=true;false"`
		I   []int           `properties:",default=-1;-2"`
		I8  []int8          `properties:",default=-8;-9"`
		I16 []int16         `properties:",default=-16;-17"`
		I32 []int32         `properties:",default=-32;-33"`
		I64 []int64         `properties:",default=-64;-65"`
		U   []uint          `properties:",default=1;2"`
		U8  []uint8         `properties:",default=8;9"`
		U16 []uint16        `properties:",default=16;17"`
		U32 []uint32        `properties:",default=32;33"`
		U64 []uint64        `properties:",default=64;65"`
		F32 []float32       `properties:",default=3.2;3.3"`
		F64 []float64       `properties:",default=6.4;6.5"`
		D   []time.Duration `properties:",default=4s;5s"`
		TM  []time.Time     `properties:",default=2015-01-01T00:00:00Z;2016-01-01T00:00:00Z"`
	}
	out := &S{
		S:   []string{"a", "b"},
		B:   []bool{true, false},
		I:   []int{-1, -2},
		I8:  []int8{-8, -9},
		I16: []int16{-16, -17},
		I32: []int32{-32, -33},
		I64: []int64{-64, -65},
		U:   []uint{1, 2},
		U8:  []uint8{8, 9},
		U16: []uint16{16, 17},
		U32: []uint32{32, 33},
		U64: []uint64{64, 65},
		F32: []float32{3.2, 3.3},
		F64: []float64{6.4, 6.5},
		D:   []time.Duration{4 * time.Second, 5 * time.Second},
		TM:  []time.Time{tm(t, time.RFC3339, "2015-01-01T00:00:00Z"), tm(t, time.RFC3339, "2016-01-01T00:00:00Z")},
	}
	testDecode(t, "", &S{}, out)
}

func TestDecodeFixedSizeArrays(t *testing.T) {
	type S struct {
		S [2]string
		I [3]int
		D [2]time.Duration `properties:",default=4s;5s"`
	}
	in := `
	S=a;b
	I=1;2
	`
	out := &S{
		S: [2]string{"a", "b"},
		I: [3]int{1, 2, 0},
		D: [2]time.Duration{4 * time.Second, 5 * time.Second},
	}
	testDecode(t, in, &S{I: [3]int{7, 8, 9}}, out)
}

func TestDecodeFixedSizeArrayTooManyValues(t *testing.T) {
	type S struct {
		I [2]int
	}
	p, err := parse("I=1;2;3")
	if err != nil {
		t.Fatalf("got %v want nil", err)
	}
	v := &S{I: [2]int{7, 8}}
	err = p.Decode(v)
	if err == nil {
		t.Fatal("got nil want error")
	}
	if !strings.Contains(err.Error(), "too many values") {
		t.Fatalf("got %q want a too many values error", err)
	}
	if got, want := v.I, [2]int{7, 8}; got != want {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDecodeFixedSizeArrayEmptyValue(t *testing.T) {
	type S struct {
		I [2]int
	}
	testDecode(t, "I=", &S{I: [2]int{7, 8}}, &S{})
}

func TestDecodeFixedSizeArrayInvalidValue(t *testing.T) {
	type S struct {
		I [2]int
	}
	p, err := parse("I=1;x")
	if err != nil {
		t.Fatalf("got %v want nil", err)
	}
	v := &S{I: [2]int{7, 8}}
	if err := p.Decode(v); err == nil {
		t.Fatal("got nil want error")
	}
	if got, want := v.I, [2]int{7, 8}; got != want {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDecodeSkipUndef(t *testing.T) {
	type S struct {
		p     string `properties:"-"`
		X     string `properties:"-"`
		Undef string `properties:",default=some value"`
	}
	in := `X=ignore`
	out := &S{"", "", "some value"}
	testDecode(t, in, &S{}, out)
}

func TestDecodeStruct(t *testing.T) {
	type A struct {
		S string
		T string `properties:"t"`
		U string `properties:"u,default=uuu"`
	}
	type S struct {
		A A
		B A `properties:"b"`
	}
	in := `
	A.S=sss
	A.t=ttt
	b.S=SSS
	b.t=TTT
	`
	out := &S{
		A{S: "sss", T: "ttt", U: "uuu"},
		A{S: "SSS", T: "TTT", U: "uuu"},
	}
	testDecode(t, in, &S{}, out)
}

func TestDecodeMap(t *testing.T) {
	type S struct {
		A string `properties:"a"`
	}
	type X struct {
		A map[string]string
		B map[string][]string
		C map[string]map[string]string
		D map[string]S
		E map[string]int
		F map[string]int `properties:"-"`
	}
	in := `
	A.foo=bar
	A.bar=bang
	B.foo=a;b;c
	B.bar=1;2;3
	C.foo.one=1
	C.foo.two=2
	C.bar.three=3
	C.bar.four=4
	D.foo.a=bar
	`
	out := &X{
		A: map[string]string{"foo": "bar", "bar": "bang"},
		B: map[string][]string{"foo": {"a", "b", "c"}, "bar": {"1", "2", "3"}},
		C: map[string]map[string]string{"foo": {"one": "1", "two": "2"}, "bar": {"three": "3", "four": "4"}},
		D: map[string]S{"foo": {"bar"}},
		E: map[string]int{},
	}
	testDecode(t, in, &X{}, out)
}

func testDecode(t *testing.T, in string, v, out interface{}) {
	p, err := parse(in)
	if err != nil {
		t.Fatalf("got %v want nil", err)
	}
	if err := p.Decode(v); err != nil {
		t.Fatalf("got %v want nil", err)
	}
	if got, want := v, out; !reflect.DeepEqual(got, want) {
		t.Fatalf("\ngot  %+v\nwant %+v", got, want)
	}
}

func tm(t *testing.T, layout, s string) time.Time {
	tm, err := time.Parse(layout, s)
	if err != nil {
		t.Fatalf("got %v want nil", err)
	}
	return tm
}

func TestDecodeNumberOutOfRange(t *testing.T) {
	type S struct {
		I8  int8
		I16 int16
		U8  uint8
		U32 uint32
		F32 float32
		A   []int8
	}
	tests := []string{
		"I8=128", "I8=-129", "I16=32768", "U8=256", "U32=4294967296",
		"F32=1e39", "A=1;300",
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			p, err := parse(input)
			if err != nil {
				t.Fatalf("got %v want nil", err)
			}
			var s S
			if err := p.Decode(&s); err == nil {
				t.Fatalf("got nil want error, decoded %+v", s)
			}
		})
	}
}

func TestDecodeNumberLimits(t *testing.T) {
	type S struct {
		I8  int8
		U8  uint8
		I16 int16
	}
	testDecode(t, "I8=-128\nU8=255\nI16=32767", &S{}, &S{I8: -128, U8: 255, I16: 32767})
}

func TestDecodeInvalidTarget(t *testing.T) {
	type S struct{ A string }
	var nilPtr *S
	p := MustLoadString("A=1")
	for _, x := range []interface{}{nil, nilPtr, S{}, new(int)} {
		if err := p.Decode(x); err == nil {
			t.Fatalf("Decode(%#v): got nil want error", x)
		}
	}
}

func TestDecodePointers(t *testing.T) {
	type A struct {
		S string
	}
	type S struct {
		I  *int
		D  *int `properties:",default=2"`
		P  *int
		T  *time.Time
		A  *A
		M  map[string]*int
		NS *string `properties:"-"`
	}
	in := `
	I=1
	P=3
	T=2015-01-02T12:34:56Z
	A.S=abc
	M.x=4
	`
	i, d, p, x := 1, 2, 3, 4
	tt := tm(t, time.RFC3339, "2015-01-02T12:34:56Z")
	out := &S{I: &i, D: &d, P: &p, T: &tt, A: &A{S: "abc"}, M: map[string]*int{"x": &x}}
	v := &S{P: new(int)}
	pp := v.P
	testDecode(t, in, v, out)
	if v.P != pp {
		t.Fatal("initialized pointer was replaced")
	}
}

func TestDecodeNilPointerError(t *testing.T) {
	type S struct {
		I *int
	}
	tests := []struct {
		name, in, err string
	}{
		{"missing key", "", "missing required key I"},
		{"empty value", "I=", `parsing "": invalid syntax`},
		{"invalid value", "I=x", `parsing "x": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parse(tt.in)
			if err != nil {
				t.Fatalf("got %v want nil", err)
			}
			v := &S{}
			err = p.Decode(v)
			if err == nil {
				t.Fatal("got nil want error")
			}
			if !strings.Contains(err.Error(), tt.err) {
				t.Fatalf("got %q want an error containing %q", err, tt.err)
			}
			if v.I != nil {
				t.Fatalf("got %v want nil", *v.I)
			}
		})
	}
}

func TestDecodeNilStructPointerError(t *testing.T) {
	type A struct {
		I int
	}
	type S struct {
		A *A
	}
	tests := []struct {
		name, in, err string
	}{
		{"missing key", "A.J=1", "missing required key A.I"},
		{"invalid value", "A.I=x", `parsing "x": invalid syntax`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parse(tt.in)
			if err != nil {
				t.Fatalf("got %v want nil", err)
			}
			v := &S{}
			err = p.Decode(v)
			if err == nil {
				t.Fatal("got nil want error")
			}
			if !strings.Contains(err.Error(), tt.err) {
				t.Fatalf("got %q want an error containing %q", err, tt.err)
			}
			if v.A != nil {
				t.Fatalf("got %+v want nil", *v.A)
			}
		})
	}
}

type decodePtrCycle *decodePtrCycle

type decodePtrCycleA *decodePtrCycleB

type decodePtrCycleB *decodePtrCycleA

func TestDecodePointerTypeCycle(t *testing.T) {
	for _, v := range []interface{}{
		&struct{ P decodePtrCycle }{},
		&struct{ P decodePtrCycleA }{},
	} {
		p, err := parse("P=1")
		if err != nil {
			t.Fatalf("got %v want nil", err)
		}
		err = p.Decode(v)
		if err == nil {
			t.Fatalf("%T: got nil want error", v)
		}
		if !strings.Contains(err.Error(), "unsupported type") {
			t.Fatalf("%T: got %q want an unsupported type error", v, err)
		}
	}
}

func TestDecodeMultiLevelPointers(t *testing.T) {
	type A struct {
		S string
	}
	type S struct {
		I **int
		A **A
		N **A
	}
	i := 1
	pi := &i
	a := &A{S: "abc"}
	testDecode(t, "I=1\nA.S=abc", &S{}, &S{I: &pi, A: &a})
}

type decodeNode struct {
	Name string `properties:",default=x"`
	Next *decodeNode
	Peer *decodePeer
}

type decodePeer struct {
	Node *decodeNode
}

func TestDecodeRecursivePointers(t *testing.T) {
	type S struct {
		Root  *decodeNode
		Empty *decodeNode
	}
	in := `
	Root.Name=a
	Root.Next.Name=b
	Root.Peer.Node.Name=c
	`
	out := &S{
		Root: &decodeNode{
			Name: "a",
			Next: &decodeNode{Name: "b"},
			Peer: &decodePeer{Node: &decodeNode{Name: "c"}},
		},
	}
	testDecode(t, in, &S{}, out)
}
