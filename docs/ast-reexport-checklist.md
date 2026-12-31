# AST re-export checklist

The engine reads cards from `data/rules/ast_dataset.jsonl`, written by the
Python exporter (`scripts/export_ast_dataset.py` through `scripts/parser.py`;
`cmd/hexdek-thor` is not the parser). A re-export changes what every card
does in games, so a candidate dataset goes through these steps before it
replaces the live one. The deploy itself stays with the coordinator.

## 1. Build the candidate

```bash
python3 -I scripts/export_ast_dataset.py        # writes data/rules/ast_dataset.jsonl
cp data/rules/ast_dataset.jsonl /tmp/candidate_ast_dataset.jsonl
```

Keep the current live dataset as the comparison base (on the server it is
the file the running build loads).

## 2. What does the engine read before that it cannot read now?

```bash
go run ./cmd/hexdek-astdiff --old <current_ast_dataset.jsonl> --new /tmp/candidate_ast_dataset.jsonl
```

`hexdek-astdiff` lists every card where a shape the engine consumes in the
current data (a mana grant, a typed spell body, a keyword, a trigger or an
activated ability by effect kind, a structured static) is missing from the
candidate, grouped by feature. Exit status 1 means some card lost
something; `--max-lost N` accepts a reviewed number.

Every lost feature is either fixed first (an exporter fix, or an
`internal/astload` pass that reads the new shape) or listed and accepted
in the deploy note. Example: the 2026-12-29 re-export turned quoted mana
grants ("Lands you control have '{T}: Add one mana of any color.'") into
shapes the grant reader did not take, and 45 cards lost their mana until
#1996 / #1997.

One loss is expected and needs no fix: `spell_body` on a permanent card
(a creature, artifact, enchantment, land or planeswalker). An exporter
change that types a leftover static (an untyped `parsed_tail` becoming a
`typed_spell_effect`, a trigger or a structured static) moves the text
out of the shape astdiff counts as a spell body. Permanents have no spell
body to run, so check that the card's ability is still there in its new
shape (the candidate row, or a hexdek-mas / unit test that uses it) and
list the count in the deploy note. A `spell_body` loss on an instant or
sorcery is a real loss.

## 3. Benchmark and judge on the candidate

```bash
go run ./cmd/hexdek-mas --boards data/mas-benchmark/rules.json --ast /tmp/candidate_ast_dataset.jsonl --oracle data/rules/oracle-cards.json
go run ./cmd/hexdek-mas --boards data/ourboards/rules.json     --ast /tmp/candidate_ast_dataset.jsonl --oracle data/rules/oracle-cards.json
go run ./cmd/hexdek-judge --run --games 150 --seed 7 --ast /tmp/candidate_ast_dataset.jsonl --oracle data/rules/oracle-cards.json
```

Compare each against the same commands on the current dataset. A board
that goes RIGHT -> WRONG or a new judge fingerprint is investigated before
the swap: it is either a real engine gap the new data exposes (fix it) or
a judge / validator expectation the new parse breaks (fix the check).

## 4. Exporter changes

An exporter-only PR (no Go code) can be merged by its author once its own
script test passes locally, the before/after row diff is in the PR body,
the #1948 high-impact gate applies and the output is deterministic. It
reaches prod only through a re-export, which follows this checklist.
