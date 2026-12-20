# osc52pty

[![Build Status](https://travis-ci.com/roy2220/osc52pty.svg?branch=master)](https://travis-ci.com/roy2220/osc52pty) [![Coverage Status](https://codecov.io/gh/roy2220/osc52pty/branch/master/graph/badge.svg)](https://codecov.io/gh/roy2220/osc52pty)

osc52pty recognizes OSC 52 sequences and pipes the content to the platform clipboard tool: `pbcopy` on macOS, `clip.exe` on WSL, `termux-clipboard-set` on Termux, else `wl-copy` under Wayland or `xclip`/`xsel` under X11.

## Clipboard safety and supported frames

**The CLI automatically executes supported validated clipboard writes.**
Untrusted terminal output, including remote command output, can replace
your clipboard or primary selection. Use the wrapper only with output you
trust. Validation neither authenticates the sender nor grants execution
authority. Library consumers must decide whether to execute each request.

The local CLI recognizes seven-bit `ESC ] 52 ;` followed by
`selector;base64` and either BEL (`07`) or seven-bit ST (`1B 5C`, ESC
followed by a backslash). A lone ESC does not terminate a capture.
Both terminators apply during oversized-frame discard. An unterminated
capture can absorb subsequent frames until a closer arrives.

The [OSC 52 write subset](osc52/README.md) accepts an empty selector or
`c` for the regular clipboard and `p` for primary where available. Empty
payloads request zero-byte writes. The capture limit is 1 MiB. Clipboard
queries, multiple selections and eight-bit C1 framing are unsupported.
This project does not claim full OSC 52 compliance.

## Installation

The upstream installation command below installs upstream master. To use
the framing described here, build this checkout locally with `go build .`.

```
go install github.com/regulad/osc52pty@master
```

Now you got the binary:

```
ls -lh "$(go env GOPATH)/bin/osc52pty"
```

## Usage

Launch a shell with `osc52pty` to get OSC 52 supported:

```bash
osc52pty bash
```

Within the shell launched, send a OSC 52 sequence to testify:

```bash
printf "\e]52;c;%s\a" "$(echo -n 'THE TEXT TO COPY' | openssl base64 -A)"
```

Now the system clipboard is set to `THE TEXT TO COPY`.

Note: If you're going to send a OSC 52 sequence through TMUX, use this instead:

```bash
printf "\ePtmux;\e\e]52;c;%s\a\e\\" "$(echo -n 'THE TEXT TO COPY' | openssl base64 -A)"
```

BTW, TMUX's clipboard can play well with the OSC 52, search `set-clipboard` in
`man tmux` for more details.

## See also

- [remote-pbcopy-iterm2](https://github.com/skaji/remote-pbcopy-iterm2)
