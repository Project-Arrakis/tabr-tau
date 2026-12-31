#!/usr/bin/env bash
# Run one part of the Go tests under the race detector, so CI can run the parts side by side.
#
# Usage: bash scripts/race-part.sh ops 1/3    every third test of internal/ops, starting at the first
#        bash scripts/race-part.sh rest       every other package
#        bash scripts/race-part.sh check .github/workflows/ci.yml    fail unless the workflow runs every part: ops 1/N to N/N, and rest
# The tests of internal/ops are asked from the test binary itself and dealt out in turn, so each one is in exactly one part and a new test needs no entry
# anywhere. `rest` is the package list without internal/ops, so a new package is in it by itself.
set -euo pipefail

usage() { echo "usage: race-part.sh ops PART/PARTS | rest | check WORKFLOW" >&2; exit 2; }
ops=./internal/ops
flags=(-race -count=1 -timeout 40m)

case "${1:-}" in
  rest)
    [ $# -eq 1 ] || usage
    skip="$(go list "$ops")"
    all="$(go list ./...)"
    mapfile -t packages < <(grep -vxF -- "$skip" <<<"$all")
    [ "${#packages[@]}" -gt 0 ] || { echo "race-part: no packages" >&2; exit 1; }
    go test "${flags[@]}" "${packages[@]}"
    ;;
  ops)
    [ $# -eq 2 ] && [[ "$2" =~ ^([1-9])/([1-9])$ ]] || usage
    part="${BASH_REMATCH[1]}" parts="${BASH_REMATCH[2]}"
    [ "$part" -le "$parts" ] || usage
    listed="$(go test -race -list . "$ops")"
    names="$(grep -E '^(Test|Example|Fuzz)' <<<"$listed")"
    mine="$(awk -v p="$part" -v n="$parts" 'NR % n == p % n' <<<"$names")"
    [ -n "$mine" ] || { echo "race-part: no tests in part $2" >&2; exit 1; }
    echo "race-part: $(wc -l <<<"$mine") of $(wc -l <<<"$names") tests of $ops"
    pattern="$(paste -sd'|' <<<"$mine")" # on a line of its own, so a failure here stops the script
    go test "${flags[@]}" -run "^($pattern)\$" "$ops"
    ;;
  check)
    [ $# -eq 2 ] || usage
    listed="$(sed -nE 's/^ +part: \[(.*)\]\r?$/\1/p' "$2")"
    count="$(grep -o 'ops ' <<<"$listed" | wc -l)"
    want=""
    for ((i = 1; i <= count; i++)); do want+="ops $i/$count, "; done
    want+="rest"
    if [ "$count" -eq 0 ] || [ "$listed" != "$want" ]; then
      echo "race-part: $2 runs the parts [$listed], but every test needs [$want]" >&2
      exit 1
    fi
    echo "race-part: the workflow runs every part: $listed"
    ;;
  *) usage ;;
esac
