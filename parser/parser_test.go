package parser

import (
	"fmt"
	"testing"
)

func TestParser(t *testing.T) {
	type FeedDataCall struct {
		Data         string
		OK           bool
		CapturedData string
		IgnoredData  string
	}
	for _, tt := range []struct {
		CaptureBegin  string
		CaptureEnd    string
		FeedDataCalls []FeedDataCall
	}{
		{
			CaptureBegin: "<<<",
			CaptureEnd:   ">>>",
			FeedDataCalls: []FeedDataCall{
				{
					Data:         "aaa<<<\x00123>>>ccc",
					CapturedData: "",
					IgnoredData:  "aaa",
					OK:           false,
				},
			},
		},
		{
			CaptureBegin: "<<<",
			CaptureEnd:   ">>>",
			FeedDataCalls: []FeedDataCall{
				{
					Data:         "aaa<<<123>>>ccc\000",
					CapturedData: "123",
					IgnoredData:  "aaa",
					OK:           false,
				},
			},
		},
		{
			CaptureBegin: "<++",
			CaptureEnd:   "++>",
			FeedDataCalls: []FeedDataCall{
				{
					Data:         "xxx<++HAHA++>yy<++YOYO++>z",
					CapturedData: "HAHAYOYO",
					IgnoredData:  "xxxyyz",
					OK:           true,
				},
			},
		},
		{
			CaptureBegin: "<--",
			CaptureEnd:   "-->",
			FeedDataCalls: []FeedDataCall{
				{
					Data:         "aaa",
					IgnoredData:  "aaa",
					CapturedData: "",
					OK:           true,
				},
				{
					Data:         "<-",
					IgnoredData:  "aaa",
					CapturedData: "",
					OK:           true,
				},
				{
					Data:         "-hello<--world-",
					IgnoredData:  "aaa",
					CapturedData: "",
					OK:           true,
				},
				{
					Data:         "->bbb",
					CapturedData: "hello<--world",
					IgnoredData:  "aaabbb",
					OK:           true,
				},
			},
		},
	} {
		t.Run(tt.CaptureBegin+"..."+tt.CaptureEnd, func(t *testing.T) {
			var capturedData []byte
			capturedDataHandler := func(data []byte) bool {
				for i := range data {
					if data[i] == '\x00' {
						return false
					}
				}
				capturedData = append(capturedData, data...)
				return true
			}
			var ignoredData []byte
			ignoredDataHandler := func(data []byte) bool {
				for i := range data {
					if data[i] == '\x00' {
						return false
					}
				}
				ignoredData = append(ignoredData, data...)
				return true
			}
			p := New([]byte(tt.CaptureBegin), []byte(tt.CaptureEnd), capturedDataHandler, ignoredDataHandler)
			for _, fdc := range tt.FeedDataCalls {
				ok := p.FeedData([]byte(fdc.Data))
				if got, want := ok, fdc.OK; got != want {
					t.Errorf("got %#v, want %#v", got, want)
				}
				if got, want := string(capturedData), fdc.CapturedData; got != want {
					t.Errorf("got %#v, want %#v", got, want)
				}
				if got, want := string(ignoredData), fdc.IgnoredData; got != want {
					t.Errorf("got %#v, want %#v", got, want)
				}
			}
		})
	}
}

func TestPattern(t *testing.T) {
	type FindStopCall struct {
		Data        string
		SkippedData string
		I           int
		OK          bool
	}
	for _, tt := range []struct {
		Pattern       string
		FindStopCalls []FindStopCall
	}{
		{
			Pattern: "1212A1212B",
			FindStopCalls: []FindStopCall{
				{
					Data:        "1212",
					I:           0,
					OK:          false,
					SkippedData: "",
				},
				{
					Data:        "12A",
					I:           0,
					OK:          false,
					SkippedData: "12",
				},
				{
					Data:        "121",
					I:           0,
					OK:          false,
					SkippedData: "12",
				},
				{
					Data:        "2A",
					I:           0,
					OK:          false,
					SkippedData: "121212A",
				},
				{
					Data:        "1212B",
					I:           5,
					OK:          true,
					SkippedData: "121212A",
				},
			},
		},
		{
			Pattern: "123123abc",
			FindStopCalls: []FindStopCall{
				{
					Data:        "bbb---",
					I:           0,
					OK:          false,
					SkippedData: "bbb---",
				},
				{
					Data:        "123",
					I:           0,
					OK:          false,
					SkippedData: "bbb---",
				},
				{
					Data:        "123",
					I:           0,
					OK:          false,
					SkippedData: "bbb---",
				},
				{
					Data:        "abc",
					I:           3,
					OK:          true,
					SkippedData: "bbb---",
				},
				{
					Data:        "+++eee",
					I:           0,
					OK:          false,
					SkippedData: "bbb---+++eee",
				},
				{
					Data:        "123",
					I:           0,
					OK:          false,
					SkippedData: "bbb---+++eee",
				},
				{
					Data:        "123",
					I:           0,
					OK:          false,
					SkippedData: "bbb---+++eee",
				},
				{
					Data:        "123",
					I:           0,
					OK:          false,
					SkippedData: "bbb---+++eee123",
				},
				{
					Data:        "ab",
					I:           0,
					OK:          false,
					SkippedData: "bbb---+++eee123",
				},
				{
					Data:        "c",
					I:           1,
					OK:          true,
					SkippedData: "bbb---+++eee123",
				},
				{
					Data:        "de",
					I:           0,
					OK:          false,
					SkippedData: "bbb---+++eee123de",
				},
			},
		},
	} {
		t.Run(tt.Pattern, func(t *testing.T) {
			p := new(pattern).Init([]byte(tt.Pattern))
			var skippedData []byte
			for _, fsc := range tt.FindStopCalls {
				i, ok := p.FindStop([]byte(fsc.Data), func(b []byte) bool { skippedData = append(skippedData, b...); return true })
				if got, want := i, fsc.I; got != want {
					t.Errorf("got %#v, want %#v", got, want)
				}
				if got, want := ok, fsc.OK; got != want {
					t.Errorf("got %#v, want %#v", got, want)
				}
				if got, want := string(skippedData), fsc.SkippedData; got != want {
					t.Errorf("got %#v, want %#v", got, want)
				}
			}
		})
	}
}

