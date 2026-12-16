#!/usr/bin/env bash
set -euo pipefail
s=$(realpath "$(dirname "$0")")
d=$(mktemp -d "$HOME/.cache/mx100a-listen.XXXXXXXX")
trap 'rm -rf -- "$d"' EXIT
export MX_BANK="${1:-$s/modal.json.gz}" MX_AUDIO="$d/prelude.f32" GOTMPDIR="$d"
printf '{"Replace":{"%s/piano/mx100a_test.go":"%s/listen_test.go.in"}}' "$PWD" "$s" > "$d/overlay.json"
go test -overlay="$d/overlay.json" -count=1 -run '^TestMX100A$' -v ./piano
ffmpeg -v error -n -f f32le -ar 48000 -ac 2 -i "$MX_AUDIO" -af loudnorm=I=-17.6:TP=-2:LRA=11 -ar 48000 -b:a 256k "${2:-out/mx100a-modal.mp3}"
