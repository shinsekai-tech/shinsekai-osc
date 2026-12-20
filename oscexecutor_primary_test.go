package main

import "testing"

type primaryClipboardRecorder struct {
	selection string
	data      string
}

func (r *primaryClipboardRecorder) Set(selection string, data []byte) error {
	r.selection = selection
	r.data = string(data)
	return nil
}

func TestSetPrimaryClipboard(t *testing.T) {
	recorder := &primaryClipboardRecorder{}
	if err := setPrimaryClipboard(recorder, []byte("aGVsbG8=")); err != nil {
		t.Fatal(err)
	}
	if recorder.selection != "p" || recorder.data != "hello" {
		t.Fatalf("got selection %q and data %q", recorder.selection, recorder.data)
	}
}
