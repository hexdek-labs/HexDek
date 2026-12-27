# CLAUDE.md — HexDek

## What is HexDek

HexDek is an open-source MTG (Magic: The Gathering) Commander game engine, AI player, and analysis platform. It simulates 4-player Commander games with AI-driven decision-making, deck analysis, and tournament systems.

- **License:** MIT
- **Language:** Go (engine, AI, tools), React/TypeScript (frontend)
- **Module:** `github.com/hexdek/hexdek`

## Verification Discipline — READ BEFORE CITING ANYTHING

> **Rule: research every assumption before confirming it.** Never state a rule
> number, file:line, commit SHA, count, or API behaviour you have not checked
> in the current session. "I believe" and "should be" are not verification.
> If you cannot check it, say you could not check it.

This is not a style preference. On 2026-09-15 an audit of every Comprehensive
Rules citation in the tree found **306 citations naming 83 rule numbers that
exist in no edition of the CR**, plus 122 more that name a real rule which is
not the rule the code is about. None of it was caught for years because
nothing downstream of a comment ever fails.

**The specific failure modes, all observed in this repo:**

1. **Inventing a subrule letter to address one sentence.** The CR keeps a
   keyword's whole definition in one block — suspend is three separate
   abilities inside §702.62a. Code wanting to cite one sentence of it wrote
   §702.62f and §702.62g. 66 citations did this. If you want to cite a
   sentence, cite the subrule that contains it and quote the sentence.

2. **Copying a neighbouring file and not changing the rule number.**
   `keywords_cascade.go` cited §702.84 (Unearth); cascade is §702.85.
   Aftermath cited Embalm's number, madness cited flashback's. This is why
   the errors cluster off-by-one — you copy the file next to the one you want.

3. **Searching by NAME instead of by SHAPE.** "Storied" matched the card
   *Grub, Storied Matriarch*; "warp" matched `registerTimeWarp`; "sneak"
   matched `registerSneakAttack`. Classify a keyword by the engine's naming
   convention (`Has*`/`Apply*`/`Cast*`/`Check*`) or a `case "<kw>"` dispatch,
   never by bare substring. Before declaring a mechanic absent or novel,
   search for its shape — heal was called "novel" when it is §701.69 and
   `DamageReplacements` already existed.

4. **Completing a pattern instead of reading the rule.** `keywords_stubs_tail.go`
   defines a fourth Space Sculptor sector, `SectorDelta`. CR §702.158b lists
   three: alpha, beta, gamma. Alpha/beta/gamma/delta *looks* right. This is the
   same impulse that writes a plausible rule number, and here it reached the
   game state, not just a comment.

5. **A correct citation proves nothing about the code.** Awaken (§702.113) and
   Boast (§702.142) carry accurate CR numbers and have no implementation at
   all — no `case`, no function. Comments and behaviour are not connected in
   either direction unless something enforces it.

**What enforces it now:** `internal/crcite` + `.github/workflows/cr-citations.yml`.
Three gates — dangling rule numbers (hard fail, no baseline), topic mismatches
(shrinking baseline, `mismatch_baseline.txt`), and a text lock over every cited
rule (`text_lock.txt`). Run them with `go test ./internal/crcite/ -count=1`.

**Adopting a new CR edition is a migration, not a refresh.** The August 2026 CR
breaks **zero** of our citations and silently changes the meaning of **29**. It
inserts §704.5w and renumbers nothing, so every letter from `w` on now means
what the previous letter meant. The text lock exists to make that impossible to
land silently, and CI triggers on `data/rules/MagicCompRules-*.txt` so the
edition bump and the citation sweep cannot be separated. **Sweep first, adopt
second.**

## Architecture

