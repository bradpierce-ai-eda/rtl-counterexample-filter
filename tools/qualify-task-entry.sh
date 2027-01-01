#!/bin/sh
# Isolated Make -> actual pinned Task fixture. No native RTL or application.
set -eu
make_bin=$(command -v "${MAKE_BIN:-make}")
source_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
fixture=$(mktemp -d "${TMPDIR:-/tmp}/rtlfilter task entry.XXXXXXXX")
owner=
lock_owner=
cleanup() {
    if [ -n "$owner" ]; then
        # Release fixture barrier before waiting; bounded loop exits on its own.
        touch "$fixture/release"
        wait "$owner" || :
    fi
    if [ -n "$lock_owner" ]; then
        kill -KILL "$lock_owner" 2>/dev/null || :
        wait "$lock_owner" || :
    fi
    rm -rf "$fixture"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
mkdir -p "$fixture/tools"
cp "$source_root/Makefile" "$fixture/"
cp "$source_root/tools/task-entry.sh" "$fixture/tools/"
cd "$fixture"
cat > Taskfile.yml <<'TASK'
version: '3'
tasks:
  help:
    cmds:
      - 'printf "%s\n" HELP-FORWARDED >> marks'
  check:
    cmds:
      - 'printf "%s\n" CHECK-FAIL >> marks; exit 7'
  build:
    cmds:
      - 'printf "%s\n" BUILD-ENTER >> marks; for i in $(seq 1 100); do if test -f release; then exit 0; fi; sleep 0.05; done; exit 9'
TASK

positive() {
    name=$1
    shift
    if "$@" > "$name.log" 2>&1; then
        printf '%s: PASS (exit zero)\n' "$name"
    else
        cat "$name.log" >&2
        printf '%s: FAIL (expected zero)\n' "$name" >&2
        exit 1
    fi
}
negative() {
    name=$1
    shift
    if "$@" > "$name.log" 2>&1; then
        cat "$name.log" >&2
        printf '%s: FAIL (expected nonzero)\n' "$name" >&2
        exit 1
    else
        printf '%s: PASS (nonzero)\n' "$name"
        cat "$name.log"
    fi
}

positive missing-task-bootstrap "$make_bin" install-task
positive repeat-bootstrap "$make_bin" install-task
touch help
mkdir build
positive default "$make_bin"
positive same-file "$make_bin" help
negative unknown-existing "$make_bin" Makefile
negative multi-goal "$make_bin" -j4 help check
negative command-variable "$make_bin" help FOO=bar
negative task-failure "$make_bin" check
test "$(grep -c '^HELP-FORWARDED$' marks)" -eq 2
test "$(grep -c '^CHECK-FAIL$' marks)" -eq 1

"$make_bin" build > barrier-build.log 2>&1 &
owner=$!
for i in $(seq 1 100); do
    if grep -q '^BUILD-ENTER$' marks; then break; fi
    sleep 0.05
done
grep -q '^BUILD-ENTER$' marks || { cat barrier-build.log; exit 1; }
negative concurrent "$make_bin" help
touch release
wait "$owner"
owner=
printf '%s\n' 'same-directory goal and concurrent owner: PASS'
test "$(grep -c '^HELP-FORWARDED$' marks)" -eq 2
test ! -e .tools/entry.lock

# A false version-reporting executable must not be run.
mv .tools/bin/task .tools/bin/task.saved
printf '%s\n' '#!/bin/sh' 'touch wrong-tool-executed; echo 3.45.5' > .tools/bin/task
chmod +x .tools/bin/task
positive wrong-task-replaced "$make_bin" install-task
test ! -e wrong-tool-executed

# Deterministic wrong-Go executable; it refuses before installation/forwarding.
mkdir wrong-go
printf '%s\n' '#!/bin/sh' 'echo "go version go1.1 fixture/fixture"' > wrong-go/go
chmod +x wrong-go/go
negative wrong-go env PATH="$fixture/wrong-go:$PATH" "$make_bin" help
test "$(grep -c '^HELP-FORWARDED$' marks)" -eq 2
test ! -e .tools/entry.lock

# A controlled lock-owner death leaves a stale on-disk lock. Refuse the
# workflow even after the owner's PID exits; no automatic age/PID guessing.
# This fixture directly owns and reaps the child before removing its lock.
sh -c 'mkdir .tools/entry.lock && touch lock-owner-entered && exec sleep 60' &
lock_owner=$!
for i in $(seq 1 100); do
    if test -f lock-owner-entered; then break; fi
    sleep 0.05
done
test -f lock-owner-entered
kill -KILL "$lock_owner"
if wait "$lock_owner"; then
    printf '%s\n' 'unexpected live lock owner success' >&2; exit 1
fi
lock_owner=
negative unresolved-lock "$make_bin" help
test "$(grep -c '^HELP-FORWARDED$' marks)" -eq 2
# The fixture has positive direct child reaping; operator reconciliation in
# a real checkout still requires independent proof, not this path age.
rmdir .tools/entry.lock
positive retry-after-owned-lock-reconciled "$make_bin" help
test "$(grep -c '^HELP-FORWARDED$' marks)" -eq 3
test ! -e .tools/entry.lock
printf '%s\n' 'all fixture assertions passed'
