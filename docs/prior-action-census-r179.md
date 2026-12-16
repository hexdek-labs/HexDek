# `did_prior_action` predecessor census — r179

**Dataset:** `/home/josh/hexdek/data/rules/ast_dataset.jsonl` on `192.168.1.206`
(manifest: `export_date 2026-10-16T09:07:45+0000`, `entry_count 32417`,
`parser_source_hash 72e89f15…`).
**Engine:** worktree `/private/tmp/hexr179-priorsaction`, `origin/main` @ `6190d295`.

---

## 1. Method

1. **Full walk, not a sample.** A Python walker (`python3 -I`, run on .206;
   the 51MB file was never copied) descends every card's `ast`, tracking
   whether the current node is a *direct child of a `Sequence`* and at
   which index. Every node whose `condition.kind == "did_prior_action"`
   is recorded together with its enclosing sequence, its index, and
   `Sequence.items[idx-1]` — the predecessor.
2. **Predecessor labelling.** A typed AST effect node is labelled by its
   `__ast_type__` (`Sacrifice`, `Exile`, …). A bare `Modification` node
   is labelled `Modification:<kind>`, because that `kind` is what the
   engine's `resolveModificationEffect` switch dispatches on.
3. **Implementation verdict.** For each distinct predecessor kind, grep
   `internal/gameengine` for a `case "<kind>":` arm **and read it**. A
   matching arm is *not* evidence of implementation: this repo has a
   43-kind `case` group at `resolve_helpers.go:1837` and a 7-kind group
   at `:2535` whose entire body is a single `gs.LogEvent`. Each arm was
   read and classified MUTATES / LOG ONLY / TEXT-DISPATCH / NO ARM.
4. **Hand spot-check.** 30 nodes sampled (`random.seed(179)`) and
   checked by hand: does the recorded label name the clause that
   actually precedes the "if you do" in the card's printed oracle text?

## 2. Headline numbers

| | |
|---|---|
| `did_prior_action` nodes in the corpus | **191** |
| …that are direct `Sequence` children | **191 / 191** |
| …at sequence index ≥ 1 (i.e. have a predecessor) | **191 / 191** (182 at index 1, 9 at index 2) |
| …with **no** predecessor | **0** |
| distinct predecessor kinds | 28 |
| live grinder evaluations (163,811 games) | 34,609, **all fail-closed before r179** |

The structural precondition holds absolutely: every single node has
exactly one textual predecessor, and it is always a sibling in the same
`Sequence`. Nothing here is blocked on finding the predecessor.

## 3. Full predecessor census

Every one of the 191, by count. No sampling.

