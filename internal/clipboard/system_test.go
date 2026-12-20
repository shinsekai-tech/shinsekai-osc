package clipboard

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fakeClipboard(t *testing.T, script string) string {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "wl-copy")

	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")
	t.Setenv("DISPLAY", "")
	t.Setenv("PREFIX", "")
	t.Setenv("WSL_DISTRO_NAME", "")

	return dir
}

func TestSystemSetBinaryPayload(t *testing.T) {
	dir := fakeClipboard(t, `cat > "$CLIPBOARD_CAPTURE"`)

	capture := filepath.Join(dir, "captured.bin")
	t.Setenv("CLIPBOARD_CAPTURE", capture)

	payload := []byte{
		0x00, 0x01, 0x7f, 0x80, 0xff,
		'h', 'e', 'l', 'l', 'o',
		0x00, 0xfe,
	}

	if err := (System{}).Set("c", payload); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	got, err := os.ReadFile(capture)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, payload) {
		t.Fatalf("payload mismatch:\ngot:  %v\nwant: %v", got, payload)
	}
}

func TestSystemSetCommandFailure(t *testing.T) {
	fakeClipboard(t, `cat > /dev/null; exit 23`)

	err := (System{}).Set("c", []byte("failure test"))
	if err == nil {
		t.Fatal("expected clipboard command failure")
	}
}

func TestSystemSetMissingUtility(t *testing.T) {
	dir := t.TempDir()

	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")
	t.Setenv("DISPLAY", "")
	t.Setenv("PREFIX", "")
	t.Setenv("WSL_DISTRO_NAME", "")

	err := (System{}).Set("c", []byte("test"))
	if err == nil {
		t.Fatal("expected missing clipboard utility error")
	}
}

func TestSystemSetInvalidSelection(t *testing.T) {
	err := (System{}).Set("invalid", []byte("test"))
	if err == nil {
		t.Fatal("expected invalid selection error")
	}
}

func TestSystemSetTimeout(t *testing.T) {
	fakeClipboard(t, `exec /bin/sleep 2`)

	err := (System{Timeout: 50 * time.Millisecond}).Set(
		"c",
		[]byte("timeout test"),
	)

	if err == nil {
		t.Fatal("expected clipboard command timeout")
	}
}
