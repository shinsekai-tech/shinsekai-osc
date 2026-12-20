# Shinsekai OSC alpha release review

Candidate v0.1.0-alpha.1 · 20 December 2026 · source preparation only

## Publication identity

Shinsekai Tech approved `github.com/shinsekai-tech/shinsekai-osc` for
v0.1.0-alpha.1. The intended URL is
`https://github.com/shinsekai-tech/shinsekai-osc`. The repository has yet
to be created. Local module replacements do not establish remote retrieval.

The module declaration, imports in seven Go files (including tests and
examples) and README now use the approved path. Historical OSC52PTY links
in NOTICE.md and the legacy temporary test filename remain intentional.
The module contains no local replace directive.

Go names the default binary `shinsekai-osc`. Preserve existing scripts
with `go build -o osc52pty .`. Confirm the distribution filename and any
alias requirements with the owner. No wrapper or alias is installed.
Before publication, review inherited Git attribution and confirm private
reporting availability after repository creation.

## Toolchain and automation

The source uses no required generics. CLI code uses error wrapping and
process exit codes. Tests call os.ReadFile and os.WriteFile (Go 1.16)
and testing.T.Setenv (Go 1.17). The latter is present in the installed
Go 1.17 API manifest. Phase 4 removed the former bytes.CutPrefix usage.
The largest explicit Go requirement among selected dependencies is 1.13.
The inferred project minimum including tests is 1.17. Only Linux AMD64
Go 1.27.5 was exercised. A go directive alone cannot establish compatibility.

The root Makefile runs local vet and coverage tests. The old Travis job
targeted 1.14 and ran an unverified downloaded shell script. That job,
the upstream automatic commit/tag configuration and the obsolete golint
target were removed. The removed graph entries were x/lint, x/tools,
x/mod, x/sync and x/xerrors. No remaining version changed. No publishing
automation is enabled.

## Dependency inventory

The parser and decoder import only standard packages. Linux CLI package
usage and tests were checked with go list -deps and go list -test -deps.
The full selected graph below includes metadata-only edges.

| Module | Selected version | Role | License review |
|---|---|---|---|
| github.com/creack/pty | v1.1.11 | CLI PTY creation and resize | MIT |
| golang.org/x/crypto | v0.0.0-20200820211705-5c72a883971a | CLI ssh/terminal raw mode | BSD-3-Clause |
| golang.org/x/sys | v0.0.0-20190412213103-97732733099d | CLI indirect unix syscalls | BSD-3-Clause |
| github.com/stretchr/testify | v1.6.1 | Test assertions | MIT |
| github.com/davecgh/go-spew | v1.1.0 | Indirect assertion diagnostics | ISC |
| github.com/pmezard/go-difflib | v1.0.0 | Indirect assertion diffs | BSD-3-Clause |
| gopkg.in/yaml.v3 | v3.0.0-20200313102051-9f266ea9e77c | Indirect assertion YAML support | MIT and Apache-2.0 notices |
| github.com/stretchr/objx | v0.1.0 | Testify graph only | MIT (pkg.go.dev metadata) |
| golang.org/x/net | v0.0.0-20190620200207-3b0461eec859 | Graph only, retained prior version to prevent downgrade | Source unavailable locally |
| golang.org/x/text | v0.3.0 | x/net graph only | BSD-3-Clause (pkg.go.dev metadata) |
| gopkg.in/check.v1 | v0.0.0-20161208181325-20d25e280405 | YAML dependency tests only | Source unavailable locally |

License findings use cached sources unless indicated. Exact-version license
metadata for x/net and check.v1 could not be verified. Neither is linked.
Review the [CLI notices](NOTICE.md) again for the exact target and toolchain
before distributing binaries. No third-party module sources are vendored.

## Advisory and maintenance review

