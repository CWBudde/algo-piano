#!/usr/bin/env bash
# Run the accepted study configuration in isolation. No production bank writes.
set -euo pipefail
cd "$(dirname "$0")/../../.."
S=scripts/steinway-physical/decay-study
D=$(mktemp -d "$HOME/.cache/dwg-baseline.XXXXXXXX")
trap 'rm -rf -- "$D"' EXIT
export D GOTMPDIR="$D" GOMAXPROCS=3 GOFLAGS=
go build -o "$D/studies" ./cmd/studies
"$D/studies" decay axis "$D" variable
for step in cpu-overlay live-native batch-overlay; do
  "$D/studies" decay "$step" "$D"
done
BATCH=1 "$D/studies" decay live-web "$D"
node "$S/exact.cjs" combined
# Match the strike response used to establish the reference hashes.
for f in data.go dynamics.go; do
  git show "19b74d9:dynamics/$f" > "$D/$f"
done
node "$S/profile_combined.cjs"
node "$S/secondary.cjs"
wat2wasm "$D/secondary.wat" -o "$D/web/filtered.wasm"
GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_secondary.json" -o "$D/web/secondary.wasm" ./cmd/piano-wasm
GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/secondary.json" -o "$D/secondary.test" ./piano
CPU_MODE=batch "$D/secondary.test" -test.run '^TestLive$' -test.v > "$D/secondary.native"
node "$S/live_browser.cjs" --stereo --exact secondary
node <<'JS'
const assert = require('node:assert/strict')
const fs = require('node:fs')
const expected = require('./scripts/steinway-physical/decay-study/results/secondary/hashes.json').secondary
const read = file => fs.readFileSync(process.env.D+'/'+file,'utf8')
const native = read('secondary.native').trim().split('\n')
const web = JSON.parse(read('secondary.stereo.browser'))
assert(native.includes('PASS') && native.includes('stereo,'+expected.nativeStereo))
assert.equal(web.hash,expected.webLeft)
assert.equal(web.rightHash,expected.webRight)
assert.equal(web.calls,5671168)
assert.equal(web.rows.length,11250)
const seconds = native.filter(line=>/^\d+,/.test(line)).map(line=>line.split(',').map(Number))
assert.equal(seconds.length,60)
console.log('Stereo hashes matched for both engines.')
console.log('Native blocks over budget',seconds.reduce((n,r)=>n+r[5],0),'of',60*375)
console.log('Browser callbacks over budget',web.rows.filter(r=>r[0]>16/3).length,'of',web.rows.length)
JS
