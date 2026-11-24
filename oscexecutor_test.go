package main

import (
	"encoding/base64"
	"errors"
	"io/ioutil"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetClipboard(t *testing.T) {
	tempFile, err := ioutil.TempFile("", "osc52pty")
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	defer os.Remove(tempFile.Name())
	text := "hello clipboard\n"
	encodedText := base64.StdEncoding.EncodeToString([]byte(text))
	err = setClipboard([]string{"tee", tempFile.Name()}, []byte(encodedText))
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	t.Log(tempFile.Name())
	data, err := ioutil.ReadFile(tempFile.Name())
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	assert.Equal(t, text, string(data))
}

func TestPickCopyCmdLine(t *testing.T) {
	env := func(vars map[string]string) func(string) string {
		return func(k string) string { return vars[k] }
	}
	path := func(tools ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			for _, tool := range tools {
				if tool == name {
					return "/usr/bin/" + name, nil
				}
			}
			return "", errors.New("not found")
		}
	}

	for _, tc := range []struct {
		name  string
		goos  string
		vars  map[string]string
		tools []string
		wsl   bool
		want  []string
	}{
		{"darwin", "darwin", nil, nil, false, []string{"/usr/bin/pbcopy", "-pboard", "general"}},
		{"wsl", "linux", map[string]string{"DISPLAY": ":0"}, []string{"clip.exe", "xclip"}, true, []string{"clip.exe"}},
		{"termux", "android", map[string]string{"PREFIX": "/data/data/com.termux/files/usr"}, []string{"termux-clipboard-set"}, false, []string{"termux-clipboard-set"}},
		{"wayland", "linux", map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}, []string{"wl-copy", "xclip"}, false, []string{"wl-copy", "--type", "text/plain"}},
		{"wayland without wl-copy", "linux", map[string]string{"WAYLAND_DISPLAY": "wayland-0", "DISPLAY": ":0"}, []string{"xclip"}, false, []string{"xclip", "-selection", "clipboard", "-i"}},
		{"x11 xsel", "linux", map[string]string{"DISPLAY": ":0"}, []string{"xsel"}, false, []string{"xsel", "--clipboard", "--input"}},
		{"no display", "linux", nil, []string{"wl-copy", "xclip"}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, pickCopyCmdLine(tc.goos, env(tc.vars), path(tc.tools...), tc.wsl))
		})
	}
}
