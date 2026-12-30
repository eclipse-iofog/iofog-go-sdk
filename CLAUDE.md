# ioFog Go SDK

Go packages for building microservices that run on Eclipse ioFog and Datasance PoT nodes, and for calling the Controller API. Import path: `github.com/eclipse-iofog/iofog-go-sdk/v3`.

## Layout

```
pkg/client/          HTTP and WebSocket client for the Controller REST API v3
pkg/apps/            executors that deploy applications and microservices from YAML (used by potctl and the operator); deepcopy generated
pkg/microservices/   runtime helpers for workloads on a node
pkg/k8s/, pkg/arch/, pkg/util/
docs/                the contract for current behaviour: install, how-to and package reference
```

## Build and test

- Go version: the one in `go.mod`.
- `make test` for unit tests; `make quality` for the full gate (lint, gosec, govulncheck, tests).
- After changing types in `pkg/apps`, run `make gen` and commit the result; `make gen-check` must pass.
- After changing `go.mod` or `go.sum`, run `make sbom` and commit the four SBOM files; CI runs `make sbom-check`.

## Rules

- Branch from `develop`; pull requests target `develop`.
- This is a public API used by potctl, the operator and user code. Keep exported names and behaviour backward compatible within v3; a breaking change needs an explicit decision and a changelog entry under a heading that says so.
- `docs/` is the contract: update the package reference whenever exported behaviour changes.
- User-facing changes get a `CHANGELOG.md` entry, newest version first.

## Security

Report vulnerabilities as described in `SECURITY.md`. Never commit tokens or credentials in examples or tests.
