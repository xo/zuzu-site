#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh

set -uo pipefail
cd "$(dirname "$0")/.."

# A go.work of a parent folder must not change the version of zuzu.
export GOWORK=off

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l cmd internal programs)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

# go.mod sits next to node_modules, which can hold Go files, so the packages
# are named and never ./...
step gofmt gofmt_clean
step "go vet" go vet ./cmd/... ./internal/... ./programs/...
step "go vet wasm" env GOOS=js GOARCH=wasm go vet ./cmd/wasm
step "go test" go test ./cmd/... ./internal/... ./programs/...
step prettier pnpm exec prettier --check .
# astro check reads src/data/generated/, which cmd/gen writes, so the files
# of Go are made first, once, and the build reuses them.
step prepare node scripts/prepare.mjs
step "astro check" pnpm exec astro check
step build env ZUZU_SITE_SKIP_GO=1 pnpm --silent run build
step "third-party loads" node scripts/check-dist.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