```
cmd/                    # Executable entry points
  hexdek-server/      # Main API server (WebSocket game engine + REST API)
  hexdek-freya/       # Deck analysis pipeline (archetype, combos, win lines, roles)
  hexdek-heimdall/    # Post-game analytics + spectator tool
  hexdek-thor/        # Card corpus parser (Scryfall → AST)
  hexdek-import/      # Moxfield deck importer
  hexdek-tournament/  # CLI tournament runner
  hexdek-loki/        # Fuzz tester (random games, crash detection)
  hexdek-judge/       # Rules compliance checker
  hexdek-valkyrie/    # Deck effectiveness ranker
  hexdek-odin/        # Oracle text analyzer
  hexdek-parity/      # Cross-engine parity checker
  dump_drift/           # ELO drift reporter

internal/               # Core packages
  gameengine/           # Rules engine (zones, combat, triggers, SBAs, stack)
  gameast/              # Card AST (parsed oracle text → structured abilities)
  hat/                  # AI player ("YggdrasilHat" — MCTS + heuristics + Freya intelligence)
  analytics/            # Heimdall post-game analytics (card rankings, missed combos, stall detection)
  tournament/           # Tournament runner (round-robin, pool, gauntlet)
  hexapi/               # HTTP/WS API layer
  hub/                  # WebSocket hub for live spectator
  party/                # Game lobby / party system
  auth/                 # Authentication
  db/                   # SQLite persistence (ELO, game history)
  deckparser/           # Deck list parser (text → cards)
  moxfield/             # Moxfield API client
  oracle/               # Scryfall oracle corpus loader
  astload/              # AST dataset loader
  rules/                # Comprehensive Rules text parser
  mana/                 # Mana cost/pool algebra
  shuffle/              # Fisher-Yates shuffle
  trueskill/            # TrueSkill rating system
  ai/                   # LLM integration (Ollama)
  deckid/               # Deck identity hashing
  paritycheck/          # Cross-engine parity utilities
  game/                 # Game state serialization
  ws/                   # WebSocket utilities

hexdek/                 # Frontend (React + Vite)
  src/
    screens/            # Spectator, Decks, Queue, Party screens
    components/         # UI components
  public/

data/
  decks/                # Deck lists (text files)
  rules/                # Scryfall oracle data, AST datasets (gitignored, large)
```

## Tool Suite (Norse Mythology Naming)

| Tool | Purpose | Key Flags |
|------|---------|-----------|
| **Thor** | Parses Scryfall oracle corpus → AST dataset | `--oracle`, `--output` |
| **Odin** | Oracle text analysis and search | `--search`, `--pattern` |
| **Freya** | Deck analysis: archetype, combos, roles, win lines, bracket | `--deck`, `--json`, `--strategy` |
| **Loki** | Fuzz testing: random games looking for crashes | `--games`, `--timeout` |
| **Heimdall** | Post-game analytics + spectator | `--replay`, `--stats` |
| **Valkyrie** | Deck effectiveness ranking via tournament | `--decks`, `--games` |

## AI Architecture: YggdrasilHat

The AI player uses a layered evaluation system:

1. **8 Evaluation Dimensions:** BoardPresence, CardAdvantage, ManaAdvantage, LifeResource, ComboProximity, ThreatExposure, CommanderProgress, GraveyardValue
2. **Archetype-Aware Weights:** Freya provides per-deck MCTS weights (e.g., Combo decks boost ComboProximity to 2.0)
3. **Strategy Profile Bridge:** Freya's analysis (combos, roles, finishers, color demand, value engines) feeds directly into hat decisions
4. **3rd Eye Intelligence:** Opponent tracking (cards seen, perceived archetype, threat assessment)
5. **Budget System:** 0=heuristic, 1-199=evaluator-guided, 200+=rollout. Adaptive degradation on complex boards.
6. **Conviction System:** Concession detection based on relative position tracking

## Common Commands

```bash
# Build everything
go build ./...

# Run tests
go test ./internal/gameengine/... -count=1 -timeout 300s
go test ./internal/hat/... -count=1
go test ./internal/tournament/... -count=1

# Run the server (needs oracle-cards.json in data/rules/)
go run ./cmd/hexdek-server/

# Analyze a deck
go run ./cmd/hexdek-freya/ --deck data/decks/mydeck.txt

# Run a tournament
go run ./cmd/hexdek-tournament/ --decks data/decks/ --games 100

# Cross-compile for DARKSTAR (Linux deployment)
GOOS=linux GOARCH=amd64 go build -o hexdek-server-linux ./cmd/hexdek-server/

# Frontend dev
cd hexdek && npm install && npm run dev

# Frontend build
cd hexdek && VITE_API_URL="" npx vite build
```

