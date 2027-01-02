#!/bin/bash
# Controlled pre-release separate-module typed diagnostic qualification only.
# Run from the public repository root with its reviewed Go on PATH.
set -euo pipefail
root=$(pwd -P)
fixture="$root/adaptertest/testdata/external-diagnostic"
work=$(mktemp -d "${TMPDIR:-/tmp}/rtlfilter-diagnostic.XXXXXX")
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
printf '[HOLD] no native operational RTL factories, worker connection or complete native L3/L4 caller qualification\n'
