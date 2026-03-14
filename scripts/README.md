# Real Project Smoke Runs

`run-real-projects.sh` builds the local `loglint` binary and runs it against real open-source Go repositories that use `slog` or `zap`.
It supports repositories with one or more Go modules and runs `loglint ./...` inside each discovered module directory.

## Default repositories

- `https://github.com/veqryn/slog-context.git`
- `https://github.com/blacktop/go-macho.git`

The default set intentionally contains:

- one repository with known `loglint` findings
- one repository that currently passes without reported issues

## Usage

Run against the default repository list:

```bash
scripts/run-real-projects.sh
```

Run against specific repositories:

```bash
scripts/run-real-projects.sh https://github.com/blacktop/go-macho.git
```

Preserve clones and reports between runs:

```bash
KEEP_WORKDIR=1 scripts/run-real-projects.sh https://github.com/llmcontext/gomcp.git
```

Use a custom workspace:

```bash
WORK_DIR=/tmp/loglint-real-projects scripts/run-real-projects.sh
```

## Output

The script stores artifacts under:

```text
.tmp/real-projects
```

Important paths:

- `.tmp/real-projects/src` for cloned repositories
- `.tmp/real-projects/reports` for per-repository reports
- `.tmp/real-projects/loglint` for the built binary

If a report file is empty, no issues were reported for that repository.
