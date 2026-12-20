package parser_test

import (
	"fmt"

	"github.com/shinsekai-tech/shinsekai-osc/parser"
)

// A consumer can distinguish captures from ordinary output without
// decoding the payload or executing clipboard requests.
func ExampleNew() {
	p := parser.New([]byte("\x1b]52;"), []byte("\x07"),
		func(b []byte) bool {
			fmt.Printf("captured %q\n", b)
			return true
		},
		func(b []byte) bool {
			fmt.Printf("ordinary %q\n", b)
			return true
		},
	)
	for _, chunk := range []string{"before\x1b]", "52;c;SGk", "=\x07after"} {
		if !p.FeedData([]byte(chunk)) {
			return
		}
	}
	if err := p.Finish(); err != nil {
		fmt.Println(err)
	}
	// Output:
	// ordinary "before"
	// captured "c;SGk="
	// ordinary "after"
}
