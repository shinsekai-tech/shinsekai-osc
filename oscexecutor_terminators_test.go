package main

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/shinsekai-tech/shinsekai-osc/osc52"
	"github.com/shinsekai-tech/shinsekai-osc/parser"
)

func TestExecutorTerminators(t *testing.T) {
	const open = "\x1b]52;"
	const st = "\x1b\\"
	const bel = "\x07"
	const before = "\x1b[31m\x1b]51;ordinary\x07\x1b\\"
	const after = "\x1b[0m\x1b"
	expected := [][2]string{{"c", "\x00\xff"}, {"p", "B"}, {"c", "C"}}
	for _, ends := range [][3]string{{bel, bel, bel}, {st, st, st}, {st, bel, st}, {bel, st, bel}} {
		data := []byte(before + open + "c;AP8=" + ends[0] + open + "p;Qg==" + ends[1] + open + ";Qw==" + ends[2] + after)
		for split := -1; split <= len(data); split++ {
			var out bytes.Buffer
			oe := new(oscExecutor).Init(nil, func(b []byte) bool { out.Write(b); return true })
			r := new(writeRecorder)
			oe.backend = r
			feed := func(b []byte) {
				if !oe.HandleOutputData(b) {
					t.Fatal("feed")
				}
			}
			if split < 0 {
				for i := range data {
					feed(data[i : i+1])
				}
			} else {
				feed(data[:split])
				feed(data[split:])
			}
			oe.FinishOutput()
			if oe.parser.Finish() != nil || !reflect.DeepEqual(r.writes, expected) || out.String() != before+after {
				t.Fatalf("ends %q split %d writes %q output %q", ends, split, r.writes, out.String())
			}
		}
	}
}

func TestExecutorFailedTerminators(t *testing.T) {
	const open = "\x1b]52;"
	for _, end := range []string{"\x07", "\x1b\\"} {
		oe := new(oscExecutor).Init(nil, func([]byte) bool { t.Fatal("leaked rejected bytes"); return false })
		r := new(writeRecorder)
		oe.backend = r
		feed := func(b []byte) {
			if !oe.HandleOutputData(b) {
				t.Fatal("feed")
			}
		}
		for _, bad := range []string{"c;QQ==\x1bX", "c;QQ==\x1b", "c;QQ==\x9c", "p;?", "cp;QQ==", "c;bad!"} {
			feed([]byte(open + bad))
			feed([]byte(end))
		}
		feed([]byte(open + "c;"))
		feed(bytes.Repeat([]byte("A"), osc52.MaxCapture-1))
		for _, b := range []byte(end) {
			feed([]byte{b})
		}
		if len(r.writes) != 0 || oe.parser.Oversized() != 1 {
			t.Fatal("rejected input reached backend or missed overflow")
		}
		feed([]byte(open + "p;Qg==" + end + open + "c;QQ==\x1b"))
		oe.FinishOutput()
		if oe.parser.Finish() != parser.ErrIncomplete || !reflect.DeepEqual(r.writes, [][2]string{{"p", "B"}}) {
			t.Fatalf("end %q writes %q", end, r.writes)
		}
	}
}
