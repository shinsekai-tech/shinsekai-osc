// Package osc52 validates and decodes OSC 52 writes without performing I/O.
// A valid request does not authenticate its sender or authorize execution.
package osc52

import (
	"bytes"
	"encoding/base64"
	"errors"
)

// MaxCapture bounds the selector, separator and encoded payload together.
const MaxCapture = 1 << 20

// Selection identifies one destination for a write.
type Selection string

const (
	Clipboard Selection = "c"
	Primary   Selection = "p"
)

// Request owns its decoded bytes. An empty Data slice is a zero-byte write.
type Request struct {
	Selection Selection
	Data      []byte
}

var (
	ErrTooLarge    = errors.New("osc52: capture too large")
	ErrMalformed   = errors.New("osc52: malformed write")
	ErrUnsupported = errors.New("osc52: unsupported selection or operation")
)

var encoding = base64.StdEncoding.Strict()

// Decode accepts selector;base64 without the OSC introducer or terminator.
// An empty selector means Clipboard. Queries and multi-target requests are
// unsupported. Errors return a zero Request, including on partial decoding.
func Decode(capture []byte) (Request, error) {
	if len(capture) > MaxCapture {
		return Request{}, ErrTooLarge
	}
	sep := bytes.IndexByte(capture, ';')
	if sep < 0 {
		return Request{}, ErrMalformed
	}
	payload := capture[sep+1:]
	if bytes.IndexByte(payload, ';') >= 0 {
		return Request{}, ErrMalformed
	}

	var selection Selection
	switch string(capture[:sep]) {
	case "", string(Clipboard):
		selection = Clipboard
	case string(Primary):
		selection = Primary
	default:
		return Request{}, ErrUnsupported
	}
	if len(payload) == 1 && payload[0] == '?' {
		return Request{}, ErrUnsupported
	}
	// Even Strict ignores CR and LF. Reject both before allocating.
	if len(payload)%4 != 0 || bytes.IndexAny(payload, "\r\n") >= 0 {
		return Request{}, ErrMalformed
	}
	buf := make([]byte, encoding.DecodedLen(len(payload)))
	n, err := encoding.Decode(buf, payload)
	if err != nil {
		return Request{}, ErrMalformed
	}
	return Request{Selection: selection, Data: buf[:n:n]}, nil
}