func TestParserEveryChunkBoundary(t *testing.T) {
	input := []byte("before<<<payload>>>after")

	for split := 0; split <= len(input); split++ {
		t.Run(fmt.Sprintf("split_%d", split), func(t *testing.T) {
			var captured, ignored []byte

			p := New(
				[]byte("<<<"),
				[]byte(">>>"),
				func(data []byte) bool {
					captured = append(captured, data...)
					return true
				},
				func(data []byte) bool {
					ignored = append(ignored, data...)
					return true
				},
			)

			if !p.FeedData(input[:split]) {
				t.Fatal("first FeedData rejected")
			}
			if !p.FeedData(input[split:]) {
				t.Fatal("second FeedData rejected")
			}

			if string(captured) != "payload" {
				t.Errorf("captured %q, want %q", captured, "payload")
			}
			if string(ignored) != "beforeafter" {
				t.Errorf("ignored %q, want %q", ignored, "beforeafter")
			}
		})
	}
}

func TestParserByteAtATime(t *testing.T) {
	input := []byte("left<<<binary\x00payload>>>right")

	var captured, ignored []byte

	p := New(
		[]byte("<<<"),
		[]byte(">>>"),
		func(data []byte) bool {
			captured = append(captured, data...)
			return true
		},
		func(data []byte) bool {
			ignored = append(ignored, data...)
			return true
		},
	)

	for _, b := range input {
		if !p.FeedData([]byte{b}) {
			t.Fatal("FeedData rejected byte")
		}
	}

	if string(captured) != "binary\x00payload" {
		t.Errorf("captured %q", captured)
	}
	if string(ignored) != "leftright" {
		t.Errorf("ignored %q", ignored)
	}
}

func TestParserAdjacentCaptures(t *testing.T) {
	var captured, ignored []byte

	p := New(
		[]byte("<"),
		[]byte(">"),
		func(data []byte) bool {
			captured = append(captured, data...)
			return true
		},
		func(data []byte) bool {
			ignored = append(ignored, data...)
			return true
		},
	)

	if !p.FeedData([]byte("<first><second>")) {
		t.Fatal("FeedData rejected")
	}

	if string(captured) != "firstsecond" {
		t.Errorf("captured %q", captured)
	}
	if len(ignored) != 0 {
		t.Errorf("unexpected ignored data %q", ignored)
	}
}

func TestParserHandlerRejection(t *testing.T) {
	t.Run("captured handler", func(t *testing.T) {
		var ignored []byte

		p := New(
			[]byte("["),
			[]byte("]"),
			func([]byte) bool {
				return false
			},
			func(data []byte) bool {
				ignored = append(ignored, data...)
				return true
			},
		)

		if p.FeedData([]byte("outside[payload]")) {
			t.Fatal("expected captured handler rejection")
		}

		if string(ignored) != "outside" {
			t.Errorf("ignored %q", ignored)
		}
	})

	t.Run("ignored handler", func(t *testing.T) {
		p := New(
			[]byte("["),
			[]byte("]"),
			func([]byte) bool {
				t.Fatal("captured handler should not run")
				return true
			},
			func([]byte) bool {
				return false
			},
		)

		if p.FeedData([]byte("outside[payload]")) {
			t.Fatal("expected ignored handler rejection")
		}
	})
}

func TestParserOverlappingPatterns(t *testing.T) {
	input := []byte("prefix-aababPAYXYXYX-suffix")

	expectedCaptured := "PAY"
	expectedIgnored := "prefix-aYX-suffix"

	for chunkSize := 1; chunkSize <= len(input); chunkSize++ {
		t.Run(fmt.Sprintf("chunk_%d", chunkSize), func(t *testing.T) {
			var captured, ignored []byte

			p := New(
				[]byte("abab"),
				[]byte("XYX"),
				func(data []byte) bool {
					captured = append(captured, data...)
					return true
				},
				func(data []byte) bool {
					ignored = append(ignored, data...)
					return true
				},
			)

			for offset := 0; offset < len(input); offset += chunkSize {
				end := offset + chunkSize
				if end > len(input) {
					end = len(input)
				}

				if !p.FeedData(input[offset:end]) {
					t.Fatal("FeedData rejected")
				}
			}

			if string(captured) != expectedCaptured {
				t.Errorf("captured %q, want %q", captured, expectedCaptured)
			}

			if string(ignored) != expectedIgnored {
				t.Errorf("ignored %q, want %q", ignored, expectedIgnored)
			}
		})
	}
}
