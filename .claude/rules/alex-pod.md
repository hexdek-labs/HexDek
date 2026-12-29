# Alex's pod simulator

This branch uses HexDek for one thing: controlled simulations of Alex's Commander pod, with three inputs: house rules (table strategy), deck plans (pilot strategy) and deck lists. It is never contributed to HexDek, but it is rebased on `upstream/main` now and then, so stay inside HexDek's architecture and keep the difference small.

`CLAUDE.md` is HexDek's own file: leave it untouched. Its architecture and verification rules apply here. Where it disagrees with this file, this file wins. Its Deployment, Operating Notes and Tracking work sections are about HexDek's own servers, agent and issue tracker, and don't apply; in particular they give no permission to start subagents.

## Which zone does the edit belong to?

| Question | Zone | Where and how |
|---|---|---|
| What does the card say? | Rules | `internal/gameengine`, `internal/astload`, ...; written and named as if HexDek had made it |
| What would any sensible player do, with any deck, at any table? | General AI | next to HexDek's own decision in `internal/hat`; always on |
| How do we play? | Strategy | `internal/hat/alex_pod_*.go`; off unless a flag turns it on |

- Code that mixes zones is split. The rules zone never knows about strategy.
- Everything specific to this pod has `alex-pod` (Go files: `alex_pod_`) in its name or folder. Nothing else does.
- HexDek's AI judges, the house rules limit it, the deck plan chooses within those limits. House rules and deck plans each work without the other.
- Strategy reaches HexDek's code through a few small hooks. A hook asks a general question, never one about a single card.

## Before adding anything

1. Search for what HexDek already has: the whole package, not just the function at hand, and `upstream/main` too. Name the gap that is left. If there is none, don't add it.
2. For a card, count the cards with the same wording in `data/rules/oracle-cards.json` and look for the shared part that nearly fits.
3. Compare an existing `per_card` handler with the real card text before relying on it: HexDek had handlers for Teval, Ashling and Saruman that played made-up abilities.
4. Fix the shared part. A new `per_card` handler is only for an ability that is unique, or whose shared fix is far bigger than these decks need. It gets its own file, named like its neighbours, with a comment `// Not shared: <the shared part considered, and why not>`.
5. A change to how the AI plays has to show its worth in games: the same decks and seed, one difference at a time.

## Working here

- Go runs only in the Docker container `hexdek-dev`; the scripts take care of that.
- `scripts/alex-pod-check.sh` before every commit; add `full` before a push, after a rebase and for a shared fix. Report failures, don't work around them.
- Every fix comes with a test that fails without it. Pod cards are staged in `internal/tournament/alex_pod_scenarios_test.go`.
- `scripts/alex-pod-sim.sh` gives win rates and single game logs. Keep the first line of a result: it says which code, decks, switches and seed it belongs to. A few games per thousand differ between runs with the same seed (HexDek's own trait), so compare win rates, not single games. Read a game log before trusting a surprising win rate.
- Decks in `data/decks/alex-pod/` are import-only: a changed deck is a new file.
- One subject per commit, with the reason in the message. Commit and push to `pod-sim` freely; any other branch or repository only when Alex asks.
