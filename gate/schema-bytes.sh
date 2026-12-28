#!/bin/sh
# sh gate/schema-bytes.sh [root [gragas]]: contract/v4's schemas are gragas's contract/plugin/v4 byte for byte, at
# the commit gate/pins.conf's GRAGAS_PIN names: the same files, none more and none less. gragas is that module's
# folder; with none given, the pinned go downloads it. Run from the gate's root.
set -eu
here="$(cd "$(dirname "$0")/.." && pwd)"
root="${1:-$here}"
gragas="${2:-}"
fail() { echo "schema-bytes: $*" >&2; exit 1; }
if [ -z "$gragas" ]; then
  toolchain="$(cd "$here" && sh gate/read-pins.sh GOTOOLCHAIN)"
  pin="$(cd "$here" && sh gate/read-pins.sh GRAGAS_PIN)"
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM
  # Outside every module, so that no go.mod or go.sum is written.
  doc="$(cd "$tmp" && env GOTOOLCHAIN="$toolchain" GOWORK=off GOFLAGS= GOPRIVATE=github.com/birdtable go mod download -json "github.com/birdtable/gragas@$pin")" || fail "the pinned gragas could not be downloaded: $doc"
  gragas="$(printf '%s\n' "$doc" | sed -n 's/^[[:space:]]*"Dir": "\(.*\)",*$/\1/p')"
  [ -n "$gragas" ] || fail "go named no folder for the pinned gragas"
fi
theirs="$gragas/contract/plugin/v4"
ours="$root/contract/v4"
[ -d "$theirs" ] || fail "the pinned gragas has no contract/plugin/v4"
rc=0
for f in "$theirs"/*.schema.json; do
  n="${f##*/}"
  if [ ! -f "$ours/$n" ]; then
    echo "schema-bytes: contract/v4/$n is missing, and the pinned gragas has it" >&2; rc=1
  elif ! cmp -s "$f" "$ours/$n"; then
    echo "schema-bytes: contract/v4/$n is not the pinned gragas's, byte for byte" >&2; rc=1
  fi
done
for f in "$ours"/*.schema.json; do
  n="${f##*/}"
  [ -f "$theirs/$n" ] || { echo "schema-bytes: contract/v4/$n is not in the pinned gragas" >&2; rc=1; }
done
exit "$rc"
