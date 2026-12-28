# Hold-out rules boards

HexDek's own rules boards, in the same JSON format as the mas-benchmark rules boards
(`data/mas-benchmark/`), run by the same harness (`internal/masbench`, `cmd/hexdek-mas`).
They are our work, MIT like the rest of the repository.

They exist to catch overfitting. Each board is written from the Comprehensive Rules text
(the `rules` field names the sections, checked against `data/rules/`) and uses cards the
benchmark's boards don't use. They cover the same areas: same-time deaths, lands and
type-changing effects, goad, token and counter doublers, copies, face-down cards,
replacement effects, mid-combat tricks, responses, removal and commander tax.
Report the two sets separately: a public score that rises while this one stays flat means
a fix was fitted to the benchmark rather than to the rules.

`pass-list.txt` lists the boards the engine gets right; `TestHoldoutBoards` fails when one
of them stops being right. The cards they need are in `data/mas-benchmark/ci-*-sample*`.

Run them:

    go run ./cmd/hexdek-mas --boards data/ourboards/rules.json \
        --ast data/mas-benchmark/ci-ast-sample.jsonl --oracle data/mas-benchmark/ci-oracle-sample.json
