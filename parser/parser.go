// Package parser extracts bounded, delimited byte sequences from a stream.
// It performs no decoding, authorization or I/O.
package parser

import "errors"

// DefaultMaxCapture is the maximum payload in bytes used by New.
const DefaultMaxCapture = 1 << 20
const ordinaryLimit = 32 << 10

// Finish distinguishes an unterminated capture from a stopped consumer.
var (
	ErrIncomplete = errors.New("parser: incomplete capture")
	ErrRejected   = errors.New("parser: callback rejected data")
)

// Parser owns one stream. Use New or NewWithLimit. Do not copy a Parser
// or use it concurrently or recursively.
type Parser struct {
	captureBeginPattern pattern
	captureEndPattern   pattern
	capturedDataHandler func([]byte) bool
	ignoredDataHandler  func([]byte) bool
	findCaptureBegin    bool
	capturedData        []byte
	ordinary            []byte
	limit               int
	discarding          bool
	hasEndByte          bool
	endByte             byte
	oversized           uint64
	done                bool
	result              error
}

// New uses DefaultMaxCapture. See NewWithLimit for callback semantics.
func New(begin, end []byte, captured, ordinary func([]byte) bool) *Parser {
	return NewWithLimit(begin, end, captured, ordinary, DefaultMaxCapture)
}

// NewWithLimit accepts payloads up to limit bytes, excluding delimiters.
// It panics on nonpositive limits, empty delimiters or nil handlers.
// Keep delimiters immutable. Callbacks borrow read-only data until return.
// They run synchronously in stream order. Return false to stop the stream.
func NewWithLimit(begin, end []byte, captured, ordinary func([]byte) bool, limit int) *Parser {
	if len(begin) == 0 || len(end) == 0 || captured == nil || ordinary == nil || limit <= 0 {
		panic("parser: require nonempty delimiters, non-nil handlers and a positive limit")
	}
	p := &Parser{capturedDataHandler: captured, ignoredDataHandler: ordinary, findCaptureBegin: true, limit: limit}
	p.captureBeginPattern.Init(begin)
	p.captureEndPattern.Init(end)
	return p
}

// NewWithEndByte behaves like NewWithLimit with one additional closing
// byte. The first complete closer wins. If both finish on the same byte,
// the full end sequence takes precedence.
func NewWithEndByte(begin, end []byte, alternate byte, captured, ordinary func([]byte) bool, limit int) *Parser {
	p := NewWithLimit(begin, end, captured, ordinary, limit)
	p.hasEndByte = true
	p.endByte = alternate
	return p
}

// Oversized counts discarded captures, once per frame at first confirmed
// overflow. Check the change across FeedData calls to detect rejection.
func (p *Parser) Oversized() uint64 { return p.oversized }

// appendWithin grows only up to limit. The caller checks remaining space.
func appendWithin(dst, src []byte, limit int) []byte {
	need := len(dst) + len(src)
	if need > cap(dst) {
		size := 2 * cap(dst)
		if size < need {
			size = need
		}
		if size > limit {
			size = limit
		}
		buf := make([]byte, len(dst), size)
		copy(buf, dst)
		dst = buf
	}
	return append(dst, src...)
}

func (p *Parser) capture(b []byte) bool {
	if p.discarding {
		return true
	}
	if len(b) > p.limit-len(p.capturedData) {
		p.capturedData = nil
		p.discarding = true
		p.oversized++
		return true
	}
	p.capturedData = appendWithin(p.capturedData, b, p.limit)
	return true
}

func (p *Parser) flush() bool {
	if len(p.ordinary) == 0 {
		return true
	}
	ok := p.ignoredDataHandler(p.ordinary)
	p.ordinary = p.ordinary[:0]
	return ok
}

func (p *Parser) output(b []byte) bool {
	for len(b) > 0 {
		n := ordinaryLimit - len(p.ordinary)
		if n > len(b) {
			n = len(b)
		}
		p.ordinary = appendWithin(p.ordinary, b[:n], ordinaryLimit)
		b = b[n:]
		if len(p.ordinary) == ordinaryLimit && !p.flush() {
			return false
		}
	}
	return true
}

