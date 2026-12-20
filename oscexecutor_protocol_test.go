package main

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/shinsekai-tech/shinsekai-osc/parser"
)

type writeRecorder struct{ writes [][2]string }

func (r *writeRecorder) Set(selection string, data []byte) error {
	r.writes = append(r.writes, [2]string{selection, string(data)})
	return nil
}

func TestOnlyValidatedWritesExecute(t *testing.T) {
	var output bytes.Buffer
	oe := new(oscExecutor).Init(nil, func(data []byte) bool { output.Write(data); return true })
	recorder := new(writeRecorder)
	oe.backend = recorder
	feed := func(data []byte) {
		t.Helper()
		if !oe.HandleOutputData(data) {
			t.Fatal("stream stopped")
		}
	}
	frame := func(s string) {
		for _, b := range []byte("\x1b]52;" + s + "\x07") {
			feed([]byte{b})
		}
	}
	feed([]byte("before"))
	for _, s := range []string{"", "QQ==", "c;QQ==;", "q;QQ==", "cp;QQ==", "pp;QQ==", "s;", "c;?", "p;?", ";?", "p;AB==", "c;AAAA!AAA", "c;QQ==\r\n\r\n"} {
		frame(s)
	}
	feed([]byte("\x1b]52;p;"))
	feed(bytes.Repeat([]byte("A"), parser.DefaultMaxCapture))
	feed([]byte("\x07"))
	if len(recorder.writes) != 0 || oe.parser.Oversized() != 1 {
		t.Fatal("rejected input reached backend or missed overflow")
	}
	frame(";QQ==")
	frame("p;AP8=")
	frame("c;")
	frame("p;")
	frame("c;aGVsbG8gY2xpcGJvYXJkCg==")
	feed([]byte("after\x1b]52;c;QQ=="))
	oe.FinishOutput()
	want := [][2]string{{"c", "A"}, {"p", "\x00\xff"}, {"c", ""}, {"p", ""}, {"c", "hello clipboard\n"}}
	if !reflect.DeepEqual(recorder.writes, want) || output.String() != "beforeafter" || oe.parser.Finish() != parser.ErrIncomplete {
		t.Fatalf("writes %q ordinary %q", recorder.writes, output.String())
	}
}
