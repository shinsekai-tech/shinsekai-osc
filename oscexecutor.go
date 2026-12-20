package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"log"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/regulad/osc52pty/internal/clipboard"
	"github.com/regulad/osc52pty/parser"
)

type oscExecutor struct {
	inputDataSender dataSender
	parser          *parser.Parser
}

var _ shellInterceptor = (*oscExecutor)(nil)

func (oe *oscExecutor) Init(inputDataSender, outputDataSender dataSender) *oscExecutor {
	oe.inputDataSender = inputDataSender
	oe.parser = parser.New(escapeSequenceBegin, escapeSequenceEnd, oe.handleDataToCopy, outputDataSender)
	return oe
}

func (oe *oscExecutor) HandleInputData(data []byte) bool {
	return oe.inputDataSender(data)
}

func (oe *oscExecutor) HandleOutputData(data []byte) bool {
	before := oe.parser.Oversized()
	ok := oe.parser.FeedData(data)
	if dropped := oe.parser.Oversized() - before; dropped > 0 {
		log.Printf("discarded %d oversized clipboard request(s)", dropped)
	}
	return ok
}

func (oe *oscExecutor) FinishOutput() {
	if err := oe.parser.Finish(); err != nil && err != parser.ErrRejected {
		log.Printf("terminal output: %v", err)
	}
}

func (oe *oscExecutor) handleDataToCopy(data []byte) bool {
	if request, ok := bytes.CutPrefix(data, []byte("p;")); ok {
		if err := setPrimaryClipboard(clipboard.System{}, request); err != nil {
			log.Printf("set primary clipboard failed: %v", err)
		}
		return true
	}

	cmdLine := copyToClipboardCmdLine()

	if cmdLine == nil {
		log.Printf("set clipboard failed: no clipboard tool found")
		return true
	}

	if err := setClipboard(cmdLine, data); err != nil {
		log.Printf("set clipboard failed: %v", err)
	}

	return true
}

var (
	escapeSequenceBegin = []byte("\x1b]52;")
	escapeSequenceEnd   = []byte("\x07")
)

// copyToClipboardCmdLine picks the platform's own clipboard tool, looked up on
// every copy so that one started from a session without a display still finds
// it once one appears (and the reverse).
func copyToClipboardCmdLine() []string {
	return pickCopyCmdLine(runtime.GOOS, os.Getenv, exec.LookPath, isWSL())
}

func pickCopyCmdLine(goos string, getenv func(string) string, lookPath func(string) (string, error), wsl bool) []string {
	has := func(name string) bool {
		_, err := lookPath(name)
		return err == nil
	}

	switch {
	case goos == "darwin":
		return []string{"/usr/bin/pbcopy", "-pboard", "general"}
	case wsl && has("clip.exe"):
		return []string{"clip.exe"}
	case getenv("PREFIX") != "" && has("termux-clipboard-set"):
		// PREFIX is set by Termux
		return []string{"termux-clipboard-set"}
	case getenv("WAYLAND_DISPLAY") != "" && has("wl-copy"):
		return []string{"wl-copy", "--type", "text/plain"}
	case getenv("DISPLAY") != "" && has("xclip"):
		return []string{"xclip", "-selection", "clipboard", "-i"}
	case getenv("DISPLAY") != "" && has("xsel"):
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

func setClipboard(copyToClipboardCmdLine []string, rawData []byte) error {
	// at this point, string will still be prepended by command and seperator
	// https://invisible-island.net/xterm/ctlseqs/ctlseqs.html
	//        The first, Pc, may contain zero or more characters from the
	//        set c , p , q , s , 0 , 1 , 2 , 3 , 4 , 5 , 6 , and 7 .  It is
	//        used to construct a list of selection parameters for
	//        clipboard, primary, secondary, select, or cut-buffers 0
	//        through 7 respectively, in the order given.  If the parameter
	//        is empty, xterm uses s 0 , to specify the configurable
	//        primary/clipboard selection and cut-buffer 0.
	// (thank you https://github.com/tmux/tmux/issues/4847#issuecomment-3863645137)

	// macOS *kind of* has multiple clipboards (manpage snippet from pbcopy below)
	// but the only one relevant to terminal use is general. therefore the argument from
	// the OSC can be safely dropped and the general clipboard used.
	//        -pboard {general | ruler | find | font}
	//            specifies which pasteboard to copy to or paste from.  If no pasteboard is given, the general pasteboard will be used by default.

	if idx := bytes.IndexByte(rawData, ';'); idx != -1 {
		rawData = rawData[idx+1:]
	}

	buffer := make([]byte, base64.StdEncoding.DecodedLen(len(rawData)))
	n, err := base64.StdEncoding.Decode(buffer, rawData)

	if err != nil {
		return err
	}

	data := buffer[:n]
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, copyToClipboardCmdLine[0], copyToClipboardCmdLine[1:]...)
	command.Stdin = bytes.NewReader(data)

	if err := command.Run(); err != nil {
		return err
	}

	return nil
}

func setPrimaryClipboard(backend clipboard.Clipboard, encoded []byte) error {
	data, err := base64.StdEncoding.DecodeString(string(encoded))
	if err != nil {
		return err
	}
	return backend.Set("p", data)
}
