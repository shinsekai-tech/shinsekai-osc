package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// Keep signal delivery and the stdin reader inside a disposable process.
// Neither side opens the invoking terminal.
func TestTerminalLifecycle(t *testing.T) {
	cases := []struct {
		name, script string
		code         int
	}{
		{"normal", "exit 0", 0},
		{"nonzero", "exit 17", 17},
		{"signal", "kill -TERM $$", -1},
	}
	for _, tc := range cases {
		if os.Getenv("OSC_PTY_FIXTURE") == tc.name {
			runTerminalFixture(t, tc.script, tc.code)
			return
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestTerminalLifecycle$")
			cmd.Env = append(os.Environ(), "OSC_PTY_FIXTURE="+tc.name)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("isolated PTY: %v\n%s", err, out)
			}
		})
	}
}

func runTerminalFixture(t *testing.T, script string, want int) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	defer slave.Close()
	fd := int(slave.Fd())
	state := func() term.State {
		st, err := term.GetState(fd)
		if err != nil {
			t.Fatal(err)
		}
		return *st
	}
	original := state()
	if _, err := term.MakeRaw(fd); err != nil {
		t.Fatal(err)
	}
	raw := state()
	if raw == original {
		t.Fatal("fixture is already raw")
	}
	if err := term.Restore(fd, &original); err != nil {
		t.Fatal(err)
	}

	size := func(rows uint16) {
		if err := pty.Setsize(master, &pty.Winsize{Rows: rows, Cols: 90}); err != nil {
			t.Fatal(err)
		}
	}
	size(24)
	var s shell
	if err := s.Open(shellOptions{CmdLine: []string{"sh", "-c", "read line || exit 99; " + script}, Stdin: slave, Stdout: nopOutput{io.Discard}}); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if state() != raw {
		t.Fatal("shell did not enter raw mode")
	}
	waitSize := func(rows int) {
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			r, c, err := pty.Getsize(s.ptmx)
			if err != nil {
				t.Fatal(err)
			}
			if r == rows && c == 90 {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatalf("missing resize to %d rows", rows)
	}
	waitSize(24)
	size(39)
	if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
		t.Fatal(err)
	}
	waitSize(39)
	if _, err := master.Write([]byte("ready\n")); err != nil {
		t.Fatal(err)
	}
	code, err := s.Wait()
	if err != nil || code != want {
		t.Fatalf("exit %d, want %d, err %v", code, want, err)
	}
	s.Close()
	if state() != original {
		t.Fatal("original terminal state not restored")
	}

	// A later resize must not deliver to a closed shell notification channel.
	observed := make(chan os.Signal, 1)
	signal.Notify(observed, syscall.SIGWINCH)
	defer signal.Stop(observed)
	if err := syscall.Kill(os.Getpid(), syscall.SIGWINCH); err != nil {
		t.Fatal(err)
	}
	select {
	case <-observed:
	case <-time.After(time.Second):
		t.Fatal("missing post-close signal")
	}
}

type nopOutput struct{ io.Writer }

func (nopOutput) Close() error { return nil }

func TestTerminalSetupErrors(t *testing.T) {
	t.Run("missing executable", func(t *testing.T) {
		master, slave, err := pty.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer master.Close()
		defer slave.Close()
		var s shell
		if err := s.Open(shellOptions{CmdLine: []string{t.TempDir() + "/missing"}, Stdin: slave, Stdout: nopOutput{io.Discard}}); err == nil {
			t.Fatal("unexpected success")
		}
		if _, err := slave.Stat(); err == nil {
			t.Fatal("input remained open")
		}
	})
	t.Run("nonterminal", func(t *testing.T) {
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var s shell
		if err := s.Open(shellOptions{CmdLine: []string{"true"}, Stdin: f, Stdout: nopOutput{io.Discard}}); err == nil {
			t.Fatal("unexpected success")
		}
		if s.command == nil || s.command.Process == nil {
			t.Fatal("failed before raw mode setup")
		}
		_ = s.command.Wait()
		if _, err := s.ptmx.Stat(); err == nil {
			t.Fatal("child PTY remained open")
		}
	})
}
