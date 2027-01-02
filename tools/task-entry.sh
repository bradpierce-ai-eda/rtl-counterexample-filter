#!/bin/sh
# Bootstrap and forward one goal, with a single checkout-local lock.
# Version pins are the reviewed tools/versions.lock selections.
set -eu
fail() { printf '%s\n' "$*" >&2; exit 1; }
[ "$#" -eq 1 ] || fail "One Make goal is required"
goal=$1
lock=.tools/entry.lock
# Task recipes run only under one deliberately acquired invocation owner.
# This is trusted local coordination, not a hostile-same-UID security boundary.
if [ "$goal" = verify-owner ]; then
    token=${RTLFILTER_ENTRY_OWNER:-}
    case "$token" in owner.*) ;; *) fail "Use Make or the reviewed one-goal tools/task-entry.sh entry" ;; esac
    case "$token" in *[!a-zA-Z0-9._-]*) fail "Invalid workflow owner marker" ;; esac
    [ ! -L .tools ] && [ ! -L "$lock" ] &&
        [ -f "$lock/$token" ] && [ ! -L "$lock/$token" ] ||
        fail "Missing current workflow owner; reconcile interrupted work before retry"
    owner_pid=$(cat "$lock/$token")
    case "$owner_pid" in ''|*[!0-9]*|0|1) fail "Invalid workflow owner PID observation" ;; esac
    # Zero-signal liveness sanity check only. It is not identity or cleanup
    # authority and must never permit removing a stale lock.
    kill -0 "$owner_pid" 2>/dev/null ||
        fail "Workflow owner unresolved; reconcile interrupted work before retry"
    exit 0
fi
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
if ! mkdir "$lock" 2>/dev/null; then
    fail "Checkout workflow busy or lock unresolved: $lock; reconcile its owner before retry"
fi
staging=
owner_marker=
interrupted=no
cleanup() {
    if [ "$interrupted" = yes ]; then
        printf '%s\n' "Interrupted workflow; retain $lock and any staging until owner cleanup is independently reconciled" >&2
        return
    fi
    if [ -n "$staging" ]; then
        rm -f "$staging/task"
        rmdir "$staging" || :
    fi
    if [ -n "$owner_marker" ]; then
        rm -f "$owner_marker"
    fi
    rmdir "$lock" || :
}
interrupt() {
    interrupted=yes
    exit "$1"
}
trap cleanup EXIT
trap 'interrupt 130' INT
trap 'interrupt 143' TERM
trap 'interrupt 129' HUP
owner_marker=$(mktemp "$lock/owner.XXXXXXXX") || fail "Cannot establish workflow owner marker"
printf '%s\n' "$$" > "$owner_marker"
export RTLFILTER_ENTRY_OWNER="${owner_marker##*/}"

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
    status=0
    "$task_bin" --dir "$PWD" "$goal" || status=$?
    # Pinned Task v3.45.5 itself uses 200-series exit statuses
    # (201 is normal task failure; 205 is cancellation). Shell signal
    # status is not synonymous with every number >=128. Retain ownership
    # on cancellation or unclassified termination; never clear a stale lock
    # based on a numeric PID or on elapsed time.
    case "$status" in
        0|50|10[0-9]|11[01]|200|201|203|204|206|207) ;;
        *) interrupted=yes ;;
    esac
    exit "$status"
fi
