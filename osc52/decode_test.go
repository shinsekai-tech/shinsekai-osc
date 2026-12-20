package osc52_test

import (
	"bytes"
	"testing"

	"github.com/shinsekai-tech/shinsekai-osc/osc52"
)

func TestWrites(t *testing.T) {
	for _, tc := range []struct {
		capture   string
		selection osc52.Selection
		data      string
	}{
		{"c;SGk=", osc52.Clipboard, "Hi"},
		{"p;QQ==", osc52.Primary, "A"},
		{";YWJj", osc52.Clipboard, "abc"},
		{"c;AP8+/w==", osc52.Clipboard, "\x00\xff>\xff"},
		{"p;Pw==", osc52.Primary, "?"},
		{";", osc52.Clipboard, ""},
		{"c;", osc52.Clipboard, ""},
		{"p;", osc52.Primary, ""},
	} {
		t.Run(tc.capture, func(t *testing.T) {
			r, err := osc52.Decode([]byte(tc.capture))
			if err != nil || r.Selection != tc.selection || string(r.Data) != tc.data {
				t.Fatalf("%+v %v", r, err)
			}
		})
	}
}

func checkRejected(t *testing.T, input []byte, want error) {
	t.Helper()
	for i := 0; i < 2; i++ {
		r, err := osc52.Decode(input)
		if err != want || r.Selection != "" || r.Data != nil {
			t.Fatalf("len=%d: got %q data length %d error %v, want zero request and %v", len(input), r.Selection, len(r.Data), err, want)
		}
	}
}

func TestRejected(t *testing.T) {
	for _, s := range []string{"", "QQ==", "c", "?", "c;QQ==;", ";a;b", "p;;", "q;?;", "c;QQ", "c;QQ=", "p;QQ===", "c;=AAA", "c;AA=A", "c;AAAA====", "c;AAAA!AAA", "p;AA-_", "c;QQ==AAAA", "p;AB==", "c;AAB=", "c;AA A", "c;AAAA\r\n\r\n", "c;AA\x00A", "c;??", "c;?AAA", "c;AA==\x07"} {
		t.Run("malformed/"+s, func(t *testing.T) { checkRejected(t, []byte(s), osc52.ErrMalformed) })
	}
	for _, s := range []string{"q;QQ==", "s;QQ==", "0;QQ==", "7;QQ==", "x;QQ==", "C;QQ==", "cp;QQ==", "pc;QQ==", "cc;QQ==", "pp;QQ==", "p ;QQ==", "q;bad", "c;?", "p;?", ";?", "c,p;QQ=="} {
		t.Run("unsupported/"+s, func(t *testing.T) { checkRejected(t, []byte(s), osc52.ErrUnsupported) })
	}
}

func TestOwnedBytes(t *testing.T) {
	src := []byte("p;QUJD")
	a, err := osc52.Decode(src)
	if err != nil {
		t.Fatal(err)
	}
	b, err := osc52.Decode(src)
	if err != nil {
		t.Fatal(err)
	}
	src[2] = 'X'
	if string(a.Data) != "ABC" {
		t.Fatal("input mutation affected data")
	}
	a.Data[0] = 'Z'
	if string(b.Data) != "ABC" || string(src) != "p;XUJD" {
		t.Fatal("shared payload storage")
	}
}

func TestSizeLimit(t *testing.T) {
	// Largest complete quartet count that fits with an explicit selection.
	b := append([]byte("c;"), bytes.Repeat([]byte("A"), osc52.MaxCapture-4)...)
	r, err := osc52.Decode(b)
	if err != nil || len(r.Data) != 786429 || cap(r.Data) != 786429 {
		t.Fatalf("len=%d cap=%d err=%v", len(r.Data), cap(r.Data), err)
	}
	checkRejected(t, append(b, 'A', 'A'), osc52.ErrMalformed)
	checkRejected(t, append(b, 'A', 'A', 'A'), osc52.ErrTooLarge)
	checkRejected(t, append(b, 'A', 'A', 'A', 'A'), osc52.ErrTooLarge)
}