The [Go vulnerability database](https://vuln.go.dev/) snapshot was last
modified 2026-12-16. Local comparison excluded withdrawn entries, checked
Go semver ranges (including the open lower bound 0) and compared affected
import paths with the Linux AMD64 build and test graphs. This was a manual
review without govulncheck or an OSV scanner. Module matches are not
evidence of a reachable vulnerable call.

| Module | Matching advisory IDs by count | Scope |
|---|---:|---|
| x/crypto | 26 | None list the imported ssh/terminal package |
| x/sys | 2 | One unix symbol and one Windows-only symbol |
| yaml.v3 | 1 | Test dependency only |
| x/net | 32 | Graph only |
| x/text | 5 | Graph only |

The other six selected third-party modules and Go 1.27.5 standard library
and toolchain had no matching records in this snapshot. Counts are per
module and may overlap. The database and review can miss issues.

- [GO-2022-0493](https://pkg.go.dev/vuln/GO-2022-0493) covers incorrect
  permission reporting by x/sys/unix.Faccessat. The CLI imports unix.
- [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024) covers
  x/sys/windows.NewNTUnicodeString outside this build target.
- [GO-2022-0603](https://pkg.go.dev/vuln/GO-2022-0603) concerns a panic
  in yaml.v3.Unmarshal. Testify references it for YAML assertions.

Linux AMD64 builds of the CLI, root tests and clipboard tests with
inlining disabled were checked with go tool nm. Neither affected unix nor
YAML symbol was present. The CLI linked unix, and no YAML symbols appeared
in those builds. This evidence is target-specific. It does not replace a
call-graph scan or establish safety on other targets. The pinned versions
remain unchanged. Decide on remediation or explicit risk acceptance before
publication and refresh the advisory review for the final tree.

Read-only [Go module proxy](https://proxy.golang.org/) metadata on
2026-12-20 returned newer versions for ten of eleven modules. Latest
reported versions were pty v1.1.24, x/crypto v0.62.0, x/sys v0.51.0,
testify v1.12.1, go-spew v1.1.1, yaml.v3 v3.0.1, objx v0.9.0,
x/net v0.65.0, x/text v0.45.0 and check.v1
v1.0.0-20201130134442-10cb98267c6c. Go-difflib matched v1.0.0.
The proxy reported 2026 releases for x/crypto, x/sys, x/net, x/text,
testify and objx. Remaining latest releases date from 2016–2024. Release
recency does not guarantee ongoing support or compatibility. No upgrades
were applied.

## Outstanding review

Offline go mod tidy could not read the uncached gopkg.in/check.v1 source
needed by the YAML dependency's own tests. The selected graph and application
tests resolve offline. Review tidy output with a complete cache, preserving
the reviewed versions. Confirm a supported toolchain matrix before claiming
wider compatibility.

## Release gate

Run clean-checkout build, tests including race, examples, formatting, vet,
module verification and whitespace checks after migration. Check the
publication tree and reachable history for credentials, personal metadata
and unintended artifacts. Review release notes and notices. Obtain explicit
authorization for repository creation, pushing, tagging and publishing.
This checklist does not authorize those actions.

## Phase 6 verification record

On Linux AMD64 with Go 1.27.5, CGO enabled and GCC, the 171 existing
checks and four executable examples passed in the normal and race suites.
The earlier runtime/race resolution failure did not recur with isolated
build storage. Its original cause was not established. The tests use fake
utilities and recording callbacks. They do not certify live desktops.

The isolated source checkout passed all 175 checks, module verification,
vet and the Linux CLI build. A separate consumer reproduced all 1,014
previous parser traces and the three README samples. BEL and seven-bit ST
tests retained a 1 MiB peak capture capacity and 32 KiB ordinary capacity,
zero retained capture bytes during discard and zero measured steady
allocations per 64 KiB discard feed. These are fixture measurements.

A local pattern screen of the candidate and 28 inherited commits found
no matching credentials or private infrastructure indicators. Historical
commit identities and a co-author trailer remain visible. This limited
screen is not an exhaustive secret audit. The advisory review above followed
the offline checks. Only public module and advisory metadata were requested.

## Phase 7A proposal for owner review

No dependency or tool change has been applied. The module path changed
without changing go.sum or any selected third-party version. The Phase 6
inventory above remains the baseline. The following steps need approval.

### Remediation sequence

1. Remove testify v1.6.1 from the two test files that use it, shell_test.go
   and internal/clipboard/commands_test.go. Replace the eleven NoError and
   Equal checks with standard testing failures, direct scalar comparisons
   and reflect.DeepEqual for command slices. Preserve nil versus empty,
   failure short-circuiting, PTY output and the existing fixtures. Expect
   go-spew, go-difflib, objx, yaml.v3 and check.v1 to leave the graph.
   This removes the test-only YAML advisory path without upgrading an
   assertion framework. No expected compiler floor or runtime change.
2. With separate approval for Go 1.25.0 as the module floor, replace
   x/crypto/ssh/terminal (x/crypto v0.0.0-20200820211705-5c72a883971a)
   with x/term v0.43.0. The [deprecated API](https://pkg.go.dev/golang.org/x/crypto/ssh/terminal)
   moved to [x/term](https://pkg.go.dev/golang.org/x/term). Only MakeRaw
   and Restore are used. Keep the saved State paired with the same file
   descriptor. Test restoration after normal exit, early errors and signals
   in a disposable PTY, plus input echo, resizing and child exit status.
   Check terminal behavior on each additional target before claiming support.
3. The [x/term manifest](https://raw.githubusercontent.com/golang/term/v0.43.0/go.mod)
   selects [x/sys v0.44.0](https://raw.githubusercontent.com/golang/sys/v0.44.0/go.mod)
   in place of v0.0.0-20190412213103-97732733099d. Both declare Go 1.25.0.
   This pair meets the later of the two x/sys fix thresholds reviewed above.
   No x/term entry appeared in the Phase 6 database snapshot. Refresh the
   scan before accepting the pins. Remove the explicit graph-only x/net
   pin when removing x/crypto. Expect x/net and x/text to leave the graph.
   Verify the final graph, updated BSD-3-Clause notices and toolchain terms.
   The new Go floor would also affect consumers importing only the libraries.
   Keeping 1.17 requires a separate compatibility decision. Do not mask the
   new requirements by lowering the directive.
4. Keep creack/pty v1.1.11 for the minimum remediation. It is the only
   provider of PTY creation and window-size propagation. No applicable
   record appeared in the reviewed snapshot. If the owner wants a separate
   maintenance update, evaluate [v1.1.24](https://pkg.go.dev/github.com/creack/pty)
   (MIT, Go 1.18, no further module requirements). Start and InheritSize
   remain available. Retest device opening, controlling terminal ownership,
   resizing and shutdown on each supported platform. Avoid coupling this
   behavioral risk to the terminal package migration.

Expected minimal graph after steps 1–3 is pty, x/term and x/sys.
This is inferred from manifests, not a tested build. No new compiler is
needed for a trial on the current Go 1.27.5 host. Confirm the declared
floor on a separate approved toolchain before claiming support.

### Proposed verification tools

Use an isolated temporary directory with private binary and cache paths
outside tracked files. Disable telemetry and automatic toolchain switching.
Require explicit approval before retrieving binaries, tools or modules.

- [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
  from golang.org/x/vuln/cmd/govulncheck@v1.11.0 via proxy.golang.org
  with checksum verification. The tool module declares Go 1.26.0. Use a
  separate tool cache and the public Go vulnerability database. Run
  source scans with and without tests, examine reachable call paths and
  compare before and after remediation. Do not add the tool to go.mod.
- [Gitleaks v8.30.1](https://github.com/gitleaks/gitleaks/releases/tag/v8.30.1)
  Linux x64 archive gitleaks_8.30.1_linux_x64.tar.gz and its release
  checksums file. Verify SHA-256 before extraction. Scan all reachable Git
  refs and a clean exported tree separately with redaction, keeping reports
  private. Review findings before any history or publication decision.
- For a baseline tidy check, the missing source is
  gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405, already pinned
  through YAML. With approval, fetch only that revision into an isolated
  cache, validate its checksum and run go mod tidy -diff. If test dependency
  removal is approved first, recheck whether this download is still needed.
  Review any resolution changes before applying them.

Recheck all 175 tests, race, external consumers, clean builds and licenses
after approved changes. Approval for tools or dependencies does not
authorize publication.
