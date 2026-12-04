#!/usr/bin/env bash
# Local stand-in for this repository's CI (.github/workflows/ci.yml).
#
#   scripts/ci-local.sh staged   # gofmt the staged files and re-stage them
#   scripts/ci-local.sh full     # build, vet and test, like the test jobs
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

case "${1:-full}" in
staged)
  mapfile -d '' files < <(git diff --cached --name-only --diff-filter=ACMR -z -- '*.go')
  if [ "${#files[@]}" -eq 0 ]; then
    exit 0
  fi
  mapfile -t unformatted < <(gofmt -l "${files[@]}")
  if [ "${#unformatted[@]}" -gt 0 ]; then
    gofmt -w "${unformatted[@]}"
    git add -- "${unformatted[@]}"
    echo "ci-local: gofmt rewrote and re-staged:"
    printf '  %s\n' "${unformatted[@]}"
  fi
  ;;
full)
  if ! command -v go >/dev/null 2>&1; then
    echo "ci-local: go is not on PATH - skipping build/vet/test (CI runs them on main)" >&2
    exit 0
  fi
  # Two modules: the root one and screentime. Nothing here uses cgo.
  go build ./...
  go vet ./...
  go test ./...
  (cd screentime && go build ./... && go vet ./... && go test ./...)
  ;;
*)
  echo "usage: $0 [staged|full]" >&2
  exit 2
  ;;
esac
