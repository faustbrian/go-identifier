#!/usr/bin/env bash
# Verifies module integrity and the pinned checksums of vendored
# specification vectors and transliteration sources. CI runs it.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export GOWORK=off

sha256() { openssl dgst -sha256 "$1" | awk '{print $NF}'; }

go mod verify
test -z "$(go list -m -f '{{if .Replace}}{{.Path}}{{end}}' all)"
test "$(sha256 typeid/testdata/official/valid.json)" = "af5a9cf2447d757b9354f33861d5d83f4e3244487eac191e37021013ce0c17e3"
test "$(sha256 typeid/testdata/official/invalid.json)" = "b1bf19bd2c922970bbe0381499807d3a0da652abb3da813b9ab75bac7c25217c"
grep -F '// Source-map SHA-256: e089edb1b32df867bf27f3bca224228f49a850a75bfa4f693d293306e83db72c' slug/transliteration_table.go >/dev/null
test "$(sha256 slug/testdata/laravel_english.json)" = "56cc72e173eed7efb6b6ae6f738bcdde075c4f0e66e54190e89fdff40fbc88e9"
awk -F '\t' -f scripts/vector-provenance.awk specification/vector-provenance.tsv
echo "provenance ok"
