#!/usr/bin/env bash
# Install Task App from a local clone, or from a pinned source tarball.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"

die() { printf 'task-app: %s\n' "$*" >&2; exit 1; }

sha256_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    die "need shasum or sha256sum"
  fi
}

if [[ -x "${ROOT}/run" && -f "${ROOT}/go.mod" ]]; then
  exec "${ROOT}/run" install
fi

url="${TASK_APP_SOURCE_URL:-}"
sha="${TASK_APP_SOURCE_SHA256:-}"
[[ -n "$url" && -n "$sha" ]] || die "set TASK_APP_SOURCE_URL and TASK_APP_SOURCE_SHA256 to a pinned release tarball"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
archive="${tmp}/task-app.tar.gz"
curl -fsSL "$url" -o "$archive"
got="$(sha256_file "$archive")"
[[ "$got" == "$sha" ]] || die "source tarball checksum mismatch"
tar -C "$tmp" -xzf "$archive"
src="$(find "$tmp" -mindepth 1 -maxdepth 1 -type d | head -n 1)"
[[ -x "${src}/run" ]] || die "release tarball is missing ./run"
exec "${src}/run" install
