#!/bin/bash
# Checks an edit before it is committed; the rules are in .claude/rules/alex-pod.md.
#   scripts/alex-pod-check.sh        quick: before every commit
#   scripts/alex-pod-check.sh full   before a push, after a rebase, for a shared fix
set -o pipefail
cd "$(dirname "$0")/.."
. scripts/alex-pod-lib.sh
base=$(git merge-base HEAD upstream/main) || exit 1
bad=0
fail() { echo "FAIL  $*"; bad=1; }

# --- Our own rules -----------------------------------------------------------
zone="internal/gameengine internal/astload internal/deckparser"
added=$( (git diff --name-only --diff-filter=A "$base" -- internal; git ls-files -o --exclude-standard internal) | sort -u)

for f in $added; do
  [ -f "$f" ] || continue
  case "$f" in
  */pod_*) fail "$f: pod code is named alex_pod_*, a card fix is named like HexDek's files" ;;
  internal/gameengine/per_card/*_test.go) ;;
  internal/gameengine/per_card/*) ! grep -q '^func register.*Registry' "$f" || grep -q '// Not shared:' "$f" || fail "$f: a new handler needs a '// Not shared: <why>' comment" ;;
  esac
done
leaks=$(grep -rliE 'alex[-_]?pod' $zone) && fail "strategy code in the rules zone:" $leaks
edited=$(git diff --name-only --diff-filter=MD HEAD -- data/decks/alex-pod)
[ -z "$edited" ] || fail "imported decks never change, import a new one:" $edited

# --- HexDek's checks, four jobs at a time ------------------------------------
gofiles=$( (git diff --name-only --diff-filter=d "$base" -- '*.go'; git ls-files -o --exclude-standard '*.go') | sort -u | tr '\n' ' ')
# HexDek has many unformatted files: only complain about those it had clean.
old=$(git ls-tree -r --name-only "$base" -- $gofiles)
docker start $CONTAINER >/dev/null
git -c core.autocrlf=false archive "$base" $old | docker exec -i $CONTAINER bash -c 'rm -rf /tmp/alex-pod/base; mkdir -p /tmp/alex-pod/base; tar x -C /tmp/alex-pod/base'
send_tree /tmp/alex-pod/check '
export GOMAXPROCS=4 GOFILES=$2 LOGS=/tmp/alex-pod/check-logs
rm -rf $LOGS; mkdir -p $LOGS /tmp/fable-review # two HexDek audits write there
job() {
  t="go test -count=1 -timeout 900s"
  case $1 in
  lint) u=$(gofmt -l $GOFILES | grep -vxF "$(cd /tmp/alex-pod/base && gofmt -l .)" | tr "\n" " "); [ -z "$u" ] || echo "not gofmt-ed: $u"; go build ./... && go vet ./... && [ -z "$u" ] ;;
  engine) $t ./internal/gameengine/... ./internal/astload/... ./internal/deckparser/... ;;
  tournament) $t ./internal/tournament/... ;;
  ai) $t ./internal/hat/... ./internal/crcite/... ./cmd/hexdek-tape/... ./cmd/hexdek-tournament/... ;;
  hexapi) $t ./internal/hexapi/... ;;
  rest) $t -p 2 $(go list ./... | grep -vE "internal/(gameengine|astload|deckparser|tournament|hat|crcite|hexapi)(/|$)|cmd/hexdek-(tape|tournament)$") ;;
  judge) go run ./cmd/hexdek-judge --run --ast data/judge/ci-ast-sample.jsonl --oracle data/judge/ci-oracle-sample.json --games 300 --seed 42 --baseline data/judge/judge-baseline.json ;;
  loki) go run ./cmd/hexdek-loki/ --games 500 --seed 41 ;;
  esac
}
run() {
  start=$SECONDS; log=$LOGS/$1.log; job $1 >$log 2>&1; code=$?
  # These fail in HexDek itself, the last one now and then.
  known="TestSaturationFloor_NoHighSignalFindings|TestSetupCondition_LifeDeltaThreshold_AliasesToLifeThreshold|TestFindStale_DetectsUpstreamChange"
  new=$(grep -E "^--- FAIL" $log | grep -vE "$known")
  if [ $code != 0 ] && [ -z "$new" ] && grep -qE "^--- FAIL" $log && ! grep -qE "^panic:|build failed|setup failed|signal: |test timed out" $log; then code=0; fi
  [ $1 != loki ] || ! grep -qE "(crashes|violations): +[1-9]" $log || code=1
  if [ $code = 0 ]; then echo "ok    $1 ($((SECONDS-start))s)"; else
    echo "FAIL  $1 ($((SECONDS-start))s), log in the container: $log"
    grep -E "^--- FAIL|^panic:|build failed|not gofmt-ed|^vet:|\.go:[0-9]+:[0-9]+:|NEW  |absent from|test timed out|crashes: +[1-9]|violations: +[1-9]" $log | grep -vE "$known" | head -15 | sed "s/^/        /"
  fi
  return $code
}
export -f job run
jobs="tournament engine ai lint"; [ "$1" != full ] || jobs="rest hexapi $jobs judge loki"
printf "%s\n" $jobs | xargs -P 4 -I{} bash -c "run {}"' "${1:-quick}" "$gofiles" || bad=1
[ $bad = 0 ] && echo "All checks passed." || echo "Not ready to commit."
exit $bad
