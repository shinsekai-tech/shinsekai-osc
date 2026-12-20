# Shinsekai OSC

**Alpha · v0.1.0-alpha.1**

Use Shinsekai OSC to split byte streams into ordinary output and bounded
frames, or to decode an OSC 52 clipboard write without executing it.
The two Go packages use only the standard library and can be imported
independently. The repository also contains the `oscpty` command.

**The CLI automatically writes to the clipboard.** Output from a remote
command or an untrusted file can replace clipboard contents. A well-formed
frame provides no evidence of sender identity or permission. Use the
libraries when your application needs to decide whether to act. See
[Security](SECURITY.md).

## Build and install from a checkout

The module path is `github.com/shinsekai-tech/shinsekai-osc`.
Build from the checkout root. For a tagged installation once the prerelease
is available, use `go install github.com/shinsekai-tech/shinsekai-osc/cmd/oscpty@v0.1.0-alpha.1`.

Run `go build ./cmd/oscpty` to build the primary executable, `oscpty`.
Run `go install ./cmd/oscpty` to install it in GOBIN or Go's default binary directory.
For scripts expecting the original filename, use `go build -o osc52pty ./cmd/oscpty`.
No wrapper or alias is installed.

The CLI and tests may fetch modules on first use. With a populated module
cache, set `GOPROXY=off` for offline builds. Run `go test ./...` to include
the executable examples.

The module requires Go 1.25.0 or newer for x/term and x/sys.
Only Go 1.27.5 on Linux AMD64 has been verified for this candidate.
Use a maintained Go toolchain. The CLI needs a Unix PTY and a compatible
clipboard utility. The libraries need neither.

## Library examples

To try a local checkout in a separate Go module,
require `github.com/shinsekai-tech/shinsekai-osc v0.0.0` and add a local
`replace github.com/shinsekai-tech/shinsekai-osc => ../shinsekai-osc` in its go.mod,
adjusting the relative checkout path. Imports end in `/parser` and `/osc52`.
The [executable examples](examples/stream_test.go) contain complete imports,
output assertions, and ordinary-output handling. Run `go test -v ./examples`.
They never invoke a clipboard utility.

### Split a generic stream

Import `github.com/shinsekai-tech/shinsekai-osc/parser` and `fmt`. Callbacks run
synchronously. Copy any bytes you keep after a callback returns.

```go
p := parser.NewWithLimit([]byte("["), []byte("]"),
    func(b []byte) bool { fmt.Printf("capture %q\n", b); return true },
    func(b []byte) bool { fmt.Printf("ordinary %q\n", b); return true }, 8)
if p.FeedData([]byte("left[ab")) {
    p.FeedData([]byte("c]right"))
}
if err := p.Finish(); err != nil {
    fmt.Println(err)
}
```

This captures `abc` between the ordinary chunks `left` and `right`.
Use one parser per stream. Keep delimiters immutable and call methods
sequentially. `New` defaults to 1 MiB. `NewWithLimit` and `NewWithEndByte`
require a positive payload limit. Exact-limit captures are accepted.
The first excess byte discards the entire frame through the first complete
closer. Check `Oversized()` for a cumulative count. A missing closer can
absorb later frames. Ordinary callbacks receive at most 32 KiB at a time.

`Finish` flushes a partial opener as ordinary output and drops an open
capture with `ErrIncomplete`. A callback returning false stops the stream
with `ErrRejected`. Finalization is idempotent. See [parser boundaries](parser/README.md).

### Decode without executing

Import `github.com/shinsekai-tech/shinsekai-osc/osc52` and `fmt`. Supply only the bytes
between the opening sequence and terminator.

```go
r, err := osc52.Decode([]byte("p;SGk="))
if err != nil {
    fmt.Println(err)
    return
}
fmt.Printf("%s %q\n", r.Selection, r.Data)
```

The result owns its decoded bytes. Errors return a zero request and one of
`ErrMalformed`, `ErrUnsupported` or `ErrTooLarge`.

### Combine framing and decoding

This example uses both imports and `fmt`. It selects primary writes for
display and declines regular clipboard writes. In an application, check
the trusted source and your execution policy separately.

```go
p := parser.NewWithEndByte([]byte("\x1b]52;"), []byte("\x1b\\"), 0x07,
    func(b []byte) bool {
        r, err := osc52.Decode(b)
        if err == nil && r.Selection == osc52.Primary {
            fmt.Printf("accepted %q\n", r.Data)
        } else {
            fmt.Println("declined")
        }
        return true
    }, func(b []byte) bool { return true }, osc52.MaxCapture)
for _, chunk := range []string{"\x1b]52;c;QQ==\a\x1b]52;p;Qg==\x1b", "\\"} {
    if !p.FeedData([]byte(chunk)) { break }
}
if err := p.Finish(); err != nil { fmt.Println(err) }
if n := p.Oversized(); n != 0 { fmt.Println("oversized", n) }
```

## CLI and supported subset

`oscpty [command [args...]]`

From an interactive terminal, `oscpty sh` starts a wrapped shell.
Use `./oscpty sh` if you built the command in the checkout root.
Arguments are passed through to the child command.
Use `exit` to leave it. With no arguments the command uses SHELL or sh.
The wrapper passes ordinary output through and intercepts the seven-bit
`ESC ] 52 ;` opener, `selector;base64` and BEL (07) or ST (1B 5C).
A lone ESC is insufficient. Both closers work across chunk boundaries.

- Empty selection and `c` target the regular clipboard. `p` targets primary
  and never falls back to the regular clipboard.
- Standard canonical base64 requires padding where applicable and forbids
  whitespace. Empty payloads request zero-byte writes. The backend determines
  their effect. The decoder accepts binary data. System tools may transform it.
- The 1 MiB capture budget includes selector and separator. Increasing a
  generic parser limit does not increase the [decoder limit](osc52/README.md).
- Queries, multiple selections, eight-bit C1 framing and other OSC protocols
  are unsupported. This is a write subset with no claim of full OSC 52 compliance.

Wayland uses `wl-copy` and X11 uses `xclip` or `xsel`. Both paths include
primary selection. The regular clipboard also has command-selection logic
for macOS (`pbcopy`), WSL (`clip.exe`) and Termux (`termux-clipboard-set`).
Linux AMD64 PTY tests and mocked clipboard tests passed. Command-selection
tests do not establish native support on other platforms or live desktop
interoperability.

## Project

For general open-source questions, contact
[opensource@shinsekai.tech](mailto:opensource@shinsekai.tech).
For vulnerabilities, follow the [private reporting guidance](SECURITY.md).

Derived from OSC52PTY by Roy O'Young and subsequent contributors.
See [attribution](NOTICE.md), the original [MIT license](LICENSE),
[changes](CHANGELOG.md) and [contribution guide](CONTRIBUTING.md).
