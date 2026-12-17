# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's docs.
2. Run `go test ./...` or the affected package's narrower tests.
3. Preserve unrelated work and generated/corpus provenance.

## Changes

Keep commits focused and conventional. Update every affected changelog with
the behavior and migration impact. Public API changes require compatibility
evidence and documentation. Specification behavior requires a decision record,
fixture coverage, and interoperability evidence.

New direct dependencies and dependency updates must follow the
[dependency governance policy](AGENTS.md#dependencies-and-supply-chain). Package-local
update bots are forbidden; the root policy owns every module and action update.

Specification-backed changes must follow the
[specification governance contract](AGENTS.md#design), update
the affected entries in the
[specification decision register](docs/specification-decisions.md), and complete
the Specification Decisions section of the pull request template. An unresolved
interpretation or stale source pin is release-blocking; peer behavior cannot
silently select policy.

Mutation testing is optional and local, not a required PR status.
Confirmed behavioral and security defects still require a focused regression
and repair; equivalent/invalid mutants retain reviewed narrow dispositions.

Do not add machine-specific paths, bypass flags, broad mutation exclusions, or
aggregate quality metrics that hide a failing package.

## Verification

Standalone `go test ./...` runs deterministic tests, fuzz seeds and saved corpus
regressions without sibling checkouts. The module declares no required
services or test tags; PostgreSQL codec tests are serverless.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race`, the
glippy lint configured in `.glippy.toml`, govulncheck and gosec. Tool versions
are pinned in `tools/go.mod`, so the Go toolchain is the only prerequisite.
Run one step with `scripts/check.sh test` (or `vet`, `lint`, `vuln`, `gosec`).
`API_BASE=<commit> scripts/check.sh api` fails on incompatible API changes
since that commit; CI runs it against the pull request's base.

CI also runs `scripts/check-provenance.sh`, which verifies module integrity and
the pinned digests of the official corpora, cross-language vectors and
transliteration sources, and a short fuzz smoke for each parser and codec
fuzz target. Select one target for longer local exploration:

```bash
GOMAXPROCS=2 go test -run '^$' -fuzz '^FuzzUUIDParse$' -fuzztime=2s -parallel=1 -timeout=2m .
```

glippy accepts the existing findings recorded in `.glippy-baseline.json`; new
findings fail. Fix a finding, or suppress it inline with
`//glippy:ignore <rule> <reason>`. Regenerate the baseline after fixing
findings with:

```bash
GOWORK=off go tool -modfile=tools/go.mod glippy lint --config=.glippy.toml --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

Parser, shared-generator, API and specification changes retain their relevant
behavioral, race, compatibility and direct-consumer checks. Preserve the pinned
official corpora, cross-language vectors and transliteration provenance; peer
behavior does not silently choose specification policy.

## Selected Assurance

No periodic fuzz or mutation exploration is configured. Fixed-format parser
and codec seeds, official/cross-language fixtures and focused manual exploration
provide proportional input coverage; the existing named race separately checks
shared-generator uniqueness. Repeating parser campaigns would not exercise that
concurrency contract. Select the affected package and target when parser or codec
behavior changes, and retain focused checks for entropy, monotonic state,
conformance, provenance and public-consumer risks.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
