# MAS rules boards (third-party data)

`rules.json` is the rules test of **MAS: a benchmark for MTG Commander game engines**,
Copyright 2026 Wylie Conlon, from https://github.com/wylieconlon/mas-benchmark
(`boards/rules.json` at commit `a09bdecbe491442e3181e3597cc7a411872bb95f`,
sha256 `363db77bed4cb006cb0607ef01b4c1c5ca5a0a44aa15b947be2951eb9d4ebecd`).

`plays.json` is the decision test of the same benchmark (`boards/plays.json` at commit
`33de8071fb2696dc331e4fffb248e8406a84d22f`, sha256
`a54a7f8cb72145c39f19dbf194180c6a377a0742149db8fb3c93110b6e5ee571`), copied unchanged.
In it the seat named by `decides` is played by HexDek's own player; `plays-pass-list.txt`
holds the boards it gets right, and `ci-plays-ast-sample.jsonl` / `ci-plays-oracle-sample.json`
are the card rows those boards need.

The boards are licensed under the Creative Commons Attribution 4.0 International
license (CC BY 4.0, https://creativecommons.org/licenses/by/4.0/). The file is copied
unchanged. It is data: nothing in it is run, and its text (`why`, `choices`, ...) is
only read by the harness in `internal/masbench`.

`ci-ast-sample.jsonl` and `ci-oracle-sample.json` are HexDek's own corpus rows (and the
matching Scryfall oracle entries) for the cards these boards and the hold-out boards in
`data/ourboards` use, so CI can run the
boards without the full data files. Regenerate them with

    go run ./cmd/hexdek-mas --boards data/mas-benchmark/rules.json,data/ourboards/rules.json \
        --ast data/rules/ast_dataset.jsonl --oracle data/rules/oracle-cards.json \
        --write-sample /tmp/mas-sample

and copy `ast.jsonl` / `oracle.json` over the two files.

Run the boards:

    go run ./cmd/hexdek-mas --ast data/mas-benchmark/ci-ast-sample.jsonl \
        --oracle data/mas-benchmark/ci-oracle-sample.json --md report.md
