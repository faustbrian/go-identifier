# Security policy

Report suspected vulnerabilities through the repository's enabled
[private vulnerability-reporting form](https://github.com/faustbrian/go-identifier/security/advisories/new).
Do not include live identifiers, credentials, customer data, or exploit traffic
in a public issue.

The latest released v3 minor version receives security fixes. v2.2.x receives
security fixes only on request, through a release branch cut from v2.2.0. The `main`
branch contains unreleased development and is not a substitute for a supported
release. A report should include the affected family, input or generator
configuration, impact, reproduction, and whether entropy, clocks, persistence,
or concurrency is involved.

The repository's versioned [threat model](docs/threat-model.md) defines the
assets, trust boundaries, controls, and accepted risks used to assess reports.
