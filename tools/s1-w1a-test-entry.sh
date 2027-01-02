#!/bin/bash
# Reuse the unchanged exact provider bootstrap, selecting only the W1A
# primitive negative under the original exclusive delegated scope.
set -euo pipefail
[[ $# == 5 && $1 == '-test.run=^TestNativeDelegatedS1$' && $2 == '-test.count=1' && $3 == '-test.parallel=2' && $4 == '-test.timeout=90s' && $5 == '-test.v' ]] || { printf 'NOT_RUN: unexpected W1A bootstrap invocation\n' >&2; exit 1; }
[[ ${RTLFILTER_LINUX_W1A_NATIVE:-} == 1 && ${RTLFILTER_LINUX_NATIVE_QUAL:-} == 1 && ${RTLFILTER_LINUX_SLOTS:-} == 2 && ${RTLFILTER_LINUX_CASE:-} == positive && -n ${RTLFILTER_LINUX_DELEGATED_ROOT:-} ]] || { printf 'NOT_RUN: W1A exact primitive lane not selected\n' >&2; exit 1; }
[[ -z ${RTLFILTER_LINUX_V_DIAGNOSTIC:-} && -z ${RTLFILTER_LINUX_V2_DIAGNOSTIC:-} ]] || { printf 'NOT_RUN: incompatible W1A diagnostic arm\n' >&2; exit 1; }
bin=${RTLFILTER_LINUX_W1A_BIN:-}
[[ $bin == /* && -f $bin && -x $bin && ! -L $bin && $(realpath -- "$bin") == "$bin" ]] || { printf 'NOT_RUN: W1A exact fixture binary unavailable\n' >&2; exit 1; }
unset RTLFILTER_LINUX_W1A_BIN
exec "$bin" '-test.run=^TestNativeW1IndependentCancel$' -test.count=1 -test.parallel=2 -test.timeout=90s -test.v
