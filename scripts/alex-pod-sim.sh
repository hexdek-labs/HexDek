#!/bin/bash
# Win rate per pod deck, run in the hexdek-dev Docker container (Git Bash).
#   scripts/alex-pod-sim.sh rates [games per table] [seed]   all 15 four-deck tables
#   scripts/alex-pod-sim.sh log deckA,deckB,deckC,deckD [seed]   one game, readable log
# PLAN=0 turns the deck plans off, RULES=0 the table rules.
set -eo pipefail
cd "$(dirname "$0")/.."
. scripts/alex-pod-lib.sh
seed=${3:-42}
flags="--seats 4 --max-turns 200 --seed $seed"
[ "${RULES:-1}" = 1 ] && flags="$flags --table-rules"
[ "${PLAN:-1}" = 1 ] && flags="$flags --deck-plans"
version=$(git rev-parse --short HEAD)
[ -z "$(git status --porcelain -- cmd internal data/decks/alex-pod)" ] || version="$version+uncommitted"
build='go build -o /tmp/alex-pod/sim-bin ./cmd/hexdek-tournament; '
case "$1" in
rates)
  games=${2:-100}
  decks=$(cd data/decks/alex-pod && ls *.txt | sed 's/\.txt$//' | paste -sd,)
  echo "# code=$version decks=$decks table-rules=${RULES:-1} deck-plans=${PLAN:-1} seed=$seed games-per-table=$games"
  send_tree /tmp/alex-pod/sim "set -e; $build /tmp/alex-pod/sim-bin --decks data/decks/alex-pod --round-robin --games $games --workers 10 $flags --report /tmp/alex-pod/report.md 2>/dev/null" ;;
log)
  decks=$(echo "$2" | sed 's#[^,]*#data/decks/alex-pod/&.txt#g')
  mkdir -p data/alex-pod-results
  send_tree /tmp/alex-pod/sim "set -e; $build /tmp/alex-pod/sim-bin --decks $decks --games 1 $flags --log-game /tmp/alex-pod/game.log --report /tmp/alex-pod/report.md >/dev/null 2>&1"
  { echo "# code=$version decks=$2 table-rules=${RULES:-1} deck-plans=${PLAN:-1} seed=$seed"
    docker exec $CONTAINER cat /tmp/alex-pod/game.log; } > data/alex-pod-results/game.log
  echo "data/alex-pod-results/game.log" ;;
*) sed -n 2,5p "$0" ;;
esac
