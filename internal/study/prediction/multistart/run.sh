#!/bin/sh
# Run locally from the twelve private Steinway campaign seeds.
# MULTI_FIXED=1 selects the extended run with locked frequency and stretch.
# MULTI_FIXED=regularized adds the mechanical near-tie rule.
# Each treatment requires its own work directory.
set -eu
cd "$(dirname "$0")/.."
: "${IOWA_DIR:?set IOWA_DIR to the absolute path of the Iowa recordings}"
base=${1:?supply an absolute first campaign work directory}
work=${2:?supply a distinct absolute multistart directory}
case "$work" in
  "$HOME"/.cache/*|/tmp/*) ;;
  *) echo "Use a private cache or temp directory outside the checkout" >&2; exit 2 ;;
esac
umask 077
mkdir -p "$work"
if [ "$base" -ef "$work" ]; then echo "Keep the campaigns separate" >&2; exit 2; fi
export MULTI_BASE="$base"
if [ ! -f "$work/input.gob" ]; then
  MULTI_PREPARE="$work" go test -count=1 -run '^TestMultiPrepare$' .
fi
MULTI_TRAIN="$work" go test -timeout 4h -count=1 -v -run '^TestMultiTrain$' .
MULTI_AUDIT="$work" go test -count=1 -v -run '^TestMultiAudit$' .
go run ../../../cmd/studies prediction campaign-report "$work"
if [ -n "${MULTI_FIXED:-}" ]; then
  MULTI_FITS="$work" MULTI_PEAKS="$work" go test -count=1 -v -run '^TestMultiPeaks$' .
fi
go run ../../../cmd/studies prediction multistart "$work"