| n | predecessor AST node | engine arm verdict | where |
|---:|---|---|---|
| 63 | `Modification:untyped_effect` | **TEXT-DISPATCH** | `resolve_helpers.go:2228` → `resolveResidualByText` |
| 21 | `Modification:conditional_effect` | **TEXT-DISPATCH** | `resolve_helpers.go:2245` → `resolveConditionalEffect` |
| 20 | `Conditional` | **CONTROL FLOW** | `resolve.go` `resolveConditional` |
| 17 | `Modification:cast_trigger_tail` | **LOG ONLY** | `resolve_helpers.go:1837` (43-kind group) |
| 11 | `Sacrifice` | **MUTATES** | `resolve.go` `resolveSacrifice` |
| 9 | `Modification:trigger_clause` | **LOG ONLY** | `resolve_helpers.go:2535` (trigger_fragment group) |
| 6 | `Modification:with_modifier` | **MUTATES** | `resolve_helpers.go:2554` grants keyword / residual |
| 6 | `Exile` | **MUTATES** | `resolve.go` `resolveExile` |
| 6 | `CounterMod` | **MUTATES** | `resolve.go` `resolveCounterMod` |
| 6 | `Discard` | **MUTATES** | `resolve.go` `resolveDiscard` |
| 3 | `Modification:until_duration_effect` | **MUTATES** | `resolve_helpers.go:2851` residual + typed args |
| 3 | `Modification:put_effect` | **MUTATES** | `resolve_helpers.go:2131` moves a card to the battlefield |
| 2 | `TapEffect` | **MUTATES** | `resolve.go` `resolveTap` |
| 2 | `Modification:during_phase_effect` | **MUTATES** | `resolve_helpers.go:3610` phase-gated residual |
| 2 | `Modification:ordinal_trigger_tail` | **LOG ONLY** | `resolve_helpers.go:2535` |
| 2 | `Reanimate` | **MUTATES** | `resolve.go` `resolveReanimate` |
| 1 | `Modification:type_change` | **MUTATES** | `resolve_helpers.go:2755` appends `Card.Types` |
| 1 | `Modification:remove_effect` | **MUTATES** | `resolve_helpers.go:4059` removes counters |
| 1 | `Modification:trigger_tail_fragment` | **LOG ONLY** | `resolve_helpers.go:2535` |
| 1 | `Bounce` | **MUTATES** | `resolve.go` `resolveBounce` |
| 1 | `Modification:put_card_into_hand` | **MUTATES** | `resolve_helpers.go:465` exile/library → hand |
| 1 | `Modification:convert` | **MUTATES** | `resolve_helpers.go:3896` `TransformPermanent` |
| 1 | `Modification:return_effect` | **MUTATES (delegates)** | `resolve_helpers.go:3592` → `ResolveEffect(Bounce{})` |
| 1 | `Modification:tap_untap_effect` | **MUTATES** | `resolve_helpers.go:3735` untaps the source |
| 1 | `Modification:exile_effect` | **MUTATES (delegates)** | `resolve_helpers.go:3361` → `ResolveEffect(Exile{})` |
| 1 | `Modification:collect_evidence_typed` | **NO ARM** | falls to `unhandled_modification_effect` |
| 1 | `Modification:attach_effect` | **MUTATES** | `resolve_helpers.go:3377` sets `AttachedTo` |
| 1 | `Modification:or_dies_trigger_tail` | **LOG ONLY** | `resolve_helpers.go:2535` |

Rolled up:

| arm verdict | nodes |
|---|---:|
| MUTATES (incl. 2 pure delegators) | 56 |
| TEXT-DISPATCH (mutates *iff* the raw text matches a pattern) | 84 |
| LOG ONLY — a `case` arm exists and does nothing but `LogEvent` | 30 |
| CONTROL FLOW (nested `Conditional`) | 20 |
| NO ARM at all | 1 |

**30 of the 191 are the "arm exists, arm is a `LogEvent`" trap** the brief
warned about — `cast_trigger_tail` (17) and the `trigger_fragment` group
(13). A `grep` for `case` would have scored all 30 as implemented.

## 4. The finding the kind-histogram hides

Labelling by AST kind answers "is there code" but not "is there an
action". Classifying the 191 by what the predecessor **text actually
says** gives a different and much more useful partition:

| n | predecessor is really… |
|---:|---|
| **94** | an **optional cost**, not an effect — the clause ends `"…you may pay {4}"`, `"…you may discard a card"`, `"…you may sacrifice this land"`, `"…you may exile it"` (59 are literally `you may pay`, 35 are another `you may <verb>`) |
| **34** | a genuine, typed, engine-native effect (`Sacrifice`, `Exile`, `CounterMod`, `Discard`, `TapEffect`, `Reanimate`, `Bounce`) |
| **20** | a nested `Conditional`, itself almost always wrapping a may-pay |
| **9** | a pure-log trigger fragment |
| **34** | everything else (single-digit `Modification` kinds) |

The 94-node plurality is a **parser misclassification, not an engine
gap**. Genesis is the clean example:

> At the beginning of your upkeep, if this creature is in your graveyard,
> **you may pay {2}{G}**. **If you do**, return target creature card from
> your graveyard to your hand.

