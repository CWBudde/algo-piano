#!/usr/bin/env bash
# Build the six sparse study tools from versioned inputs in an empty system cache.
set -euo pipefail
: "${D:?set cache directory}"
case "$D" in /mnt/Projekte/*|[!/]*) echo "Use an absolute system cache path" >&2; exit 1;; esac
base="$D/bootstrap"
here=$(cd "$(dirname "$0")" && pwd)
cd "$here/../.."
mkdir -p "$base"
mkdir "$base/source" "$base/solvers"
git archive e3c02ff | tar -xf - -C "$base/source"
(
  cd "$base/source"
  for step in dwg modal refine balance force polish; do
    python3 "$here/../steinway-physical/full_$step.py"
    case "$step" in
      dwg|balance) continue;;
      modal) dir=bin;;
      refine) dir=extended;;
      *) dir=$step;;
    esac
    D="$base/$dir" bash scripts/steinway-physical/build.sh
  done
)
for f in bin/modal bin bin/seed polish/modal extended force; do
  dest="$base/solvers/${f#bin}"
  mkdir -p "$dest"
  sed '/if n >= 48 && n <= 83 {/,/^\s*}/d;s/ || (first >= 48 && last <= 83)//;s/make(chan bool, 36)/make(chan bool, 32)/' "$base/$f/main.go" > "$dest/main.go"
  cp "$base/$f/overlay.json" "$dest/"
done
SOURCE="$base/source" SOLVERS="$base/solvers" bash "$here/build.sh"
