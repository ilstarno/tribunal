#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail

as_native_path() {
  if [[ "${EXPECTED_GOOS:-}" == windows ]]; then
    cygpath -am "$1"
  else
    realpath -m "$1"
  fi
}

binary="$1"
fixture='tests/testdata/portable-replay.ndjson'
smoke=$(mktemp -d)
trap 'rm -rf "$smoke"' EXIT
baseline="$smoke/baseline [one].ndjson"
current="$smoke/current [two].ndjson"
incomplete="$smoke/incomplete.ndjson"
missing="$smoke/missing.ndjson"
directory="$smoke/checkout"
mkdir "$directory"
printf '%s\n' 'package fixture' > "$directory/plain.go"
"$binary" review "$(as_native_path "$directory")" "$(as_native_path "$baseline")" > "$smoke/review.json"
cp "$fixture" "$current"
head -n 2 "$fixture" > "$incomplete"

run_comparison() {
  local left right
  left=$(as_native_path "$1")
  right=$(as_native_path "$2")
  shift 2
  "${TRIBUNAL_PWSH:-pwsh}" -NoLogo -NoProfile -NonInteractive -File examples/tribunal-review-delta.ps1 \
    -TribunalPath "$(as_native_path "$binary")" -BaselineJournal "$left" -CurrentJournal "$right" "$@"
}

{ cat "$baseline"; printf '\n'; cat "$current"; } |
  "$binary" review-delta > "$smoke/expected"
run_comparison "$baseline" "$current" > "$smoke/report"
cmp "$smoke/expected" "$smoke/report"
grep -Fq 'docs/café sample/資料.txt' "$smoke/report"
cmp "$fixture" "$current"

check_status() {
  local expected="$1" status=0
  shift
  run_comparison "$@" > "$smoke/stdout" 2> "$smoke/stderr" || status=$?
  if [[ "$status" -ne "$expected" ]]; then
    printf 'Expected PowerShell exit %s; got %s.\n' "$expected" "$status" >&2
    return 1
  fi
  test ! -s "$smoke/stdout"
}

check_status 0 "$current" "$current" -MaxCurrentOnly 0
check_status 0 "$baseline" "$current" -MaxCurrentOnly 1
check_status 4 "$baseline" "$current" -MaxCurrentOnly 0
check_status 1 "$baseline" "$incomplete"
check_status 1 "$missing" "$current"
check_status 1 "$baseline" "$directory"
check_status 2 "$baseline" "$current" -MaxCurrentOnly 4294967296
