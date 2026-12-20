package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/shinsekai-tech/shinsekai-osc/parser"
)

func TestExecutorBoundaries(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "mock")
	t.Setenv("DISPLAY", "")
	t.Setenv("PREFIX", "")
	logPath := filepath.Join(dir, "calls")
	t.Setenv("CALLS", logPath)
	script := []byte("#!/bin/sh\necho \"$*\" >> \"$CALLS\"\n/bin/cat >> \"$CALLS\"\n")
	if err := os.WriteFile(filepath.Join(dir, "wl-copy"), script, 0700); err != nil {
		t.Fatal(err)
	}
	var ordinary bytes.Buffer
	oe := new(oscExecutor).Init(nil, func(data []byte) bool { ordinary.Write(data); return true })
	feed := func(data []byte) {
		if !oe.HandleOutputData(data) {
			t.Fatal("unexpected refusal")
		}
	}
	feed([]byte("\x1b]52;c;QQ==\x1b"))
	feed([]byte("\\\x1b]52;p;Qg==\x1b\\"))
	feed([]byte("start\x1b]52;c;"))
	feed(bytes.Repeat([]byte("A"), parser.DefaultMaxCapture))
	feed([]byte("\x07\x1b]52;c;QQ==\x07\x1b]52;p;Qg==\x07end\x1b]5"))
	oe.FinishOutput()
	if ordinary.String() != "startend\x1b]5" || oe.parser.Oversized() != 1 {
		t.Fatalf("ordinary %q, drops %d", ordinary.String(), oe.parser.Oversized())
	}
	oe.Init(nil, func([]byte) bool { t.Fatal("incomplete frame leaked"); return false })
	feed([]byte("\x1b]52;p;Qw=="))
	oe.FinishOutput()
	if oe.parser.Finish() != parser.ErrIncomplete {
		t.Fatal("missing EOF rejection")
	}
	calls, err := os.ReadFile(logPath)
	if err != nil || string(calls) != "--type text/plain\nA--primary --type text/plain\nB--type text/plain\nA--primary --type text/plain\nB" {
		t.Fatalf("mock calls %q, error %v", calls, err)
	}
}
