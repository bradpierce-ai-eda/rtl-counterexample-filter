#!/bin/bash
# Controlled pre-release separate-module typed diagnostic qualification only.
# Run from the public repository root with its reviewed Go on PATH.
set -euo pipefail
root=$(pwd -P)
fixture="$root/adaptertest/testdata/external-diagnostic"
# Portable default retains the existing focused external-module checks and
# builds the real public diagnostic entry point. Actual assembly is explicit
# and Darwin/ARM64-only; it must retain an independent, new receipt tree.
assembly_mode=${RTLFILTER_EXTERNAL_ASSEMBLY_MODE:-}
case "$assembly_mode" in
    '') ;;
    managed-fixture|native)
        test "$(uname -s)" = Darwin && test "$(uname -m)" = arm64 || {
            printf '%s\n' 'actual external diagnostic assembly requires Darwin ARM64' >&2
            exit 2
        }
        : "${RTLFILTER_EXTERNAL_ASSEMBLY_RECEIPT_DIR:?provide a new absolute receipt directory}"
        case "$RTLFILTER_EXTERNAL_ASSEMBLY_RECEIPT_DIR" in
            /*) ;;
            *) printf '%s\n' 'external assembly receipt directory must be absolute' >&2; exit 2 ;;
        esac
        ;;
    *) printf '%s\n' 'external assembly mode must be managed-fixture or native' >&2; exit 2 ;;
esac
work=$(mktemp -d "${TMPDIR:-/tmp}/rtlfilter-diagnostic.XXXXXX")
work=$(cd "$work" && pwd -P)
cleanup() {
    chmod -R u+w "$work/public" 2>/dev/null || :
    rm -rf "$work"
}
trap cleanup EXIT
mkdir "$work/public" "$work/module"
# Exact dependency source closure at this seam, plus internal package for the
# compile-negative. No mutable override of the normal public module.
cp "$root/go.mod" "$root/go.sum" "$work/public/"
cp -R "$root/adapterapi" "$root/app" "$root/adaptertest" "$root/internal" "$root/docs" "$work/public/"
if command -v sha256sum >/dev/null 2>&1; then
    hash=(sha256sum)
else
    hash=(shasum -a 256)
fi
manifest() {
    (cd "$work/public" &&
        find . -type f -print | LC_ALL=C sort |
        while IFS= read -r file; do "${hash[@]}" "$file"; done)
}
test -z "$(find "$work/public" ! -type f ! -type d -print)"
manifest > "$work/source-before.sha256"
"${hash[@]}" "$work/source-before.sha256"
cat "$work/source-before.sha256"
chmod -R a-w "$work/public"
cp "$fixture/"*.go "$work/module/"
# Consume the already admitted, verified pinned public dependency graph.
# The additional public module binding is local, explicit and test-only.
sed '1s@^module .*@module example.invalid/local-diagnostic-fixture@' "$root/go.mod" > "$work/module/go.mod"
cp "$root/go.sum" "$work/module/go.sum"
cat >> "$work/module/go.mod" <<'MODULE'

require github.com/bradpierce-ai-eda/rtl-counterexample-filter v0.0.0

// Explicit pre-release test-only binding to staged, verified source bytes.
replace github.com/bradpierce-ai-eda/rtl-counterexample-filter => ../public
MODULE
export GOENV=off GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly
export GOPROXY=off GOSUMDB=off
export RTLFILTER_FROZEN_CATALOG="$work/public/docs/examples-v1.json"
export GOMAXPROCS=2 CGO_ENABLED=1
# Caller must supply the already admitted local module cache; no network
# access or dependency renewal is permitted by this diagnostic harness.
(cd "$root" && go mod verify)
cd "$work/module"
"${hash[@]}" go.mod go.sum
go version
test "$(go env GOVERSION)" = go1.27.5
go test -count=1 -p=1 -parallel=2 -v .
go test -race -count=1 -p=1 -parallel=2 -v .
go build -p=1 -trimpath -o "$work/diagnostic" .
go version -m "$work/diagnostic"
"${hash[@]}" "$work/diagnostic"

umask 077
# Redistributable synthetic strings only, no actual credential or tool license.
printf 'seat=granted\ntoken=local-only-synthetic-credential-C8\n' > "$work/admitted"
printf 'seat=denied\ntoken=local-only-synthetic-credential-C8\n' > "$work/denied"
printf 'seat=granted\ntoken=different-local-only-synthetic-credential\n' > "$work/stale"
test "$("$work/diagnostic" "$work/admitted")" = "controlled diagnostic admission and mixed factory matched; no runtime qualification"
printf '[PASS] separate executable admitted private search plus retained diagnostic replay default\n'
refuse() {
    local configuration="$1" expected="$2" status
    status=0
    "$work/diagnostic" "$work/$configuration" > "$work/stdout" 2> "$work/stderr" || status=$?
    test "$status" -eq 1
    test ! -s "$work/stdout"
    test "$(cat "$work/stderr")" = "$expected"
    printf '[PASS] controlled %s refused; exact redacted diagnostic\n' "$configuration"
}
refuse denied 'diagnostic admission refused'
refuse missing 'diagnostic admission refused'
refuse stale 'diagnostic declaration does not match expected identity'

mkdir "$work/module/negative-import"
printf 'package main\nimport _ "github.com/bradpierce-ai-eda/rtl-counterexample-filter/internal/core"\nfunc main() {}\n' > "$work/module/negative-import/main.go"
status=0
go build -p=1 -o "$work/forbidden" ./negative-import > "$work/negative.log" 2>&1 || status=$?
test "$status" -ne 0
test ! -e "$work/forbidden"
grep -q 'use of internal package .* not allowed' "$work/negative.log"
printf '[PASS] actual Go internal import refused\n'
mkdir "$work/module/negative-factory"
cat > "$work/module/negative-factory/main.go" <<'NEGATIVE'
package main
import "github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
func main() {
    _, _ = app.NewDiagnosticRegistry([]app.DiagnosticRegistration{
        {Name: "wrong", Factory: func() {}},
    })
}
NEGATIVE
status=0
go build -p=1 -o "$work/wrong-factory" ./negative-factory > "$work/negative.log" 2>&1 || status=$?
test "$status" -ne 0
test ! -e "$work/wrong-factory"
grep -q 'cannot use .* as app.DiagnosticFactory value' "$work/negative.log"
printf '[PASS] actual Go wrong factory signature refused\n'
mkdir "$work/module/negative-operation"
cat > "$work/module/negative-operation/main.go" <<'NEGATIVE'
package main
import "github.com/bradpierce-ai-eda/rtl-counterexample-filter/app"
func main() {
    _, _ = app.NewDiagnosticOperationRegistry([]app.DiagnosticOperationRegistration{
        {Name: "wrong", Factory: func() {}},
    })
}
NEGATIVE
status=0
go build -p=1 -o "$work/wrong-operation" ./negative-operation > "$work/negative.log" 2>&1 || status=$?
test "$status" -ne 0
test ! -e "$work/wrong-operation"
grep -q 'cannot use .* as app.DiagnosticOperationFactory value' "$work/negative.log"
printf '[PASS] actual Go wrong typed operation factory signature refused\n'
manifest > "$work/source-after.sha256"
cmp "$work/source-before.sha256" "$work/source-after.sha256"
printf '[PASS] read-only staged source unchanged; scoped external diagnostic only\n'
if test -z "$assembly_mode"; then
    printf '[HOLD] no native operational RTL factories, worker connection or complete native L3/L4 caller qualification\n'
    exit 0
fi

# Preserve actual results independently of the temporary clean source and
# binary build tree; existing receipt directories are never reused.
mkdir -m 700 "$RTLFILTER_EXTERNAL_ASSEMBLY_RECEIPT_DIR"
receipt=$(cd "$RTLFILTER_EXTERNAL_ASSEMBLY_RECEIPT_DIR" && pwd -P)
cp "$work/source-before.sha256" "$receipt/source.sha256"
"${hash[@]}" "$receipt/source.sha256" > "$receipt/source-manifest.sha256"
"${hash[@]}" "$work/diagnostic" > "$receipt/binary.sha256"
go version -m "$work/diagnostic" > "$receipt/binary-build.txt"
binary_digest=$(awk '{print $1; exit}' "$receipt/binary.sha256")
{
    printf 'mode=%s\n' "$assembly_mode"
    printf 'binary_sha256=%s\n' "$binary_digest"
    printf 'host='
    uname -srm
    go version
} > "$receipt/context.txt"

# Independent refusal of actual top caller and re-executed worker role,
# before any protocol message or creation of the denied qualification root.
# Private configuration paths/bytes must not occur in output.
assembly_refuse() {
    local config="$1" role="$2" status=0 base="$receipt/$1-$2"
    if test "$role" = caller; then
        RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG="$work/$config" "$work/diagnostic" --diagnostic-qualify "$receipt/refused-$config" "$RTLFILTER_FROZEN_CATALOG" "$assembly_mode" normal > "$base.stdout" 2> "$base.stderr" || status=$?
        test ! -e "$receipt/refused-$config"
    else
        RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG="$work/$config" "$work/diagnostic" --diagnostic-worker refused "$receipt/refused-worker-$config" barrier "$work/diagnostic" "$binary_digest" > "$base.stdout" 2> "$base.stderr" || status=$?
        test ! -e "$receipt/refused-worker-$config"
    fi
    printf '%s\n' "$status" > "$base.status"
    test "$status" -eq 1
    test ! -s "$base.stdout"
    test "$(cat "$base.stderr")" = 'diagnostic admission refused'
    printf '[PASS] separate executable %s denied %s configuration (redacted)\n' "$role" "$config"
}
for config in denied missing stale; do
    assembly_refuse "$config" caller
    assembly_refuse "$config" worker
done

status=0
RTLFILTER_DIAGNOSTIC_PRIVATE_CONFIG="$work/admitted" "$work/diagnostic" --diagnostic-qualify "$receipt/normal" "$RTLFILTER_FROZEN_CATALOG" "$assembly_mode" normal > "$receipt/normal.stdout" 2> "$receipt/normal.stderr" || status=$?
printf '%s\n' "$status" > "$receipt/normal.status"
cat "$receipt/normal.stdout"
cat "$receipt/normal.stderr" >&2
test "$status" -eq 0
"$work/diagnostic" --verify-private-assembly-receipt "$receipt/normal.stdout" "$assembly_mode" "$binary_digest" | tee "$receipt/selected-callback-check.txt"
manifest > "$work/source-after.sha256"
cmp "$work/source-before.sha256" "$work/source-after.sha256"
printf '[PASS] external same-binary normal worker assembly and private search markers; receipt %s\n' "$receipt"
printf '[HOLD] no native operational RTL factory, complete S1 acceptance, or S2 authority\n'
