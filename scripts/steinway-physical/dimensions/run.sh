#!/bin/bash
# Run from the repository root. Only the disposable snapshot is modified.
set -eu
src="$PWD/scripts/steinway-physical/dimensions"
work=$(mktemp -d /tmp/piano-dim.XXXXXXXX)
trap 'rm -rf "$work"' EXIT
. scripts/studies.sh "$work/tool"
git archive 7075db1 | tar -xf - -C "$work"
cd "$work"
cp "$src/dispersion_test.go.in" piano/dispersion_audit_test.go
cp "$src/probe.go.in" probe.go
sed -i '/"github.com\/cwbudde\/algo-piano\/internal\/compact"/d;s/compact.MinNote, compact.MaxNote/21, 108/' internal/webvoice/physical.go
go test ./piano -run '^TestBankDispersionAudit$' -v
go build -o probe probe.go
PIANO_ROOT="$work" "$STUDIES" physical dimensions ./probe
