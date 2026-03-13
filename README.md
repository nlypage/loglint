# loglint

`loglint` is a Go analyzer for log message hygiene. It targets `log/slog` and `go.uber.org/zap` and can be used directly or integrated into `golangci-lint`.

## Checks

- Log messages should start with a lowercase letter.
- Log messages should contain English text only.
- Log messages should not contain decorative symbols, repeated punctuation, or emoji.
- Log messages should not contain potentially sensitive terms.

## Supported loggers

- `log/slog`
- `go.uber.org/zap`

## Local run

```bash
go run ./cmd/loglint ./...
```

## Tests

```bash
go test ./...
```

## golangci-lint

This repository exposes a module plugin entrypoint in `plugin/golangci`.

Example `.custom-gcl.yml`:

```yaml
version: v2.8.0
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
