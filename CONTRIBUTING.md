# Contributing to d.universe-go

Thank you for contributing to the official **d. Universe** Go SDK monorepo (`github.com/code-visionary/d.universe-go`).

## Architecture & Guardrails

1. **Zero third-party runtime dependencies:** The root `go.mod` must remain standard-library only (`go 1.23+`) across `core/`, `webhooks/`, and `api/`. Dev-only codegen tools live in their own isolated Go module (`tools/gen/go.mod`).
2. **Library-only repository:** This repository provides reusable Go libraries (`core`, `webhooks`, `api`). The official `duniverse` CLI lives exclusively in Rust (`code-visionary/d.universe-rs`).
3. **Contract-driven codegen:** Do not hand-edit `api/types_gen.go` or `webhooks/events_gen.go`. Update the contract artifacts in `spec/` and run `make generate`.

## Development Commands

Nix users can load the pinned Go, GNU Make, and `golangci-lint` toolchain with `nix develop`
(or enable automatic loading via `echo "use flake" > .envrc && direnv allow`).

```bash
make check-zero-deps  # Verify root go.mod has zero external dependencies
make generate         # Regenerate api/types_gen.go and webhooks/events_gen.go
make test             # Run go test -race across root and tools/gen
make vet              # Run go vet across root and tools/gen
make lint             # Run golangci-lint
make check            # Run zero-deps, vet, test, and generated freshness checks
```

## Pull Requests

- Use Conventional Commits for PR titles (e.g., `feat(core): ...`, `fix(webhooks): ...`). The `PR Title` workflow (`.github/workflows/pr-title.yml`) enforces this format on non-draft pull requests with allowed types: `feat`, `fix`, `chore`, `docs`, `test`, `ci`, `build`, `refactor`, `perf`, `style`, and `revert`.
- Keep changes well-tested with `-race` enabled and add regression tests for bug fixes.

## Releases

Releases are triggered manually from `main` via **Actions → Release → Run workflow** (`.github/workflows/release.yml`, `workflow_dispatch`):

1. **Validate:** Runs `make check` and `golangci-lint` (root module and `tools/gen`) against `main`.
2. **Tag:** Uses [Cocogitto](https://docs.cocogitto.io/) (`cog.toml`) to compute and push the next SemVer tag (`vX.Y.Z`) from Conventional Commits since the previous tag (`feat` → minor; `fix`, `chore`, `perf` → patch; `!` / `BREAKING CHANGE` → major). On a repository with no release tags yet, `first_release_version` (default `v0.1.0`) is tagged.
3. **Publish:** Creates a GitHub Release with commit notes and warms `proxy.golang.org` so `pkg.go.dev` indexes the release promptly. If publishing fails or is cancelled after a new tag was created, the tag and partial release are automatically rolled back.

Releases are tag-only (`disable_bump_commit = true`): `core.Version` resolves the module version dynamically at runtime from `runtime/debug.ReadBuildInfo()`, so no manual version-bump commit is needed.
