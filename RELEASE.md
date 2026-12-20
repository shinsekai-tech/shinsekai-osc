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
| github.com/stretchr/objx | v0.1.0 | Testify graph only | Source unavailable locally |
| golang.org/x/net | v0.0.0-20190620200207-3b0461eec859 | Graph only, retained prior version to prevent downgrade | Source unavailable locally |
| golang.org/x/text | v0.3.0 | x/net graph only | Source unavailable locally |
| gopkg.in/check.v1 | v0.0.0-20161208181325-20d25e280405 | YAML dependency tests only | Source unavailable locally |

The license column records what was inspected in cached source archives.
Review the [CLI notices](NOTICE.md) again for the exact target and toolchain
before distributing binaries. No third-party module sources are vendored.

## Outstanding review

These are old pins. Current advisory coverage and upstream maintenance
status remain unverified. No local govulncheck or OSV scanner was found.
Module cache verification checks integrity and cannot establish security.
Review both standard library and module advisories against the exact
versions. Distinguish affected modules from imported packages and reachable
symbols. Include test dependencies in the review. Do not infer safety from
a passing race run. Obtain approval before upgrading dependencies.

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
screen is not an exhaustive secret audit. No current online advisory
assessment was completed during the offline checks.
