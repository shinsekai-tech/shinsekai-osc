package main

import (
	"io"
	"io/ioutil"
	"testing"
)

func TestShell(t *testing.T) {
	var s shell
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	err := s.Open(shellOptions{
		CmdLine: []string{"head", "-1"},
		Stdin:   stdinR,
		Stdout:  stdoutW,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = stdinW.Write([]byte("hello world\n"))
	if err != nil {
		t.Fatal(err)
	}
	exitCode, err := s.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if exitCode != 0 {
		t.Fatalf("exit code %d, want 0", exitCode)
	}
	output, err := ioutil.ReadAll(stdoutR)
	if err != nil {
		t.Fatal(err)
	}
	if want := "hello world\r\nhello world\r\n"; string(output) != want {
		t.Fatalf("output %q, want %q", output, want)
	}
}
