#!/bin/sh
# Use a private, persistent work directory outside the checkout.
set -eu
cd "$(dirname "$0")"
: "${IOWA_DIR:?set IOWA_DIR to the absolute path of the Iowa Steinway AIFFs}"
work=${1:?supply an absolute work directory under HOME/.cache or /tmp}
case "$work" in
  "$HOME"/.cache/*|/tmp/*) ;;
  *) echo "Use a cache or temp directory outside the checkout" >&2; exit 2 ;;
esac
umask 077
mkdir -p "$work"
export GOMAXPROCS=${GOMAXPROCS:-6}
if [ ! -f "$work/round-00.json" ]; then
  CAMPAIGN_SEED="$work" go test -timeout 90m -count=1 -v -run '^TestCampaignSeed$' .
fi
CAMPAIGN_RUN="$work" go test -timeout 90m -count=1 -v -run '^TestCampaignLoop$' .
go run ../../../cmd/studies prediction campaign-report "$work"
cat "$work/campaign-ledger.csv"
