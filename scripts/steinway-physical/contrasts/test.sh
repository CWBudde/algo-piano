#!/usr/bin/env bash
set -euo pipefail
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
cd "$(dirname "$0")"
sed '/^package main$/a import "math"' coordinates.go.in > "$dir/coordinates.go"
cp coordinates_test.go.in "$dir/coordinates_test.go"
go test "$dir/coordinates.go" "$dir/coordinates_test.go"
