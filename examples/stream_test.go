// These examples use only in-memory fixtures. Run with go test -v ./examples.
package examples_test

import (
	"fmt"

	"github.com/shinsekai-tech/shinsekai-osc/osc52"
	"github.com/shinsekai-tech/shinsekai-osc/parser"
)

func Example_stream() {
	p := parser.NewWithLimit([]byte("["), []byte("]"),
		func(b []byte) bool { fmt.Printf("capture %q\n", b); return true },
		func(b []byte) bool { fmt.Printf("ordinary %q\n", b); return true }, 8)
	if !p.FeedData([]byte("left[ab")) || !p.FeedData([]byte("c]right")) {
		fmt.Println(p.Finish())
		return
	}
	if err := p.Finish(); err != nil {
		fmt.Println(err)
	}
	// Output:
	// ordinary "left"
	// capture "abc"
	// ordinary "right"
}

func Example_decode() {
	r, err := osc52.Decode([]byte("p;SGk="))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%s %q\n", r.Selection, r.Data)
	// Output:
	// p "Hi"
}

func Example_decide() {
	// Simulate a consumer that accepts primary writes only for a trusted
	// input stream. No clipboard calls are made.
	captured := func(b []byte) bool {
		r, err := osc52.Decode(b)
		if err != nil {
			fmt.Println("invalid or unsupported")
			return true
		}
		if r.Selection != osc52.Primary {
			fmt.Println("declined")
			return true
		}
		fmt.Printf("accepted %q\n", r.Data)
		return true
	}
	p := parser.NewWithEndByte([]byte("\x1b]52;"), []byte("\x1b\\"), 0x07, captured,
		func(b []byte) bool { fmt.Printf("ordinary %q\n", b); return true }, osc52.MaxCapture)
	for _, chunk := range []string{"text\x1b]5", "2;c;QQ==\x07\x1b]52;p;", "Qg==\x1b", "\\\x1b]52;c;?\x07"} {
		if !p.FeedData([]byte(chunk)) {
			break
		}
	}
	if err := p.Finish(); err != nil {
		fmt.Println(err)
	}
	if n := p.Oversized(); n != 0 {
		fmt.Println("oversized", n)
	}
	// Output:
	// ordinary "text"
	// declined
	// accepted "B"
	// invalid or unsupported
}

func Example_finish() {
	accept := func([]byte) bool { return true }
	p := parser.New([]byte("["), []byte("]"), accept, accept)
	p.FeedData([]byte("[unfinished"))
	fmt.Println(p.Finish() == parser.ErrIncomplete)
	// Output: true
}
