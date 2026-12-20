package clipboard

import (
	"errors"
	"io/ioutil"
	"os"
	"reflect"
	"testing"
)

func TestSetClipboard(t *testing.T) {
	tempFile, err := ioutil.TempFile("", "osc52pty")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tempFile.Name())
	text := "hello clipboard\n"

	err = (System{}).run([]string{"tee", tempFile.Name()}, []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	t.Log(tempFile.Name())
	data, err := ioutil.ReadFile(tempFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != text {
		t.Errorf("clipboard data %q, want %q", data, text)
	}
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
			got := pickCopyCmdLine(tc.goos, env(tc.vars), path(tc.tools...), tc.wsl, "c")
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("command %#v, want %#v", got, tc.want)
			}
		})
	}
}
