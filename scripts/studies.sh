# Source from a driver: . studies.sh DIR
# Builds the study tool (cmd/studies) in the scratch directory DIR, unless
# STUDIES already names one, and exports its path as STUDIES.
if [[ -z ${STUDIES:-} ]]; then
  mkdir -p "$1"
  STUDIES=$(realpath "$1")/studies
  (cd "$(dirname "${BASH_SOURCE[0]:-$0}")/.." && go build -o "$STUDIES" ./cmd/studies)
fi
export STUDIES
