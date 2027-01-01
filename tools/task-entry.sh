#!/bin/sh
# Bootstrap and forward one goal, with a single checkout-local lock.
# Version pins are the reviewed tools/versions.lock selections.
set -eu
fail() { printf '%s\n' "$*" >&2; exit 1; }
[ "$#" -eq 1 ] || fail "One Make goal is required"
goal=$1
case "$goal" in
    install-task|help|check|build|test|test-portable|demo|clean) ;;
    *) fail "Unknown Make goal: $goal" ;;
esac

export GOTOOLCHAIN=local GOENV=off GOWORK=off GOMAXPROCS=2 CGO_ENABLED=1
go_bin=$(command -v go) || fail "Go 1.27.5 is required on PATH"
case "$("$go_bin" version)" in
    'go version go1.27.5 '*) ;;
    *) fail "Wrong Go version; install the reviewed Go 1.27.5 and set PATH" ;;
esac

# Reject symlinked checkout-local tool locations; never write through them.
[ ! -L .tools ] && [ ! -L .tools/bin ] || fail "Symlinked .tools is unsupported"
mkdir -p .tools/bin
lock=.tools/entry.lock
if ! mkdir "$lock" 2>/dev/null; then
    fail "Checkout workflow busy or lock unresolved: $lock; reconcile its owner before retry"
fi
staging=
cleanup() {
    if [ -n "$staging" ]; then
        rm -f "$staging/task"
        rmdir "$staging" || :
    fi
    rmdir "$lock" || :
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

task_bin="$PWD/.tools/bin/task"
task_module=github.com/go-task/task/v3
task_version=v3.45.5
task_sum=h1:yRBbHYnhviveUFuMiNkF99tyHha6QvhNbDEUrQlST1M=
verified_task() {
    [ -f "$1" ] && [ ! -L "$1" ] && [ -x "$1" ] || return 1
    # Check module provenance before invoking executable for its CLI version.
    "$go_bin" version -m "$1" | awk -v module="$task_module" -v version="$task_version" -v sum="$task_sum" '
        NR==1 { toolchain = ($NF == "go1.27.5") }
        $1=="path" && $2==module "/cmd/task" { path=1 }
        $1=="mod" && $2==module && $3==version && $4==sum { pin=1 }
        $1=="=>" { replacement=1 }
        END { exit !(toolchain && path && pin && !replacement) }
    ' || return 1
    [ "$("$1" --version)" = "${task_version#v}" ]
}
if ! verified_task "$task_bin"; then
    staging=$(mktemp -d "$PWD/.tools/bin/.task-install.XXXXXXXX") ||
        fail "Cannot create private Task installation directory"
    GOBIN="$staging" "$go_bin" install "$task_module/cmd/task@$task_version" ||
        fail "Pinned Task install failed; requested task not run"
    verified_task "$staging/task" ||
        fail "Installed Task failed pinned build/version verification"
    [ ! -d "$task_bin" ] && [ ! -L "$task_bin" ] ||
        fail "Task destination is not a regular file"
    mv -f "$staging/task" "$task_bin"
fi
if [ "$goal" != install-task ]; then
    "$task_bin" --dir "$PWD" "$goal"
fi