## Deployment

- **Engine runs on DARKSTAR** (192.168.1.207:8090) — Ubuntu Linux, Ryzen 9
- **Frontend on MISTY** (192.168.1.200) — behind Caddy at hexdek.dev
- **Deploy script:** `./scripts/deploy.sh [backend|frontend|both]`
- **Manual deploy server:** cross-compile → scp to DARKSTAR → `~/hexdek/start-hexdek.sh` (port 8090)
- **Manual deploy frontend:** `cd hexdek && npm run build` → `rsync --delete hexdek/dist/ josh@...200:~/sites/hexdek/`
- **IMPORTANT:** Frontend source is `hexdek/` (Vite React). Do NOT deploy from any other directory.
- Requires WireGuard VPN when remote: `sudo wg-quick up ~/.config/wireguard/admin-vpn.conf`

## Data Files

Large data files are gitignored and must be fetched locally:
- `data/rules/oracle-cards.json` (163MB) — Scryfall bulk oracle data
- `data/rules/ast_dataset.jsonl` (46MB) — Thor's parsed AST output
- `data/rules/finetune_pairs.jsonl` (56MB) — Training data

Fetch oracle data: `scripts/fetch-oracle.sh`

## Operating Notes (Hex)

> Standing instructions for the agent working this repo. Added 2026-12-14 on wiedeman's call.

- **Model / effort:** the HexDek Discord lane runs `claude-fable-5-2` at effort `high`.
  Set in two places and BOTH are needed — `~/.local/share/botfather/start-hexdek.sh` (`MODEL=`,
  because the `--model` flag overrides settings) and `~/.claude/settings.json` under
  `modelSettings."claude-fable-5-2".effortLevel`. Effort is fixed per session, so a change
  only takes effect on the next lane restart. The sibling `modelSettings."claude-opus-5"`
  entry pins opus-5 to `medium` and will silently override the global `high` if a lane is
  ever switched back to that model.
- **Subagents / fan-out: my discretion.** Authorised 2026-12-14 — no need to ask before
  spawning subagents or a swarm for HexDek work. Judgement still applies: delegate genuinely
  parallel or read-across-many-files work, do small bounded checks inline, and never delegate
  a check that is cheaper to run directly. Brief an agent with the goal, what is already ruled
  out, and the files worth reading — that brief is all the context it gets.
- **CHECK WHICH COMMIT YOU ARE READING BEFORE TRUSTING ANY FILE.** On 2026-12-14 the local
  checkout sat 2,695 commits behind origin/main. One command answers it:
  `git diff --stat origin/main -- <path>`. Do work from a throwaway worktree off `origin/main`.
- **Working tree hygiene for delegated work:** this repo is routinely dirty with in-flight
  work (481 dirty entries on 2026-12-14). Subagents get read-only instructions on the tree,
  scripts go in a scratchpad, and any worktree lives under `/private/tmp`, never inside the
  repo. Commit explicit paths (`git commit -o <paths>`) so another worker's staged changes
  cannot sweep in.
- **Disk is a recurring outage cause, not a one-off.** `~/hexdek/server.log` on .206 reached
  **3.58 GB unrotated** and a full disk killed the production API on 2026-11-19 17:00; the same
  class of failure killed the Discord pusher on 2026-12-01. Check free space before blaming
  code for a process that stopped.
- **Never announce an unverified fix and never give an ETA** in any user-facing room.

## Tracking work

**Bugs, follow-ups and tasks live as GitHub issues in `hexdek-labs/HexDek`**, not in this file.
File an issue (plain-language "TLDR for a non-dev" first, then evidence, repro, suspected cause)
the moment something is found; close it from the PR that fixes it. Do not add log rows or
kanban boards here.

The old Freya kanban and the long Issue Log that used to live in this file were removed on
2026-12-27 (Chairman Mao's call, to cut this file from 420 KB to a working-rules file).
They are not lost: see the last commit that contains them (`git log -S "## Issue Log" -- CLAUDE.md`)
and the tracking issue that links it.

