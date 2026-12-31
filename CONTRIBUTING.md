# Contributing

Thanks for contributing to golio! The focus is on keeping the public API backwards-compatible, reliable, and aligned with Riot's current APIs.

## Prerequisites

- **Go 1.26+** (matches `go.mod`, which CI reads)
- **golangci-lint v2** (CI uses the latest release)

## Local Checks

Run these before opening a PR:

```bash
go build ./...
go vet ./...
go test -race -cover ./...
golangci-lint run
```

To auto-format files, run `golangci-lint fmt`.

## Backwards Compatibility

- Prefer **additive** changes: add new methods, types, or fields rather than changing existing signatures or types.
- Keep existing compatibility shims (for example, the `client.Riot.*` aliases) intact.

## Adding Riot API Endpoints

1. **Regional vs. platform routing:** Never mutate the shared `c.Region` on `internal.Client`. For regional-routed endpoints (such as `account-v1`, `match-v5`, or `lor-ranked-v1`), derive a shallow copy via `c.Regional()` or `c.WithRoute(route)`.
2. **Models & constants:** Add endpoint paths to the package's `constants.go` and response structs to `model.go`, matching Riot's JSON wire format.
3. **Tests:** Test real wire JSON payloads and wrap the mock doer with `internal/mock.NewRecordingDoer(...)` to assert the outgoing HTTP method, host, path, query parameters, and `X-Riot-Token` header. Cover both success and error responses (e.g., `api.ErrNotFound`).
4. **Docs & examples:** Include package doc comments on new packages. `go test ./...` compiles `example_test.go` (and runs `TestQuickstart`), so keeping `README.md` and `example_test.go` in sync ensures the quickstart stays verified.
