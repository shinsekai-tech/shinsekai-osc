package parser

import (
	"bytes"
	"reflect"
	"strconv"
	"testing"
)

func TestAlternativeEndSplits(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		alternate byte
		input     string
		want      []string
		ordinary  string
		drops     uint64
		result    error
	}{
		{"mixed", "XY", '!', "a[abcXY[abc![XY[!b", []string{"abc", "abc", "", ""}, "ab", 0, nil},
		{"overflow", "XY", '!', "[abcdXY[x![abcd![yXY", []string{"x", "y"}, "", 2, nil},
		{"pending-overflow", "XY", '!', "[abcX![zXY", []string{"z"}, "", 1, nil},
		{"failed-prefix", "XY", '!', "[XzXY[XXY[X!", []string{"Xz", "X", "X"}, "", 0, nil},
		{"self-overlap", "aab", '!', "[aaaab[a!", []string{"aa", "a"}, "", 0, nil},
		{"same-finish", "abc", 'c', "[xabc[yac", []string{"x", "ya"}, "", 0, nil},
		{"early-finish", "abc", 'b', "[xabc", []string{"xa"}, "c", 0, nil},
		{"zero-byte", "xy", 0, "[\x00[a\x00", []string{"", "a"}, "", 0, nil},
		{"partial", "XY", '!', "out[abcX", nil, "out", 0, ErrIncomplete},
		{"discard-partial", "XY", '!', "[abcdX", nil, "", 1, ErrIncomplete},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.input)
			for split := -1; split <= len(data); split++ {
				var got []string
				var ordinary string
				p := NewWithEndByte([]byte("["), []byte(tc.end), tc.alternate,
					func(b []byte) bool { got = append(got, string(b)); return true },
					func(b []byte) bool { ordinary += string(b); return true }, 3)
				feed := func(b []byte) {
					if !p.FeedData(b) || cap(p.capturedData) > 3 {
						t.Fatalf("split %d feed", split)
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
				if p.Finish() != tc.result || !reflect.DeepEqual(got, tc.want) || ordinary != tc.ordinary || p.Oversized() != tc.drops {
					t.Fatalf("split %d: captures %q output %q drops %d result %v", split, got, ordinary, p.Oversized(), p.result)
				}
			}
		})
	}
}

func TestAlternativeRejection(t *testing.T) {
	for _, s := range []string{"[ok!", "[okXY", "[bad![okXY", "[badXY[ok!"} {
		calls := 0
		p := NewWithEndByte([]byte("["), []byte("XY"), '!', func(b []byte) bool { calls++; return false }, accept, 2)
		if p.FeedData([]byte(s+"[ok!")) || p.Finish() != ErrRejected || p.FeedData(nil) || calls != 1 {
			t.Fatal(s)
		}
	}
}

func TestAlternativeStorage(t *testing.T) {
	for _, end := range []string{"\x07", "\x1b\\"} {
		calls := 0
		p := NewWithEndByte([]byte("["), []byte("\x1b\\"), 7, func(b []byte) bool { calls++; return true }, accept, DefaultMaxCapture)
		feed := func(b []byte) {
			if !p.FeedData(b) {
				t.Fatal("feed")
			}
		}
		block := bytes.Repeat([]byte("a"), 65536)
		feed(block)
		if cap(p.ordinary) != ordinaryLimit {
			t.Fatal("ordinary capacity", cap(p.ordinary))
		}
		single := New([]byte("["), []byte{7}, accept, accept)
		t.Logf("ordinary peak %d, single end table %d bytes", cap(p.ordinary), cap(single.captureEndPattern.kmpNext)*(strconv.IntSize/8))
		feed([]byte("["))
		for i := 0; i < 16; i++ {
			feed(block)
		}
		peak := cap(p.capturedData)
		if peak != DefaultMaxCapture || len(p.capturedData) != peak {
			t.Fatal(peak)
		}
		for _, b := range []byte(end) {
			feed([]byte{b})
		}
		if calls != 1 || p.Oversized() != 0 {
			t.Fatal("exact limit")
		}
		feed([]byte("["))
		for i := 0; i < 16; i++ {
			feed(block)
		}
		feed([]byte("x"))
		if !p.discarding || p.Oversized() != 1 || cap(p.capturedData) != 0 {
			t.Fatal("one-byte overflow")
		}
		malformed := bytes.Repeat([]byte{27}, 65536)
		for i := 0; i < 256; i++ {
			feed(malformed)
			if !p.discarding || cap(p.capturedData) != 0 || len(p.capturedData) != 0 || p.captureEndPattern.matchedPrefixLength != 1 {
				t.Fatal(i)
			}
		}
		allocs := testing.AllocsPerRun(10, func() { feed(malformed) })
		t.Logf("end %q peak %d discard cap %d allocs/64KiB %g table %d bytes", end, peak, cap(p.capturedData), allocs, cap(p.captureEndPattern.kmpNext)*(strconv.IntSize/8))
		feed([]byte(end + "[ok" + end))
		if p.Finish() != nil || p.Oversized() != 1 || calls != 2 {
			t.Fatal("recovery")
		}
	}
}
