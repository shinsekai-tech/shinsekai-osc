// Package parser extracts delimited byte sequences from a stream.
// It performs no decoding, authorization or I/O. Captures grow without
// a size limit, so callers must limit input from untrusted sources.
package parser

// Parser owns the partial matches and capture for one stream. Use New
// to construct it. Do not copy it or feed it concurrently or recursively.
type Parser struct {
	captureBeginPattern pattern
	captureEndPattern   pattern
	capturedDataHandler func([]byte) bool
	ignoredDataHandler  func([]byte) bool
	findCaptureBegin    bool
	capturedData        []byte
}

// New matches nonempty begin and end delimiters, which must remain
// unchanged for the life of the parser. Both callbacks must be non-nil.
// captured receives the bytes between delimiters. ordinary receives
// unmatched output. Both run synchronously in stream order and borrow
// read-only slices valid only during the call. Copy bytes to retain them.
func New(begin, end []byte, captured, ordinary func([]byte) bool) *Parser {
	p := &Parser{capturedDataHandler: captured, ignoredDataHandler: ordinary, findCaptureBegin: true}
	p.captureBeginPattern.Init(begin)
	p.captureEndPattern.Init(end)
	return p
}

// FeedData consumes a chunk, retaining partial matches across calls.
// The caller may reuse data on return. An incomplete capture or delimiter
// prefix stays pending, even after an empty chunk. If either callback
// returns false, FeedData stops immediately and returns false. Discard
// the parser in that case. Record any detailed error in the callback.
func (p *Parser) FeedData(data []byte) bool {
	var ignoredData []byte

Loop:
	for {
		if p.findCaptureBegin {
			ignoredData = ignoredData[:0]
			i, ok := p.captureBeginPattern.FindStop(data, &ignoredData)

			if len(ignoredData) >= 1 {
				if !p.ignoredDataHandler(ignoredData) {
					return false
				}
			}

			if !ok {
				break Loop
			}

			data = data[i:]
			p.findCaptureBegin = false
		} else {
			i, ok := p.captureEndPattern.FindStop(data, &p.capturedData)

			if !ok {
				break Loop
			}

			if !p.capturedDataHandler(p.capturedData) {
				return false
			}

			p.capturedData = nil
			data = data[i:]
			p.findCaptureBegin = true
		}
	}

	return true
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

func (p *pattern) FindStop(data []byte, skippedData *[]byte) (int, bool) {
	i, j := 0, p.matchedPrefixLength

	for ; i < len(data) && j < len(p.raw); i, j = i+1, j+1 {
		k := j

		for j >= 0 && data[i] != p.raw[j] {
			j = p.kmpNext[j]
		}

		if j < k {
			if j < 0 {
				*skippedData = append(*skippedData, p.raw[:k]...)
				*skippedData = append(*skippedData, data[i])
			} else {
				*skippedData = append(*skippedData, p.raw[:k-j]...)
			}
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
