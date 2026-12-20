#!/bin/sh
# Offline replication. The first directory contains campaign-1 seeds,
# the second receives private checkpoints and numerical reports.
set -eu
cd "$(dirname "$0")/.."
: "${IOWA_DIR:?set IOWA_DIR to the absolute path of the Iowa Steinway AIFFs}"
: "${PNC_DISK2:?set PNC_DISK2 to the absolute path of extracted Disk2}"
base=${1:?supply an absolute first campaign work directory}
work=${2:?supply a distinct absolute identification work directory}
for path in "$base" "$work"; do
  case "$path" in
    "$HOME"/.cache/*|/tmp/*) ;;
    *) echo "Use a private cache or temp directory outside the checkout" >&2; exit 2 ;;
  esac
done
umask 077
mkdir -p "$base" "$work"
if [ "$base" -ef "$work" ]; then echo "Keep the two campaigns separate" >&2; exit 2; fi
export GOMAXPROCS=${GOMAXPROCS:-6}
if [ ! -f "$base/round-00.json" ]; then
  CAMPAIGN_SEED="$base" go test -timeout 90m -count=1 -v -run '^TestCampaignSeed$' .
fi
IDENTIFY_BASE="$base" IDENTIFY_RUN="$work" \
  go test -timeout 45m -count=1 -v -run '^TestIdentification$' .
IDENTIFY_AUDIT="$work" go test -count=1 -v -run '^TestIdentificationAudit$' .
go run ../../../cmd/studies prediction campaign-report "$work"
IDENTIFY_DENSE_SEED="$work" go test -timeout 45m -count=1 -v -run '^TestIdentificationDenseSeed$' .
IDENTIFY_DENSE="$work" go test -count=1 -v -run '^TestIdentificationDense$' .
go run ../../../cmd/studies prediction identification "$work"
cat "$work/campaign-ledger.csv"
