#!/bin/sh
# sh gate/oscode-plants.sh (task os-plants, with TASK_CMD set): os-words and os-calls on a copy of the tracked tree,
# committed as that copy's origin/main. The clean copy is green in both. A planted word is red in os-words, and a
# planted call is red in os-calls, each naming its file and what it found. The members are the Taskfile's own, so no
# command line or list is written here a second time. This clone's git is not touched.
set -eu
raw="$(mktemp -d)"; tmp="$(cd "$raw" && pwd -P)"
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
fail() { echo "os-plants: $*" >&2; exit 1; }
[ -n "${TASK_CMD:-}" ] || fail "TASK_CMD is not set: run it as task os-plants"

copy="$tmp/r"
git checkout-index -a --prefix="$copy/"

GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_AUTHOR_NAME=os-plants GIT_AUTHOR_EMAIL=os-plants@example.invalid
GIT_COMMITTER_NAME=os-plants GIT_COMMITTER_EMAIL=os-plants@example.invalid
export GIT_CONFIG_GLOBAL GIT_CONFIG_NOSYSTEM GIT_AUTHOR_NAME GIT_AUTHOR_EMAIL GIT_COMMITTER_NAME GIT_COMMITTER_EMAIL
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_COMMON_DIR GIT_CONFIG GIT_CONFIG_PARAMETERS GIT_CONFIG_COUNT
g() { git -C "$copy" "$@"; }
git init -q "$copy"
g add --all --force
g commit -q -m base
g update-ref refs/remotes/origin/main HEAD

# member <name>: a member of the copy's Taskfile, its output in $out and its status in $rc.
member() {
	rc=0
	out="$(cd "$copy" && $TASK_CMD --taskfile "$copy/Taskfile.yml" "$1" 2>&1)" || rc=$?
}
# planted <member> <file> <what>: red, and one line of the output names both the file and what was found.
planted() {
	member "$1"
	[ "$rc" -ne 0 ] || fail "$2: $1 is green, want red"
	line="$(printf '%s\n' "$out" | grep -F -- "$2" | grep -F -- "$3" | head -1)"
	[ -n "$line" ] || fail "$2: $1 is red, but no line names $2 and $3: $out"
	echo "os-plants: $1 is red as planted: $line"
}
# put <file>: the file from stdin, known to git.
put() {
	mkdir -p "$copy/$(dirname "$1")"
	cat > "$copy/$1"
	g add -- "$1"
}
drop() { g rm -q -f -- "$1"; }

for m in os-words os-calls; do
	member "$m"
	[ "$rc" -eq 0 ] || fail "clean: $m is red, want green: $out"
	echo "os-plants: clean is green in $m"
done

# The word is spelled in two parts, so this file holds none of its own.
printf 'package planted\n\n// Folder is planted.\nconst Folder = "/t%s/planted"\n' mp | put planted/word.go
planted os-words planted/word.go path-tmp
drop planted/word.go

put planted/call.go <<'PLANT'
package planted

import "os"

// Gone is planted.
func Gone(name string) error { return os.Remove(name) }
PLANT
planted os-calls planted/call.go os.Remove
drop planted/call.go
