#!/bin/bash
# Qualification bootstrap only for a caller explicitly placed by the existing
# user systemd manager in a new dedicated Delegate=yes scope.
# Never run as root, modify a parent, or guess an arbitrary cgroup path.
set -euo pipefail
hold() { printf 'NOT_RUN: %s\n' "$*" >&2; exit 1; }
[[ $# == 5 && $(id -u) != 0 ]] || hold 'non-root scoped invocation required'
unit=$1
binary=$2
receipt=$3
slots=$4
case_name=$5
[[ $case_name == positive || ( $case_name == pids && $slots == 4 ) ]] || hold 'invalid fixture case'
[[ $slots == 2 || $slots == 4 ]] || hold 'invalid fixture cardinality'
[[ ! -e $receipt && ! -L $receipt ]] || hold 'nonfresh provider receipt'
[[ $unit =~ ^rtlfilter-s1p2-[0-9]+-[0-9]+-(ordinary|race)-(2|4)-(positive|pids)\.scope$ && $unit == *-"$slots-$case_name.scope" && -x $binary && -f $binary ]] || hold 'invalid reviewed fixture invocation'
read -r membership < /proc/self/cgroup || hold 'unified membership absent'
[[ $membership == 0::/* ]] || hold 'unified membership absent'
rel=${membership#0::}
provider=$(systemctl --user show "$unit" --property=ControlGroup --value) || hold 'user scope not available'
delegate=$(systemctl --user show "$unit" --property=Delegate --value) || hold 'delegation not readable'
[[ $provider == "$rel" && $rel == */"$unit" && $delegate == yes ]] || hold 'scope membership/delegation mismatch'
root=/sys/fs/cgroup$rel
[[ -d $root && $(realpath -- "$root") == "$root" && $(stat -f -c %t -- "$root") == 63677270 ]] || hold 'canonical cgroup2 root unavailable'
[[ -w $root && -w $root/cgroup.subtree_control && -w $root/cgroup.procs ]] || hold 'provider did not grant writable controls'
for path in "$root"/*; do [[ ! -d $path ]] || hold 'scope already has child domains'; done
mapfile -t occupants < "$root/cgroup.procs"
[[ ${#occupants[@]} == 1 && ${occupants[0]} == "$$" ]] || hold 'scope is not exclusive'
(set -o noclobber; printf '%s\n' "$root" > "$receipt") || hold 'cannot record exact provider domain'
read -r controllers < "$root/cgroup.controllers" || hold 'controllers absent'
[[ " $controllers " == *' memory '* && " $controllers " == *' pids '* ]] || hold 'memory/pids delegation absent'
mkdir -- "$root/supervisor" || hold 'cannot create private supervisor leaf'
printf '%s\n' "$$" > "$root/supervisor/cgroup.procs" || hold 'cannot place sole bootstrap inside authorized domain'
mapfile -t remaining < "$root/cgroup.procs"
[[ ${#remaining[@]} == 0 ]] || hold 'delegated root not empty'
printf '+memory +pids\n' > "$root/cgroup.subtree_control" || hold 'cannot enable required delegated controllers'
read -r control < "$root/cgroup.subtree_control" || hold 'delegated controls not readable'
[[ " $control " == *' memory '* && " $control " == *' pids '* ]] || hold 'controller read-back mismatch'
# Replace the sole bootstrap with the test, rather than the go-test launcher.
export RTLFILTER_LINUX_NATIVE_QUAL=1 RTLFILTER_LINUX_DELEGATED_ROOT="$root" RTLFILTER_LINUX_SLOTS="$slots" RTLFILTER_LINUX_CASE="$case_name"
exec "$binary" -test.run='^TestNativeDelegatedS1$' -test.count=1 -test.parallel=2 -test.timeout=90s -test.v
