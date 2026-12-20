# Shinsekai OSC alpha release review

Candidate v0.1.0-alpha.1 · 20 December 2026 · source preparation only

## Publication identity

Shinsekai Tech approved `github.com/shinsekai-tech/shinsekai-osc` for
v0.1.0-alpha.1. The intended URL is
`https://github.com/shinsekai-tech/shinsekai-osc`. The repository has yet
to be created. Local module replacements do not establish remote retrieval.

The primary executable is `shinsekai-osc`. Existing scripts can use
`go build -o osc52pty .`. No alias is installed. The [MIT license](LICENSE)
and upstream history are preserved. See [attribution and notices](NOTICE.md).

## Verified dependency graph

The 7A baseline at `352d9ab` selected eleven third-party modules. This
candidate selects three, a reduction of eight (72.7%). The public parser
and decoder use only the standard library. The test suite requires no
additional third-party modules.

| Module | Selected version | Purpose | License |
|---|---|---|---|
| github.com/creack/pty | v1.1.11 | PTY creation and sizing | MIT |
| golang.org/x/term | v0.43.0 | Terminal mode and restoration | BSD-3-Clause |
| golang.org/x/sys | v0.44.0 | Indirect Unix interfaces via x/term | BSD-3-Clause |

Testify v1.6.1 and its go-spew, go-difflib, objx, yaml.v3 and check.v1
dependencies left the graph. The deprecated x/crypto/ssh/terminal import
was replaced by x/term. The old x/crypto, x/net and x/text modules are
gone. x/sys moved from the 2019 revision to the version required by x/term.
The module minimum moved from 1.17 to 1.25.0 for all consumers, including
library users. Only Go 1.27.5 on Linux AMD64 was tested.

The approved modules were verified through the Go checksum database.
An offline tidy check produced no diff and module verification passed.
No check.v1 source download was needed. License texts were checked against
the selected source archives. The tools below were isolated from this graph.

## Security review

[govulncheck v1.11.0](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
was installed via the official module proxy and checksum database. Both
revisions used the same [Go vulnerability database](https://vuln.go.dev/)
snapshot modified 2026-12-16. The figures below describe the scanner's
results for the selected target, not a census of all advisories.

| Scan | Baseline | Candidate |
|---|---:|---:|
| Module scan | 28 (26 x/crypto, 2 x/sys) | 0 |
| Reachable symbols, application | 0 | 0 |
| Reachable symbols, including tests | 0 | 0 |

Baseline source scans identified one imported-package advisory
([GO-2022-0493](https://pkg.go.dev/vuln/GO-2022-0493)) and 27 additional
module findings without a reported reachable call. The candidate scans
reported no findings. The earlier manual review also flagged a test-only
YAML advisory. That module is no longer selected. These results do not
establish safety on other platforms or against newly reported issues.

[Gitleaks v8.30.1](https://github.com/gitleaks/gitleaks/releases/tag/v8.30.1)
was checked against the official SHA-256 list and GitHub asset digest.
Redacted scans covered all reachable Git refs and a clean source export.
No findings were reported in the reviewed source. Reports stay private.
Pattern-based scans can miss sensitive data. Contributor identities and
the inherited co-author trailer remain in history for owner review.

## Regression record

All 175 original checks passed after each dependency change. Seven Linux
PTY checks bring the total to 182, including subtests. Both the normal
and race-enabled suites passed. Disposable PTYs exercised raw-mode entry,
restoration after exits 0 and 17 and a SIGTERM-terminated child, initial
sizing, SIGWINCH propagation and delivery after shutdown. Early failures
covered a missing executable and nonterminal input. The fixtures exposed
a stale signal subscription and a race with descriptor closure. Cleanup
now unregisters the signal and waits for the resize worker before restoring
stdin and closing the PTY.

All 1,014 parser traces matched. BEL and seven-bit ST, mocked clipboard
and primary writes, execution rejection, independent consumers and all
three README snippets passed. Both terminators retained a peak 1 MiB
capture capacity and 32 KiB ordinary capacity in the fixtures. Discard
retained zero capture bytes and measured zero allocations per 64 KiB feed.
No live clipboard or non-Linux terminal was tested.

## Publication gate

Review the exact final commit and historical identities with the owner.
Refresh vulnerability checks if the database or release target changes.
The open-source contact mailbox is unverified. Confirm GitHub private
reporting availability, enablement and submission after repository creation.
Repository creation, pushing, tagging and release publication each remain
subject to explicit authorization.