`Modification:conditional_effect("if this creature is in your graveyard,
you may pay {2}{G}")` then `Conditional{did_prior_action}`. The correct
condition kind for that gate is **`paid_optional_cost`**, which
`resolveConditional` (`resolve.go`) already pays and branches on via
`resolvePaidOptionalCost` / `payOptionalCost`. The engine has the
machinery; the parser is sending these to the wrong gate.

For those 94 nodes there is **nothing for a success channel to report
on**: the predecessor never pays the cost, so "did the prior action
happen" has no referent. Building a reporting mechanism there would be
reporting on a parse artifact. They are a **parser task**
(`scripts/export_ast_dataset.py`), not an engine task, and they are the
single highest-value follow-up in this area.

## 5. Executable-predecessor count

> Nodes whose predecessor is a typed, engine-native effect whose success
> the engine can state without guessing:

**36 of 191 (18.8%)** — the 34 typed effects, plus the 2 `Modification`
kinds (`exile_effect`, `return_effect`) whose entire arm is a delegation
to a typed resolver.

The 56-node MUTATES bucket is larger, but 20 of those arms mutate
*something* without their mutation being the thing the gate asks about
(`with_modifier` appends a keyword while the text says "you may sacrifice
this land"; `put_effect` moves one arbitrary card where Manabond says
"put **all** land cards"). Reporting success from those would be
confident and wrong, so they stay on the census.

## 6. Hand spot-check

30 nodes, `random.seed(179)`, each checked against the card's printed
oracle text.

**Label error rate: 0 / 30.** In all 30, the recorded predecessor kind
names the clause that genuinely precedes the "if you do".

Two **semantic** caveats found, which the kind label cannot express —
both already excluded from the 36:

- **Mari, the Killing Quill** (`untyped_effect`): the "if you do" belongs
  to a *quoted granted ability* nested inside the predecessor's own text,
  not to the outer sequence. The sequence pairing itself is bogus.
- **Manabond** (`put_effect`): the arm mutates, but it moves one card
  chosen from exile/hand/library while the card says "put all land cards
  from [your hand] onto the battlefield". Executable ≠ faithful.

The caveat rate on *executability* is therefore 2/30 (6.7%), against
0/30 on labelling.

## 7. Comparison with the pre-registered estimate

The estimate this round was asked to re-derive was: predecessors
"dominated by unimplemented raw-text kinds — `untyped_effect` 63,
`conditional_effect` 21, `cast_trigger_tail` 17 — so only roughly 37 of
the 191 nodes have a predecessor the engine can actually execute."

**That estimate was right, and it was right from a sample.** The full
count reproduces all three figures exactly — 63, 21, 17 — and the
executable count lands at **36 against an estimate of ~37**.

One correction, which does not change the conclusion: `untyped_effect`
and `conditional_effect` are *not* unimplemented. Both arms dispatch to a
text-matching fallback (`resolveResidualByText`,
`resolveConditionalEffect`) that returns a `handled` bool and can mutate
state. They are conditionally implemented, not dead. The genuinely dead
kinds are the 30 LOG ONLY nodes — a group the sampled read did not name.
The direction of the error is harmless: the sample called 84 nodes dead
that are "sometimes alive", and missed 30 that are reliably dead.

## 8. What stays on the census after r179

| nodes | why it stays |
|---:|---|
| 94 | predecessor is an **optional cost**, not an effect — parser task, relabel to `paid_optional_cost` |
| 20 | nested `Conditional` — deliberately reports Unknown (see `NOTES.md`) |
| 30 | pure-log trigger fragments — nothing happened to report |
| 20 | `Modification` arms that mutate something other than what the gate asks |
| 1 | `collect_evidence_typed` — no arm at all |
| **155** | **total still fail-closed and still counted** |

Covered by r179: **36**.
