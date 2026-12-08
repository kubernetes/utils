/*
Copyright 2021 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package dump

import (
	"fmt"
	"testing"

	"k8s.io/utils/ptr"
)

// custom type to test Stringer interface on non-pointer receiver.
type customString string

// String implements the Stringer interface for testing invocation
func (s customString) String() string {
	return "custom string " + string(s)
}

// custom type to test error interface on non-pointer receiver.
type customError int

// Error implements the error interface for testing invocation
func (e customError) Error() string {
	return fmt.Sprintf("custom error: %d", int(e))
}

// custom type to test Stringer interface on pointer receiver.
type pCustomString string

// String implements the Stringer interface for testing invocation
func (s *pCustomString) String() string {
	return "custom string " + string(*s)
}

// custom type to test error interface on pointer receiver.
type pCustomError int

// Error implements the error interface for testing invocation
func (e *pCustomError) Error() string {
	return fmt.Sprintf("custom error: %d", int(*e))
}

// embed is used to test embedded structures.
type embed struct {
	s string
}

// embedwrap is used to test embedded structures.
type embedwrap struct {
	embed
	e *embed
}

// keyStruct is used to test maps keyed by a struct.
type keyStruct struct {
	A int
	B string
}

// keyStringer is used to test maps keyed by a struct that has a String method.
type keyStringer struct{ N int }

// String sorts in the reverse order of N: with SpewKeys the map key sorter
// calls it, although the rendered key does not.
func (k keyStringer) String() string { return string(rune('z' - k.N)) }

// pKeyStringer is a map key whose String method has a pointer receiver.
type pKeyStringer struct{ N int }

// String sorts in the reverse order of N.
func (k *pKeyStringer) String() string { return string(rune('z' - k.N)) }

// devicesPerNUMA, podDevicesEntry and checkpointData have the shape of the
// kubelet device manager checkpoint, whose checksum is a hash of ForHash.
type devicesPerNUMA map[int64][]string

type podDevicesEntry struct {
	PodUID        string
	ContainerName string
	ResourceName  string
	DeviceIDs     devicesPerNUMA
	AllocResp     []byte
}

type checkpointData struct {
	PodDeviceEntries  []podDevicesEntry
	RegisteredDevices map[string][]string
}

// hidden is used to test unexported fields of reference types.
type hidden struct {
	b []byte
	p *int
	i any
	s []string
	m map[string]int
}

// node is used to test a pointer cycle.
type node struct {
	Name string
	Next *node
}

func TestPretty(t *testing.T) {
	tcs := customString("test")
	tpcs := pCustomString("&test")

	tce := customError(0)
	tpce := pCustomError(0)

	teb := embed{"test"}
	tebw := embedwrap{teb, &teb}

	testCases := []struct {
		a    any
		want string
	}{
		{int8(93), "(int8) 93\n"},
		{int16(93), "(int16) 93\n"},
		{int32(93), "(int32) 93\n"},
		{int64(93), "(int64) 93\n"},
		{int(-93), "(int) -93\n"},
		{int8(-93), "(int8) -93\n"},
		{int16(-93), "(int16) -93\n"},
		{int32(-93), "(int32) -93\n"},
		{int64(-93), "(int64) -93\n"},
		{uint(93), "(uint) 93\n"},
		{uint8(93), "(uint8) 93\n"},
		{uint16(93), "(uint16) 93\n"},
		{uint32(93), "(uint32) 93\n"},
		{uint64(93), "(uint64) 93\n"},
		{uintptr(93), "(uintptr) 0x5d\n"},
		{ptr.To(93), "(*int)(93)\n"},
		{float32(93.76), "(float32) 93.76\n"},
		{float64(93.76), "(float64) 93.76\n"},
		{complex64(93i), "(complex64) (0+93i)\n"},
		{complex128(93i), "(complex128) (0+93i)\n"},
		{bool(true), "(bool) true\n"},
		{bool(false), "(bool) false\n"},
		{string("test"), "(string) (len=4) \"test\"\n"},
		{ptr.To("test"), "(*string)((len=4) \"test\")\n"},
		{[1]string{"arr"}, "([1]string) (len=1) {\n  (string) (len=3) \"arr\"\n}\n"},
		{[]string{"slice"}, "([]string) (len=1) {\n  (string) (len=5) \"slice\"\n}\n"},
		{tcs, "(dump.customString) (len=4) \"test\"\n"},
		{&tcs, "(*dump.customString)((len=4) \"test\")\n"},
		{tpcs, "(dump.pCustomString) (len=5) \"&test\"\n"},
		{&tpcs, "(*dump.pCustomString)((len=5) \"&test\")\n"},
		{tce, "(dump.customError) 0\n"},
		{&tce, "(*dump.customError)(0)\n"},
		{tpce, "(dump.pCustomError) 0\n"},
		{&tpce, "(*dump.pCustomError)(0)\n"},
		{
			struct {
				arr   [1]string
				slice []string
				m     map[string]int
			}{
				[1]string{"arr"},
				[]string{"slice"},
				map[string]int{"one": 1},
			},
			"(struct { arr [1]string; slice []string; m map[string]int }) {\n  arr: ([1]string) (len=1) {\n    (string) (len=3) \"arr\"\n  },\n  slice: ([]string) (len=1) {\n    (string) (len=5) \"slice\"\n  },\n  m: (map[string]int) (len=1) {\n    (string) (len=3) \"one\": (int) 1\n  }\n}\n",
		},
		{teb, "(dump.embed) {\n  s: (string) (len=4) \"test\"\n}\n"},
		{tebw, "(dump.embedwrap) {\n  embed: (dump.embed) {\n    s: (string) (len=4) \"test\"\n  },\n  e: (*dump.embed)({\n    s: (string) (len=4) \"test\"\n  })\n}\n"},
		{map[string]int{}, "(map[string]int) {\n}\n"},
		{map[string]int{"one": 1}, "(map[string]int) (len=1) {\n  (string) (len=3) \"one\": (int) 1\n}\n"},
		{map[string]any{"one": 1}, "(map[string]interface {}) (len=1) {\n  (string) (len=3) \"one\": (int) 1\n}\n"},
		{map[string]customString{"key": tcs}, "(map[string]dump.customString) (len=1) {\n  (string) (len=3) \"key\": (dump.customString) (len=4) \"test\"\n}\n"},
		{map[string]customError{"key": tce}, "(map[string]dump.customError) (len=1) {\n  (string) (len=3) \"key\": (dump.customError) 0\n}\n"},
		{map[string]embed{"key": teb}, "(map[string]dump.embed) (len=1) {\n  (string) (len=3) \"key\": (dump.embed) {\n    s: (string) (len=4) \"test\"\n  }\n}\n"},
		{map[string]embedwrap{"key": tebw}, "(map[string]dump.embedwrap) (len=1) {\n  (string) (len=3) \"key\": (dump.embedwrap) {\n    embed: (dump.embed) {\n      s: (string) (len=4) \"test\"\n    },\n    e: (*dump.embed)({\n      s: (string) (len=4) \"test\"\n    })\n  }\n}\n"},
	}

	for i, tc := range testCases {
		s := Pretty(tc.a)
		if tc.want != s {
			t.Errorf("[%d]:\n\texpected %q\n\tgot      %q", i, tc.want, s)
		}
	}
}

func TestForHash(t *testing.T) {
	tcs := customString("test")
	tpcs := pCustomString("&test")

	tce := customError(0)
	tpce := pCustomError(0)

	teb := embed{"test"}
	tebw := embedwrap{teb, &teb}

	cyclic := &node{Name: "a"}
	cyclic.Next = cyclic

	p, q := ptr.To(1), ptr.To(2)

	testCases := []struct {
		a    any
		want string
	}{
		{int8(93), "(int8)93"},
		{int16(93), "(int16)93"},
		{int32(93), "(int32)93"},
		{int64(93), "(int64)93"},
		{int(-93), "(int)-93"},
		{int8(-93), "(int8)-93"},
		{int16(-93), "(int16)-93"},
		{int32(-93), "(int32)-93"},
		{int64(-93), "(int64)-93"},
		{uint(93), "(uint)93"},
		{uint8(93), "(uint8)93"},
		{uint16(93), "(uint16)93"},
		{uint32(93), "(uint32)93"},
		{uint64(93), "(uint64)93"},
		{uintptr(93), "(uintptr)0x5d"},
		{ptr.To(93), "(*int)93"},
		{float32(93.76), "(float32)93.76"},
		{float64(93.76), "(float64)93.76"},
		{complex64(93i), "(complex64)(0+93i)"},
		{complex128(93i), "(complex128)(0+93i)"},
		{bool(true), "(bool)true"},
		{bool(false), "(bool)false"},
		{string("test"), "(string)test"},
		{ptr.To("test"), "(*string)test"},
		{[1]string{"arr"}, "([1]string)[arr]"},
		{[]string{"slice"}, "([]string)[slice]"},
		{tcs, "(dump.customString)test"},
		{&tcs, "(*dump.customString)test"},
		{tpcs, "(dump.pCustomString)&test"},
		{&tpcs, "(*dump.pCustomString)&test"},
		{tce, "(dump.customError)0"},
		{&tce, "(*dump.customError)0"},
		{tpce, "(dump.pCustomError)0"},
		{&tpce, "(*dump.pCustomError)0"},
		{
			struct {
				arr   [1]string
				slice []string
				m     map[string]int
			}{
				[1]string{"arr"},
				[]string{"slice"},
				map[string]int{"one": 1},
			},
			"(struct { arr [1]string; slice []string; m map[string]int }){arr:([1]string)[arr] slice:([]string)[slice] m:(map[string]int)map[one:1]}",
		},
		{teb, "(dump.embed){s:(string)test}"},
		{tebw, "(dump.embedwrap){embed:(dump.embed){s:(string)test} e:(*dump.embed){s:(string)test}}"},
		{map[string]int{}, "(map[string]int)map[]"},
		{map[string]int{"one": 1, "two": 2}, "(map[string]int)map[one:1 two:2]"},
		{map[string]any{"one": 1}, "(map[string]interface {})map[one:(int)1]"},
		{map[string]customString{"key": tcs}, "(map[string]dump.customString)map[key:test]"},
		{map[string]customError{"key": tce}, "(map[string]dump.customError)map[key:0]"},
		{map[string]embed{"key": teb}, "(map[string]dump.embed)map[key:{s:(string)test}]"},
		{map[string]embedwrap{"key": tebw}, "(map[string]dump.embedwrap)map[key:{embed:(dump.embed){s:(string)test} e:(*dump.embed){s:(string)test}}]"},
		{map[int64][]string{1: {"b"}, 0: {"a", "c"}, -3: nil}, "(map[int64][]string)map[-3:<nil> 0:[a c] 1:[b]]"},
		{map[uint8]int{200: 2, 3: 1}, "(map[uint8]int)map[3:1 200:2]"},
		{map[bool]string{true: "t", false: "f"}, "(map[bool]string)map[false:f true:t]"},
		{map[float64]int{2.5: 2, -1.5: 1}, "(map[float64]int)map[-1.5:1 2.5:2]"},
		{map[[2]int]string{{2, 1}: "b", {1, 2}: "a"}, "(map[[2]int]string)map[[1 2]:a [2 1]:b]"},
		{map[keyStruct]int{{2, "b"}: 2, {1, "a"}: 1}, "(map[dump.keyStruct]int)map[{A:(int)1 B:(string)a}:1 {A:(int)2 B:(string)b}:2]"},
		{map[keyStringer]int{{2}: 2, {1}: 1}, "(map[dump.keyStringer]int)map[{N:(int)2}:2 {N:(int)1}:1]"},
		{map[any]string{2: "two", "one": "1", keyStruct{1, "a"}: "s"}, "(map[interface {}]string)map[(dump.keyStruct){A:(int)1 B:(string)a}:s (int)2:two (string)one:1]"},
		{map[*int]string{ptr.To(2): "two", ptr.To(1): "one"}, "(map[*int]string)map[<*>1:one <*>2:two]"},
		{[]byte{}, "([]uint8)[]"},
		{[]byte(nil), "([]uint8)<nil>"},
		{[]byte("abc"), "([]uint8)[97 98 99]"},
		{[]byte{0x00, 0xff, 0x7b, 0x22}, "([]uint8)[0 255 123 34]"},
		{nil, "(interface {})<nil>"},
		{(*int)(nil), "(*int)<nil>"},
		{[]string(nil), "([]string)<nil>"},
		{map[string]int(nil), "(map[string]int)<nil>"},
		{hidden{b: []byte("x"), p: ptr.To(7), i: 3, s: []string{"s"}, m: map[string]int{"k": 1}}, "(dump.hidden){b:([]uint8)[120] p:(*int)7 i:(int)3 s:([]string)[s] m:(map[string]int)map[k:1]}"},
		{hidden{}, "(dump.hidden){b:([]uint8)<nil> p:(*int)<nil> i:(interface {})<nil> s:([]string)<nil> m:(map[string]int)<nil>}"},
		{&keyStruct{1, "a"}, "(*dump.keyStruct){A:(int)1 B:(string)a}"},
		{cyclic, "(*dump.node){Name:(string)a Next:(*dump.node)<shown>}"},
		{
			checkpointData{
				PodDeviceEntries: []podDevicesEntry{
					{"pod1", "con1", "example.com/gpu", devicesPerNUMA{1: {"dev3"}, 0: {"dev1", "dev2"}}, []byte(`{"envs":{"A":"1"}}`)},
					{"pod2", "con2", "example.com/nic", devicesPerNUMA{-1: {"dev9"}}, nil},
				},
				RegisteredDevices: map[string][]string{"example.com/nic": {"dev9"}, "example.com/gpu": {"dev1", "dev2", "dev3"}},
			},
			"(dump.checkpointData){PodDeviceEntries:([]dump.podDevicesEntry)[{PodUID:(string)pod1 ContainerName:(string)con1 ResourceName:(string)example.com/gpu DeviceIDs:(dump.devicesPerNUMA)map[0:[dev1 dev2] 1:[dev3]] AllocResp:([]uint8)[123 34 101 110 118 115 34 58 123 34 65 34 58 34 49 34 125 125]} {PodUID:(string)pod2 ContainerName:(string)con2 ResourceName:(string)example.com/nic DeviceIDs:(dump.devicesPerNUMA)map[-1:[dev9]] AllocResp:([]uint8)<nil>}] RegisteredDevices:(map[string][]string)map[example.com/gpu:[dev1 dev2 dev3] example.com/nic:[dev9]]}",
		},
		{
			// p is <shown> when first met again deeper, and printed after the
			// unrelated pointer q resets what has been seen.
			[]any{[]*int{p, nil}, [][]*int{{p}}, q, [][]*int{{p}}},
			"([]interface {})[([]*int)[<*>1 <nil>] ([][]*int)[[<*><shown>]] (*int)2 ([][]*int)[[<*>1]]]",
		},
		{
			// struct keys sorted by String of an unexported field
			map[struct{ v keyStringer }]int{{keyStringer{1}}: 1, {keyStringer{2}}: 2},
			"(map[struct { v dump.keyStringer }]int)map[{v:(dump.keyStringer){N:(int)2}}:2 {v:(dump.keyStringer){N:(int)1}}:1]",
		},
		{
			// Map keys are not addressable: only builds with the unsafe bypass
			// call a pointer-receiver String on them.
			map[pKeyStringer]int{{1}: 1, {2}: 2},
			"(map[dump.pKeyStringer]int)map[{N:(int)2}:2 {N:(int)1}:1]",
		},
		{
			// struct keys of a map in an unexported field
			struct{ m map[keyStruct]int }{map[keyStruct]int{{1, "a"}: 1}},
			"(struct { m map[dump.keyStruct]int }){m:(map[dump.keyStruct]int)map[%!v(PANIC=Format method: reflect.Value.Interface: cannot return value obtained from unexported field or method)",
		},
	}

	for i, tc := range testCases {
		s := ForHash(tc.a)
		if tc.want != s {
			t.Errorf("[%d]:\n\texpected %q\n\tgot      %q", i, tc.want, s)
		}
	}
}

func TestOneLine(t *testing.T) {
	tcs := customString("test")
	tpcs := pCustomString("&test")

	tce := customError(0)
	tpce := pCustomError(0)

	teb := embed{"test"}
	tebw := embedwrap{teb, &teb}

	testCases := []struct {
		a    any
		want string
	}{
		{int8(93), "(int8)93"},
		{int16(93), "(int16)93"},
		{int32(93), "(int32)93"},
		{int64(93), "(int64)93"},
		{int(-93), "(int)-93"},
		{int8(-93), "(int8)-93"},
		{int16(-93), "(int16)-93"},
		{int32(-93), "(int32)-93"},
		{int64(-93), "(int64)-93"},
		{uint(93), "(uint)93"},
		{uint8(93), "(uint8)93"},
		{uint16(93), "(uint16)93"},
		{uint32(93), "(uint32)93"},
		{uint64(93), "(uint64)93"},
		{uintptr(93), "(uintptr)0x5d"},
		{ptr.To(93), "(*int)93"},
		{float32(93.76), "(float32)93.76"},
		{float64(93.76), "(float64)93.76"},
		{complex64(93i), "(complex64)(0+93i)"},
		{complex128(93i), "(complex128)(0+93i)"},
		{bool(true), "(bool)true"},
		{bool(false), "(bool)false"},
		{string("test"), "(string)test"},
		{ptr.To("test"), "(*string)test"},
		{[1]string{"arr"}, "([1]string)[arr]"},
		{[]string{"slice"}, "([]string)[slice]"},
		{tcs, "(dump.customString)test"},
		{&tcs, "(*dump.customString)test"},
		{tpcs, "(dump.pCustomString)&test"},
		{&tpcs, "(*dump.pCustomString)&test"},
		{tce, "(dump.customError)0"},
		{&tce, "(*dump.customError)0"},
		{tpce, "(dump.pCustomError)0"},
		{&tpce, "(*dump.pCustomError)0"},
		{
			struct {
				arr   [1]string
				slice []string
				m     map[string]int
			}{
				[1]string{"arr"},
				[]string{"slice"},
				map[string]int{"one": 1},
			},
			"(struct { arr [1]string; slice []string; m map[string]int }){arr:([1]string)[arr] slice:([]string)[slice] m:(map[string]int)map[one:1]}",
		},
		{teb, "(dump.embed){s:(string)test}"},
		{tebw, "(dump.embedwrap){embed:(dump.embed){s:(string)test} e:(*dump.embed){s:(string)test}}"},
		{map[string]int{}, "(map[string]int)map[]"},
		{map[string]int{"one": 1}, "(map[string]int)map[one:1]"},
		{map[string]any{"one": 1}, "(map[string]interface {})map[one:(int)1]"},
		{map[string]customString{"key": tcs}, "(map[string]dump.customString)map[key:test]"},
		{map[string]customError{"key": tce}, "(map[string]dump.customError)map[key:0]"},
		{map[string]embed{"key": teb}, "(map[string]dump.embed)map[key:{s:(string)test}]"},
		{map[string]embedwrap{"key": tebw}, "(map[string]dump.embedwrap)map[key:{embed:(dump.embed){s:(string)test} e:(*dump.embed){s:(string)test}}]"},
	}

	for i, tc := range testCases {
		s := OneLine(tc.a)
		if tc.want != s {
			t.Errorf("[%d]:\n\texpected %q\n\tgot      %q", i, tc.want, s)
		}
	}
}
