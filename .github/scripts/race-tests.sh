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

names=(others)
# shellcheck disable=SC2086 # package paths, one per word
go test -race -v $others >"$logs/others" 2>&1 &
pids=($!)

go test -race -c -o "$logs/rules.test" "$rules" || exit 1
group() {
  names+=("$1")
  shift
  (cd mtg/rules && exec "$logs/rules.test" -test.v -test.timeout=10m "$@") >"$logs/${names[${#names[@]} - 1]}" 2>&1 &
  pids+=($!)
}
group rules-a-d -test.run='^Test[A-D]'
group rules-e-o -test.run='^Test[E-O]'
group rules-rest -test.skip='^Test[A-O]'

failed=()
for i in "${!pids[@]}"; do
  if wait "${pids[$i]}"; then
    echo "::group::${names[$i]} passed"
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
done
[ ${#failed[@]} -eq 0 ]
