# Shinsekai OSC alpha release review

Candidate v0.1.0-alpha.1 · 20 December 2026 · source preparation only

## Identity migration checklist

The proposed repository slug is `shinsekai-osc`. Confirm its owner and
complete module path before changing imports. The current module path is
inherited and a remote installation from it will resolve to upstream.

- Update `go.mod` and all self-imports in `oscexecutor.go`,
  `oscexecutor_boundaries_linux_test.go`, `oscexecutor_protocol_test.go`,
  `oscexecutor_terminators_test.go`, `osc52/decode_test.go`,
  `parser/example_test.go` and `examples/stream_test.go`.
- Replace temporary import and local require/replace guidance in `README.md`.
  Confirm the desired CLI filename. The default installation name follows
  the final module's last path element. Review explicit build outputs,
  usage examples and `.gitignore`. Make targets use relative package paths.
  The legacy test temp-file prefix in `internal/clipboard/commands_test.go`
  is not an import. Keep historical links in `NOTICE.md`.
- Search tracked files again for `github.com/regulad/osc52pty` and
  `osc52pty`. Rebuild consumers in a separate module with the confirmed
  path, then verify actual installation after publication is authorized.
  Never ship a local replace directive. Keep prior commits unchanged.
- Confirm a private vulnerability reporting channel and whether the
  release is source-only. Review inherited author and committer metadata
  before publishing history.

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

## Local verification record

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
