## TLDR for a non-dev

<!-- Plain language: what was wrong for a player, what changes. No file names. -->

## What changed and how it was tested

- [ ] A regression test that **fails on main without the fix** (stub the fix to prove it), using 4 seats where seating matters
- [ ] All three checks green: Hex Judge, engine unit tests + vet, CR citation validity
- [ ] Any CR citation was grepped in `data/rules/` (no guessed rule numbers)

## Shared part, not per-card handler

- [ ] This fixes the **shared part** (one resolver for the game action, parameterized by source, destination, who, amount, duration) and I checked its sibling cards
- [ ] **OR** this adds/changes a `per_card/` handler. Which shared part nearly fits, and why it doesn't:

<!-- A new per_card handler is allowed only for a truly unique ability. The handler count should go down over time. -->

## Stability

- [ ] If this touches copy / token / enter / trigger re-firing: a bounded-time loop test is included
- [ ] No early return before owner/zone bookkeeping in enter paths

🤖 Generated with [Claude Code](https://claude.com/claude-code)
