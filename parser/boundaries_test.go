package parser

import (
	"bytes"
	"reflect"
	"testing"
)

func accept([]byte) bool { return true }

func TestBoundariesAcrossSplits(t *testing.T) {
	for _, tc := range []struct {
		name, begin, end, input string
		limit                   int
		captures                []string
		ordinary                string
		count                   uint64
		result                  error
	}{
		{"empty-exact-binary", "<<", ">>", "a<<>><<\x00\xffz>>b", 3, []string{"", "\x00\xffz"}, "ab", 0, nil},
		{"one-over", "<<", ">>", "a<<1234>>b<<ok>>", 3, []string{"ok"}, "ab", 1, nil},
		{"discard-nested", "[", "]", "[12345[ok]x[bad!][yes]", 3, []string{"yes"}, "x", 2, nil},
		{"overlap", "abab", "XYX", "aabab123XYXYXabab1234XYXababokXYX", 3, []string{"123", "ok"}, "aYX", 1, nil},
		{"false-close", "<", "aab", "<xaaxaab<yaab", 2, []string{"y"}, "", 1, nil},
		{"fallback-at-limit", "<", "aab", "<xaaab", 2, []string{"xa"}, "", 0, nil},
		{"partial-open", "abab", "XYX", "helloaba", 3, nil, "helloaba", 0, nil},
		{"partial-close", "<<", ">>", "x<<123>", 3, nil, "x", 0, ErrIncomplete},
		{"discard-eof", "<<", ">>", "<<1234>", 3, nil, "", 1, ErrIncomplete},
		{"missing-close", "<", ">", "<", 3, nil, "", 0, ErrIncomplete},
		{"equal-delimiters", "|", "|", "|abcd||ok|", 3, []string{"ok"}, "", 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.input)
			for split := -1; split <= len(data); split++ {
				var captures []string
				var ordinary string
				p := NewWithLimit([]byte(tc.begin), []byte(tc.end), func(b []byte) bool { captures = append(captures, string(b)); return true }, func(b []byte) bool { ordinary += string(b); return true }, tc.limit)
				feed := func(b []byte) {
					if !p.FeedData(b) || len(p.capturedData) > tc.limit || cap(p.capturedData) > tc.limit {
						t.Fatalf("split %d feed or bound", split)
					}
				}
				if split < 0 {
					for i := range data {
						feed(data[i : i+1])
					}
				} else {
					feed(data[:split])
					feed(nil)
					feed(data[split:])
				}
				if p.Finish() != tc.result || p.Finish() != tc.result || p.FeedData(nil) || p.FeedData(data) {
					t.Fatalf("split %d lifecycle: %v", split, p.result)
				}
				if !reflect.DeepEqual(tc.captures, captures) || ordinary != tc.ordinary || p.Oversized() != tc.count {
					t.Fatalf("split %d captures=%q ordinary=%q oversized=%d", split, captures, ordinary, p.Oversized())
				}
			}
		})
	}
}

func TestBoundedDiscard(t *testing.T) {
	const limit = 257
	calls := 0
	unexpected := func([]byte) bool { calls++; return true }
	p := NewWithLimit([]byte("["), []byte("aab"), unexpected, unexpected, limit)
	if !p.FeedData([]byte("[")) {
		t.Fatal("open")
	}
	peak := 0
	for i := 1; i <= limit; i++ {
		if !p.FeedData([]byte("x")) || len(p.capturedData) != i || cap(p.capturedData) > limit {
			t.Fatal(i)
		}
		if cap(p.capturedData) > peak {
			peak = cap(p.capturedData)
		}
	}
	if !p.FeedData([]byte("aa")) || p.Oversized() != 0 {
		t.Fatal("premature rejection")
	}
	block := bytes.Repeat([]byte("aaaa"), 16384)
	for i := 0; i < 256; i++ {
		if !p.FeedData(block) || p.Oversized() != 1 || !p.discarding || len(p.capturedData) != 0 || cap(p.capturedData) != 0 || cap(p.ordinary) != 0 || p.captureEndPattern.matchedPrefixLength != 2 {
			t.Fatalf("discard block %d", i)
		}
	}
	allocs := testing.AllocsPerRun(10, func() {
		if !p.FeedData(block) {
			t.Fatal("discard stopped")
		}
	})
	t.Logf("steady discard allocations per 64 KiB feed: %g", allocs)
	if p.Finish() != ErrIncomplete || calls != 0 {
		t.Fatal("discard leaked output")
	}
	t.Logf("peak payload capacity %d, discard capacity %d after at least %d bytes", peak, cap(p.capturedData), 256*len(block))
}

func TestDefaultLimitAndRecovery(t *testing.T) {
	var sizes []int
	p := New([]byte("["), []byte("]"), func(b []byte) bool { sizes = append(sizes, len(b)); return true }, accept)
	if DefaultMaxCapture != 1048576 {
		t.Fatal(DefaultMaxCapture)
	}
	for _, n := range []int{DefaultMaxCapture, DefaultMaxCapture + 1, DefaultMaxCapture + 1, 1} {
		if !p.FeedData([]byte("[")) || !p.FeedData(bytes.Repeat([]byte("x"), n)) || !p.FeedData([]byte("]")) {
			t.Fatal(n)
		}
	}
	if p.Finish() != nil || p.Oversized() != 2 || !reflect.DeepEqual(sizes, []int{DefaultMaxCapture, 1}) {
		t.Fatal(sizes, p.Oversized())
	}
}

func TestOrdinaryBound(t *testing.T) {
	total, peak := 0, 0
	p := New([]byte("["), []byte("]"), accept, func(b []byte) bool {
		if len(b) > ordinaryLimit || cap(b) > ordinaryLimit {
			t.Fatal(len(b), cap(b))
		}
		if cap(b) > peak {
			peak = cap(b)
		}
		total += len(b)
		return true
	})
	data := bytes.Repeat([]byte("x"), 2<<20)
	if !p.FeedData(data) || total != len(data) || cap(p.ordinary) > ordinaryLimit || p.Finish() != nil || cap(p.ordinary) != 0 {
		t.Fatal(total)
	}
	t.Logf("peak ordinary capacity %d bytes", peak)
}

func TestRejectionIsTerminal(t *testing.T) {
	for _, input := range []string{"<<x>>", "ordinary", "<<xx>><<y>>", "<<xx>>ordinary", "<<xx>><", string(bytes.Repeat([]byte("z"), ordinaryLimit+1))} {
		calls := 0
		reject := func([]byte) bool { calls++; return false }
		p := NewWithLimit([]byte("<<"), []byte(">>"), reject, reject, 1)
		if p.FeedData([]byte(input)) != (input == "<<xx>><") {
			t.Fatal("unexpected feed result")
		}
		if p.Finish() != ErrRejected || p.Finish() != ErrRejected || p.FeedData([]byte("<<x>>")) || calls != 1 || cap(p.capturedData) != 0 || cap(p.ordinary) != 0 {
			t.Fatal("rejection lifecycle")
		}
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, create := range []func(){
		func() { New(nil, []byte("]"), accept, accept) },
		func() { New([]byte("["), nil, accept, accept) },
		func() { New([]byte("["), []byte("]"), nil, accept) },
		func() { New([]byte("["), []byte("]"), accept, nil) },
		func() { NewWithLimit([]byte("["), []byte("]"), accept, accept, 0) },
		func() { NewWithLimit([]byte("["), []byte("]"), accept, accept, -1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected configuration panic")
				}
			}()
			create()
		}()
	}
}
