# Contributing to Shinsekai OSC

Start with a local checkout and a branch. Keep changes focused. Include a
small reproducer and tests for the behavior you change. Use synthetic data
and recording callbacks or fake utilities for clipboard tests. Keep framing,
protocol decoding and system execution independently testable.

From the checkout root, format edited Go files with `gofmt`. Run
`go mod verify`, `go test -count=1 ./...`, `go vet ./...`, `go build ./cmd/oscpty`
and `git diff --check`. On a race-enabled host also run `go test -race ./...`.
PTY tests require a usable local pseudo-terminal. `make` runs vet and coverage
tests. Include the Go version, operating system and any skipped checks when
sharing changes.

For general questions about contributing to Shinsekai OSC, contact
[opensource@shinsekai.tech](mailto:opensource@shinsekai.tech).
Read [Security](SECURITY.md) before sharing sensitive reports or sample
terminal output.
