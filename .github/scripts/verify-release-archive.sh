#!/usr/bin/env bash
# Project: Tribunal contributors
# Author: Indrit Zeqiri

set -euo pipefail
archive="tribunal-${TRIBUNAL_TARGET}.tar.gz"
bin="tribunal${TRIBUNAL_SUFFIX}"
smoke=$(mktemp -d)
trap 'rm -rf "$smoke"' EXIT

cd out
pack() {
  (cd .. && go run ./cmd/tribunal-pack "$TRIBUNAL_TARGET")
}
pack
mv "$archive" "$smoke/first.tar.gz"
pack
cmp "$smoke/first.tar.gz" "$archive"

if command -v sha256sum >/dev/null; then
  checksum=(sha256sum)
else
  checksum=(shasum -a 256)
fi
"${checksum[@]}" "$archive" > "$archive.sha256"
"${checksum[@]}" -c "$archive.sha256"

extracted="$smoke/extracted bundle"
checkout="$smoke/fixture checkout"
mkdir "$extracted" "$checkout"
tar -xzf "$archive" -C "$extracted"
for file in LICENSE README.md THIRD_PARTY_NOTICES; do
  cmp "../$file" "$extracted/$file"
done
cmp "$bin" "$extracted/$bin"
"$extracted/$bin" --help > "$smoke/help.txt"
grep -Fq 'usage: tribunal ' "$smoke/help.txt"
"$extracted/$bin" version > "$smoke/version.json"
revision=$(git rev-parse HEAD)
grep -Fq "\"revision\":\"$revision\"" "$smoke/version.json"
printf '%s\n' 'package fixture' > "$checkout/plain.go"
"$extracted/$bin" review "$checkout" "$smoke/review.ndjson" > "$smoke/report.json"
grep -Fq '"findings":[]' "$smoke/report.json"
"$extracted/$bin" replay < "$smoke/review.ndjson" > "$smoke/replayed.json"
cmp "$smoke/report.json" "$smoke/replayed.json"
