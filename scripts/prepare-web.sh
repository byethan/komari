#!/usr/bin/env bash
# Build from tracked files only. An ignored local .env must never enter a release.
set -euo pipefail
cd "$(dirname "$0")/.."
pin=$(cat frontend.lock)
[[ "$pin" =~ ^[0-9a-f]{40}$ ]] || exit 1
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
src=${1:-}
if [[ -z "$src" ]]; then
  src="$tmp/source"
  git init -q "$src"
  git -C "$src" fetch --no-tags --depth=1 https://github.com/byethan/komari-web.git "$pin"
  git -C "$src" checkout -q --detach FETCH_HEAD
fi
[[ "$(git -C "$src" rev-parse HEAD)" == "$pin" ]] || { echo "Dashboard revision mismatch" >&2; exit 1; }
mkdir "$tmp/dashboard"
git -C "$src" archive "$pin" | tar -xf - -C "$tmp/dashboard"
(
  cd "$tmp/dashboard"
  npm ci --include=dev --ignore-scripts --no-audit --no-fund
  node --experimental-strip-types --test script/distribution.test.mjs
  npm run build
  test -s dist/index.html
)
theme=web/public/defaultTheme
mkdir -p "$theme"
cp "$tmp/dashboard/komari-theme.json" "$tmp/dashboard/LICENSE" "$theme/"
go run ./scripts/packweb "$tmp/dashboard/dist" "$theme/dist.tar.zst"
