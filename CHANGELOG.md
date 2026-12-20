# Changelog

## v0.1.0-alpha.1 (unreleased)

First planned Shinsekai OSC alpha, derived from OSC52PTY.

- Extracted independent Go packages for streaming delimiter matching and
  OSC 52 write decoding.
- Added capture limits, whole-frame overflow discard, explicit finalization
  and seven-bit ST alongside BEL.
- Added primary-selection handling for compatible utilities. The CLI still
  automatically executes supported validated writes.
- Unsupported selectors, duplicate targets, queries, missing separators and
  noncanonical base64 now fail validation. Some previously fell back to the
  regular clipboard. Empty selectors still target the regular clipboard.
- Added offline examples and regression coverage for fragmentation, malformed
  input and simulated clipboard operations.
- Adopted `shinsekai-osc` as the primary executable. Build with
  `go build -o osc52pty .` for the previous filename.
- Moved terminal handling to x/term. The module now requires Go 1.25.0.
  Replaced Testify with standard-library checks.
- Stopped window resize notifications and joined the resize worker before
  closing terminal descriptors to prevent a shutdown panic and data race.

The upstream version sequence is separate. No release tag has been created.
