#!/bin/sh
# sh gate/schema-bytes-plants.sh: gate/schema-bytes.sh on copies of the tree's own schemas, standing for both
# sides, with no download. The control is green; each plant is red with its own line: a changed byte, a lost
# newline, a schema gragas has that the SDK lacks, and one the SDK has that gragas lacks.
set -eu
here="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
fail() { echo "schema-bytes-plants: $*" >&2; exit 1; }
ours="$tmp/r/contract/v4"
theirs="$tmp/g/contract/plugin/v4"
fresh() { rm -rf "$tmp/r" "$tmp/g"; mkdir -p "$ours" "$theirs"; cp "$here"/contract/v4/*.schema.json "$ours/"; cp "$here"/contract/v4/*.schema.json "$theirs/"; }
run() { sh "$here/gate/schema-bytes.sh" "$tmp/r" "$tmp/g" > "$tmp/out" 2>&1 && rc=0 || rc=$?; }
want_red() { # want_red <case> <text in the line>
  [ "$rc" = 1 ] || fail "$1: is not red (exit $rc): $(cat "$tmp/out")"
  grep -q "$2" "$tmp/out" || fail "$1: red without its own line ($2): $(cat "$tmp/out")"
  echo "schema-bytes-plants: $1: red: $(head -1 "$tmp/out")"
}

fresh; run
[ "$rc" = 0 ] || fail "control: the tree's own schemas are red: $(cat "$tmp/out")"
echo "schema-bytes-plants: control: green"

fresh; printf ' ' >> "$ours/wire.schema.json"; run
want_red "a-byte-more" "wire.schema.json is not the pinned"

fresh; printf '%s' "$(cat "$theirs/lock.schema.json")" > "$ours/lock.schema.json"; run
want_red "newline-lost" "lock.schema.json is not the pinned"

fresh; rm "$ours/manifest.schema.json"; run
want_red "ours-missing" "manifest.schema.json is missing"

fresh; cp "$ours/lock.schema.json" "$ours/extra.schema.json"; run
want_red "theirs-missing" "extra.schema.json is not in the pinned"
