#!/usr/bin/env bash
# Run from the repository root with YAMAHA and KAWAI pointing to prepared src directories.
set -euo pipefail
export GOMAXPROCS=2
: "${YAMAHA:?prepared src}" "${KAWAI:?prepared src}" "${RESULT:?output csv}"
export RESULT YAMAHA KAWAI
src="$PWD/scripts/steinway-physical/decay-study"
tmp=$(mktemp -d "$HOME/.cache/dwg-coupling.XXXXXXXX")
export GOTMPDIR="$tmp"
trap 'rm -rf "$tmp"' EXIT
# Select the full-range fit for isolated notes and hook the unison reflection. The production files stay unchanged.
sed -e "s/p.MinNote < 48 || p.MaxNote > 83/true/" -e '/^func (g .* fittedScatter(/,/^}/ { /g.reflectIncident(cross, bridge, sample, 0)/a\
    if g == primaryAxis { exchangeAxes(g) }
}' piano/fitted.go > "$tmp/fitted.go"
grep -q 'exchangeAxes(g)' "$tmp/fitted.go"
cat "$src/coupling_axis.go.in" >> "$tmp/fitted.go"
cp "$src/coupling_test.go.in" "$tmp/coupling_test.go"
printf '{"Replace":{"%s/piano/fitted.go":"%s/fitted.go","%s/piano/coupling_test.go":"%s/coupling_test.go"}}' "$PWD" "$tmp" "$PWD" "$tmp" > "$tmp/overlay.json"
go test -overlay="$tmp/overlay.json" ./piano -count=1 -timeout=20m -run '^TestCouplingStudy$'