// FeedData consumes a chunk. Input may be reused on return. Overflow skips
// through the next closing delimiter and increments Oversized. False means
// a handler stopped the stream or Finish was already called.
func (p *Parser) FeedData(data []byte) bool {
	if p.done {
		return false
	}
	for len(data) > 0 {
		if p.findCaptureBegin {
			i, ok := p.captureBeginPattern.FindStop(data, p.output)
			if i < 0 || !p.flush() {
				p.stop(ErrRejected)
				return false
			}
			if !ok {
				break
			}
			data = data[i:]
			p.findCaptureBegin = false
		} else {
			var alternate *byte
			if p.hasEndByte {
				alternate = &p.endByte
			}
			i, ok := p.captureEndPattern.findStop(data, p.capture, alternate)
			if !ok {
				break
			}
			if !p.discarding && !p.capturedDataHandler(p.capturedData) {
				p.stop(ErrRejected)
				return false
			}
			p.capturedData = nil
			p.discarding = false
			data = data[i:]
			p.findCaptureBegin = true
		}
	}
	return true
}

func (p *Parser) stop(err error) {
	p.done = true
	p.result = err
	p.capturedData = nil
	p.ordinary = nil
}

// Finish closes the stream. It emits a partial opener as ordinary output,
// drops any open capture with ErrIncomplete and reports handler refusal
// as ErrRejected. Repeated calls return the same result.
func (p *Parser) Finish() error {
	if !p.done {
		begin := &p.captureBeginPattern
		switch {
		case !p.findCaptureBegin:
			p.stop(ErrIncomplete)
		case !p.output(begin.raw[:begin.matchedPrefixLength]) || !p.flush():
			p.stop(ErrRejected)
		default:
			p.stop(nil)
		}
	}
	return p.result
}

type pattern struct {
	raw                 []byte
	kmpNext             []int
	matchedPrefixLength int
}

func (p *pattern) Init(raw []byte) *pattern {
	p.raw = raw
	p.kmpNext = makeKMPNext(raw)
	return p
}

// FindStop emits confirmed non-matches, returning -1 on handler rejection.
func (p *pattern) FindStop(data []byte, emit func([]byte) bool) (int, bool) {
	return p.findStop(data, emit, nil)
}

func (p *pattern) findStop(data []byte, emit func([]byte) bool, alternate *byte) (int, bool) {
	i, j := 0, p.matchedPrefixLength

	for ; i < len(data) && j < len(p.raw); i, j = i+1, j+1 {
		if alternate != nil && data[i] == *alternate {
			// Only a prefix one byte short can complete on this same byte.
			// Otherwise the pending prefix is payload before the byte closer.
			complete := j == len(p.raw)-1 && data[i] == p.raw[j]
			if !complete && j > 0 && !emit(p.raw[:j]) {
				return -1, false
			}
			p.matchedPrefixLength = 0
			return i + 1, true
		}
		k := j

		for j >= 0 && data[i] != p.raw[j] {
			j = p.kmpNext[j]
		}

		if j < 0 {
			if (k > 0 && !emit(p.raw[:k])) || !emit(data[i:i+1]) {
				return -1, false
			}
		} else if j < k && !emit(p.raw[:k-j]) {
			return -1, false
		}
	}

	if j < len(p.raw) {
		p.matchedPrefixLength = j
		return 0, false
	}

	p.matchedPrefixLength = 0
	return i, true
}

func makeKMPNext(pattern []byte) []int {
	kmpNext := make([]int, len(pattern))

	for i, j := 0, -1; i < len(pattern); i, j = i+1, j+1 {
		kmpNext[i] = j

		for j >= 0 && pattern[i] != pattern[j] {
			j = kmpNext[j]
		}
	}

	return kmpNext
}
