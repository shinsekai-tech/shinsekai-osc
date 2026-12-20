package clipboard

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

type System struct {
	Timeout time.Duration
}

func (s System) Set(selection string, data []byte) error {
	if selection != "c" && selection != "p" {
		return fmt.Errorf("unsupported clipboard selection %q", selection)
	}

	cmdline := copyCommand(selection)
	if len(cmdline) == 0 {
		return fmt.Errorf("no compatible clipboard tool found")
	}

	return s.run(cmdline, data)
}

func (s System) run(cmdline []string, data []byte) error {
	timeout := System{}.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if s.Timeout > 0 {
		timeout = s.Timeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdline[0], cmdline[1:]...)
	cmd.Stdin = bytes.NewReader(data)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clipboard command %q failed: %w", cmdline[0], err)
	}

	return nil
}

func copyCommand(selection string) []string {
	return pickCopyCmdLine(
		runtime.GOOS,
		os.Getenv,
		exec.LookPath,
		isWSL(),
		selection,
	)
}

func pickCopyCmdLine(
	goos string,
	getenv func(string) string,
	lookPath func(string) (string, error),
	wsl bool,
	selection string,
) []string {
	if selection != "c" && selection != "p" {
		return nil
	}

	has := func(name string) bool {
		_, err := lookPath(name)
		return err == nil
	}

	primary := selection == "p"

	switch {
	case goos == "darwin":
		if primary {
			return nil
		}
		return []string{"/usr/bin/pbcopy", "-pboard", "general"}

	case wsl && has("clip.exe"):
		if primary {
			return nil
		}
		return []string{"clip.exe"}

	case getenv("PREFIX") != "" && has("termux-clipboard-set"):
		if primary {
			return nil
		}
		return []string{"termux-clipboard-set"}

	case getenv("WAYLAND_DISPLAY") != "" && has("wl-copy"):
		if primary {
			return []string{"wl-copy", "--primary", "--type", "text/plain"}
		}
		return []string{"wl-copy", "--type", "text/plain"}

	case getenv("DISPLAY") != "" && has("xclip"):
		if primary {
			return []string{"xclip", "-selection", "primary", "-i"}
		}
		return []string{"xclip", "-selection", "clipboard", "-i"}

	case getenv("DISPLAY") != "" && has("xsel"):
		if primary {
			return []string{"xsel", "--primary", "--input"}
		}
		return []string{"xsel", "--clipboard", "--input"}
	}

	return nil
}

func isWSL() bool {
	if runtime.GOOS != "linux" {
		return false
	}

	_, err := os.Stat("/proc/sys/fs/binfmt_misc/WSLInterop")
	return err == nil || os.Getenv("WSL_DISTRO_NAME") != ""
}
