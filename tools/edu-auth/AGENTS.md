# Repository Guidelines

## Project Structure & Module Organization

This Go module (`local/edu-auth`) provides a CLI for authenticating with `edu.tbank.ru`.

- `cmd/edu-auth/main.go`: CLI entry point and command handling.
- `internal/auth/`: login flow, HAR profile import, cookie validation, and session persistence; authentication tests live alongside the implementation.
- `internal/api/client.gen.go`: generated API models and HTTP client.
- `openapi.yaml`: observed API contract; `oapi-codegen.yaml` and `generate.go` configure generation.
- `openapi_test.go`: contract validation test. There is no separate assets directory.

## Build, Test, and Development Commands

Use Go 1.27.1 or newer, as specified in `go.mod`. Run commands from `tools/edu-auth/` relative to the repository root:

```sh
go build -o edu-auth ./cmd/edu-auth  # Build the CLI.
go test ./...                      # Run all tests.
go vet ./...                       # Check for common Go mistakes.
go generate ./...                  # Regenerate the API client.
./edu-auth login --login YOUR_LOGIN # Authenticate; password prompt is hidden.
```

After changing `openapi.yaml`, regenerate the client and include the generated changes.

## Coding Style & Naming Conventions

Format Go changes with `gofmt`; use tabs for indentation and standard Go naming: exported identifiers in PascalCase, internal identifiers in camelCase, and short lowercase package names. Keep CLI handling in `cmd/edu-auth` and authentication logic in `internal/auth`. Edit the contract or generator configuration rather than editing `client.gen.go` directly.

## Testing Guidelines

Use Go's `testing` package, `*_test.go` files, and `TestXxx` functions. Authentication tests use a fake HTTP transport. Cover changed login, redirect, OAuth state, cookie expiry, and persistence behavior without requiring live credentials. No coverage threshold is configured. Run `go test ./...` and `go vet ./...` before submitting changes.

## Commit & Pull Request Guidelines

The current Git branch has no commits, so no commit-message convention is established. Use concise, imperative subjects describing the change. Pull requests should explain the behavior change, list validation commands and results, and link relevant issues. Call out API contract changes and include regenerated code.

## Security & Configuration

Never commit HAR captures, credentials, cookies, CSRF values, or session files. Preserve atomic writes and `0600` permissions for saved profiles and sessions. Keep secrets and callback URLs out of terminal output. Default state lives under `~/.config/tbank-edu-session/`; use CLI flags to override paths.
