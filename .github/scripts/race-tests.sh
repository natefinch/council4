#!/usr/bin/env bash
# Runs every test under the race detector.
#
# mtg/rules holds most of the time and runs its tests one after another, so a
# single `go test -race ./...` leaves the runner's other cores idle at the end.
# This builds that package once and runs its tests as parallel processes. The
# last group skips what the others select, so no test can fall between them.
set -uo pipefail

cd "$(dirname "$0")/../.."
rules=github.com/natefinch/council4/mtg/rules
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

listing=$(go list ./...) || exit 1
others=$(grep -vx "$rules" <<<"$listing")
if [ "$(wc -l <<<"$others")" -eq "$(wc -l <<<"$listing")" ]; then
  echo "$rules is not in the package list" >&2
  exit 1
fi

names=()
pids=()
# start NAME COMMAND... runs COMMAND in the background and logs when it ended.
start() {
  local name=$1
  shift
  names+=("$name")
  {
    "$@"
    code=$?
    echo "$name finished at ${SECONDS}s"
    exit $code
  } >"$logs/$name" 2>&1 &
  pids+=($!)
}
# shellcheck disable=SC2086 # package paths, one per word
start others go test -race -v $others

go test -race -c -o "$logs/rules.test" "$rules" || exit 1
echo "mtg/rules built at ${SECONDS}s"
rules_tests() {
  cd mtg/rules && "$logs/rules.test" -test.v -test.timeout=10m "$@"
}
start rules-a-d rules_tests -test.run='^Test[A-D]'
start rules-e-o rules_tests -test.run='^Test[E-O]'
start rules-rest rules_tests -test.skip='^Test[A-O]'

failed=()
for i in "${!pids[@]}"; do
  if wait "${pids[$i]}"; then
    echo "::group::${names[$i]} passed ($(tail -n 1 "$logs/${names[$i]}"))"
    cat "$logs/${names[$i]}"
    echo "::endgroup::"
  else
    failed+=("${names[$i]}")
  fi
done
# Failures go last, where a reader and the CI fixer look first.
for name in ${failed[@]+"${failed[@]}"}; do
  echo "=== $name FAILED"
  cat "$logs/$name"
  echo "=== $name failures:"
  grep -A 30 -E '^ *--- FAIL|^panic:|^WARNING: DATA RACE|^FAIL' "$logs/$name" | tail -n 200
done
[ ${#failed[@]} -eq 0 ]
