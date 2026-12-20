package main

import (
	"log"

	"github.com/shinsekai-tech/shinsekai-osc/internal/clipboard"
	"github.com/shinsekai-tech/shinsekai-osc/osc52"
	"github.com/shinsekai-tech/shinsekai-osc/parser"
)

type oscExecutor struct {
	inputDataSender dataSender
	parser          *parser.Parser
	backend         clipboard.Clipboard
}

var _ shellInterceptor = (*oscExecutor)(nil)

func (oe *oscExecutor) Init(inputDataSender, outputDataSender dataSender) *oscExecutor {
	oe.inputDataSender = inputDataSender
	oe.backend = clipboard.System{}
	oe.parser = parser.NewWithEndByte(escapeSequenceBegin, escapeSequenceST, 0x07,
		oe.handleDataToCopy, outputDataSender, osc52.MaxCapture)
	return oe
}

func (oe *oscExecutor) HandleInputData(data []byte) bool {
	return oe.inputDataSender(data)
}

func (oe *oscExecutor) HandleOutputData(data []byte) bool {
	before := oe.parser.Oversized()
	ok := oe.parser.FeedData(data)
	if dropped := oe.parser.Oversized() - before; dropped > 0 {
		log.Printf("discarded %d oversized clipboard request(s)", dropped)
	}
	return ok
}

func (oe *oscExecutor) FinishOutput() {
	if err := oe.parser.Finish(); err != nil && err != parser.ErrRejected {
		log.Printf("terminal output: %v", err)
	}
}

func (oe *oscExecutor) handleDataToCopy(data []byte) bool {
	request, err := osc52.Decode(data)
	if err != nil {
		log.Printf("discarded clipboard request: %v", err)
		return true
	}
	// This CLI chooses automatic writes to these two destinations. Decoding
	// alone grants no authority, and future operations require explicit opt-in.
	switch request.Selection {
	case osc52.Clipboard, osc52.Primary:
		if err := oe.backend.Set(string(request.Selection), request.Data); err != nil {
			log.Printf("clipboard write failed: %v", err)
		}
	}
	return true
}

var (
	escapeSequenceBegin = []byte("\x1b]52;")
	escapeSequenceST    = []byte("\x1b\\")
)
