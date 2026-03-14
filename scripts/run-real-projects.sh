#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WORK_DIR="${WORK_DIR:-$ROOT_DIR/.tmp/real-projects}"
BIN_PATH="$WORK_DIR/loglint"
REPORT_DIR="$WORK_DIR/reports"
KEEP_WORKDIR="${KEEP_WORKDIR:-0}"

DEFAULT_REPOS=(
  "https://github.com/veqryn/slog-context.git"
  "https://github.com/blacktop/go-macho.git"
)

usage() {
  cat <<'EOF'
Usage:
  scripts/run-real-projects.sh [repo-url...]

Examples:
  scripts/run-real-projects.sh
  scripts/run-real-projects.sh https://github.com/blacktop/go-macho.git

Environment variables:
  WORK_DIR      Override workspace for clones, binary, and reports.
  KEEP_WORKDIR  Set to 1 to preserve previous clones and reports.
EOF
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

if [[ $# -gt 0 ]]; then
  REPOS=("$@")
else
  REPOS=("${DEFAULT_REPOS[@]}")
fi

if [[ "$KEEP_WORKDIR" != "1" ]]; then
  chmod -R u+w "$WORK_DIR" 2>/dev/null || true
  rm -rf "$WORK_DIR"
fi

mkdir -p "$WORK_DIR" "$REPORT_DIR"

export GOCACHE="$WORK_DIR/.cache/go-build"
export GOMODCACHE="$WORK_DIR/.cache/gomod"
export GOFLAGS="${GOFLAGS:-} -modcacherw"
rm -rf "$GOCACHE"
mkdir -p "$GOCACHE" "$GOMODCACHE"

echo "Building loglint binary..."
go build -o "$BIN_PATH" "$ROOT_DIR/cmd/loglint"

sanitize_repo_name() {
  local repo_url="$1"
  local trimmed="${repo_url##*/}"
  trimmed="${trimmed%.git}"
  printf '%s\n' "$trimmed"
}

clone_or_update_repo() {
  local repo_url="$1"
  local repo_name
  repo_name="$(sanitize_repo_name "$repo_url")"
  local repo_dir="$WORK_DIR/src/$repo_name"

  if [[ -d "$repo_dir/.git" ]]; then
    git -C "$repo_dir" fetch --depth=1 origin
    local default_branch
    default_branch="$(git -C "$repo_dir" remote show origin | sed -n '/HEAD branch/s/.*: //p')"
    if [[ -n "$default_branch" ]]; then
      git -C "$repo_dir" checkout "$default_branch" >/dev/null 2>&1 || true
      git -C "$repo_dir" reset --hard "origin/$default_branch" >/dev/null 2>&1 || true
    fi
  else
    git clone --depth=1 "$repo_url" "$repo_dir" >/dev/null
  fi

  printf '%s\n' "$repo_dir"
}

find_modules() {
  local repo_dir="$1"

  find "$repo_dir" -name go.mod -not -path '*/vendor/*' -print \
    | sed "s|/go.mod$||" \
    | sort
}

run_on_repo() {
  local repo_url="$1"
  local repo_dir
  repo_dir="$(clone_or_update_repo "$repo_url")"
  local repo_name
  repo_name="$(basename "$repo_dir")"
  local report_file="$REPORT_DIR/$repo_name.txt"

  echo
  echo "==> Running loglint on $repo_url"
  echo "    repo dir: $repo_dir"
  echo "    report:   $report_file"

  mapfile -t modules < <(find_modules "$repo_dir")

  if [[ ${#modules[@]} -eq 0 ]]; then
    {
      echo "no go.mod files found under $repo_dir"
    } >"$report_file"
  else
    : >"$report_file"
    for module_dir in "${modules[@]}"; do
      local module_label="."
      if [[ "$module_dir" != "$repo_dir" ]]; then
        module_label="${module_dir#$repo_dir/}"
      fi
      {
        echo "## module: $module_label"
        (
          cd "$module_dir"
          "$BIN_PATH" ./...
        )
        echo
      } >>"$report_file" 2>&1 || true
    done
  fi

  if [[ -s "$report_file" ]]; then
    if grep -q "^no go.mod files found" "$report_file"; then
      echo "    result: no Go modules found"
    elif grep -qE '^[^#[:space:]].+:[0-9]+:' "$report_file"; then
      echo "    result: issues found"
    else
      echo "    result: completed without reported issues"
    fi
    sed -n '1,40p' "$report_file"
  else
    echo "    result: no issues reported"
  fi
}

for repo in "${REPOS[@]}"; do
  run_on_repo "$repo"
done

echo
echo "Finished. Reports are stored in: $REPORT_DIR"
