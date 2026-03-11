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
