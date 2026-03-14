# loglint

`loglint` is a Go analyzer for log message hygiene. It targets `log/slog` and `go.uber.org/zap` and can be used directly or integrated into `golangci-lint`.

## Checks

- Log messages should start with a lowercase letter.
- Log messages should contain English text only.
- Log messages should not contain decorative symbols, repeated punctuation, or emoji.
- Log messages should not expose potentially sensitive data through message text, formatting, or structured fields.

## Supported loggers

- `log/slog`
- `go.uber.org/zap`

## Supported patterns

- plain string messages
- string concatenation
- `fmt.Sprintf(...)` inside log calls
- `zap.SugaredLogger` printf-style methods
- structured fields for `slog`, `zap.Logger`, and `zap.SugaredLogger`

## Local run

```bash
go run ./cmd/loglint ./...
```

## Tests

```bash
go test ./...
```

## Real project smoke runs

The repository includes a helper script for running `loglint` against real open-source Go projects that use `slog` or `zap`:

```bash
scripts/run-real-projects.sh
```

Default targets:

- `https://github.com/veqryn/slog-context.git`
- `https://github.com/blacktop/go-macho.git`

The default set includes one repository with known findings and one clean baseline repository.

Run against a custom repository list:

```bash
scripts/run-real-projects.sh https://github.com/blacktop/go-macho.git
```

## Project linting

The repository also includes a local `.golangci.yml` for linting the `loglint` codebase itself:

```bash
golangci-lint run
```

## golangci-lint

This repository exposes a module plugin entrypoint in `plugin/golangci`.

Example `.custom-gcl.yml`:

```yaml
version: v2.11.3
name: custom-gcl
destination: .
plugins:
  - module: github.com/nlypage/loglint
    import: github.com/nlypage/loglint/plugin/golangci
    path: .
```

Example `.golangci.yml`:

```yaml
version: "2"

linters:
  default: none
  enable:
    - loglint
  settings:
    custom:
      loglint:
        type: module
        description: Log message hygiene checks for slog and zap.
        settings:
          lowercase: true
          english: true
          symbols: true
          sensitive: true
          sensitive-patterns:
            - private_key
            - refresh_token
```

Build a custom binary:

```bash
golangci-lint custom
./custom-gcl run ./...
```

## Configuration

Supported plugin settings:

- `lowercase`
- `english`
- `symbols`
- `sensitive`
- `sensitive-patterns`

## Notes

- Suggested fixes are provided only for safe cases such as lowercase-first-letter and noisy-symbol cleanup.
- Dynamic messages are checked when the analyzer can extract enough static signal to make a reliable decision.
