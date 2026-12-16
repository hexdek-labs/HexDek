# `internal/hexapi` wall-clock deadline audit (r179)

Context: one unattributed `FAIL github.com/hexdek/hexdek/internal/hexapi 284.343s`
on 2026-12-15, concurrent with a CPU-bound package. The `--- FAIL` line naming
the test was destroyed by piping the run through `tail -8`. Baseline runs are
229–232s, so the failing run was ~23% slower — consistent with CPU contention,
but that is circumstantial, not causal.

## What the retained evidence can and cannot establish

The retained tail was six `spectate-room: teardown sr-test-… (owner/concurrent-N)`
lines, then `FAIL`, then the package summary. Those lines come from
`spectate_rooms.go:191`, driven by `TestRoomManager_TeardownRoom_Concurrent`
(`spectate_rooms_test.go:126`).

- That test has **no wall-clock deadline of any kind** — it is `sync.WaitGroup`
  bounded and structurally cannot time out. It is not the failing test.
- No test in the package calls `t.Parallel()`, so tests run strictly
  sequentially in file-then-declaration order. `log.Printf` writes to the
  binary's stderr and non-verbose per-test failure output is written when the
  test completes, both into the same pipe, so **write order is preserved**.
  That means the `--- FAIL` block was emitted *before* the teardown lines, i.e.
  the failing test declaration precedes `spectate_rooms_test.go`.
- **Caveat that stops this being proof:** the handoff paraphrases the lines as
  "concurrent-0 through concurrent-5", but that test builds its id list by
  ranging a Go map, so the teardown order is randomized per run. Either the
  ordering is a paraphrase, or the lines came from somewhere else and the
  inference does not hold. Treated as suggestive only.

## Site inventory

56 sites matched
`time.After|time.Sleep|time.NewTimer|time.NewTicker|context.WithTimeout|time.Now().Add`
across the package's `_test.go` files, plus 3 hardcoded-duration config sites the
pattern misses (`judge_watchdog_test.go:412,441`, `webhooks_test.go:548`).

### Verdict classes

A deadline that *waits for something to arrive* can flake under load. A deadline
that *asserts nothing arrives within a window* can only ever false-pass under
load, never false-fail. A `time.Sleep` that only advances a clock past a
coarse-resolution boundary is also safe in the failing direction. Those
distinctions drive every verdict below.

---

### WILL FAIL UNDER LOAD — 1 site, proven

**`events_sse_r60_test.go:28-66` — `flushRecorder` / `drainSSEFrames`: an unsynchronized `bytes.Buffer`**

```go
type flushRecorder struct {
    *httptest.ResponseRecorder
    flushed int
    mu      sync.Mutex
}
func (f *flushRecorder) Flush() { f.mu.Lock(); f.flushed++; f.mu.Unlock(); … }
…
func drainSSEFrames(t *testing.T, rec *flushRecorder, want int, timeout time.Duration) []sseFrame {
    for time.Now().Before(deadline) && len(frames) < want {
        body := rec.Body.String()   // test goroutine
```

The mutex guards *only the `flushed` counter*. `rec.Body` is
`httptest.ResponseRecorder`'s unsynchronized `*bytes.Buffer`, and the production
SSE handler runs in a separate goroutine writing into it (via `writeSSE`) while
`drainSSEFrames` reads it with `String()`. This is a genuine data race, not a
timing assumption, and it is not merely a detector complaint: a `String()`
racing a `grow()` can copy from a stale backing array, so the test can read
truncated or torn frame data and then fail its parse-and-count assertions.

This is not a style nit. The sibling SSE recorder in the same package
(`showmatch_tournament_endpoint_r60_test.go:383`, `sseRecorder`) locks its buffer
on *both* `Write` and `body()`, with a doc comment saying "the mutex keeps the
io.Writer race-free". One author got it right and the other did not.

**Proven, not inferred.** `go test -race` fails all six `flushRecorder` tests
deterministically, with the race report naming exactly this pair:

```
Write at 0x00c0006de120 by goroutine 43:
  bytes.(*Buffer).grow() … hexapi.writeSSE() showmatch.go:4686
  hexapi.(*EventStreamHandler).serve() events_sse_r60.go:117
Previous read at 0x00c0006de120 by goroutine 42:
  bytes.(*Buffer).String() … hexapi.drainSSEFrames() events_sse_r60_test.go:58
```

Two independent runs agree (run C: 8 failures / 35 race reports over 25
iterations of the WS+SSE subset; run D: the same 6 tests / 33 race reports on a
full single-pass package run). It is also the **only** data race in the package.

**Verdict: will fail under load — and is unsound independent of load.**

### TIGHT BUT DEFENSIBLE

Two sites I initially graded "will fail under load" and then **measured**. Both
verdicts were wrong and are corrected here; the reasoning that produced them
(the mechanism is real) was not enough, because neither accounted for how much
margin the budget actually has.

- **`events_ws_test.go:91` — `TestEventsWS_SubscribeFilter_NarrowsStream`.**
  A bare `time.Sleep(100 * time.Millisecond)` with the comment "50ms is plenty",
  waiting for the handler's reader goroutine to apply a `subscribe()` filter,
  followed by an *order-dependent* assertion: if the filter has not landed, the
  `game.end` publish is delivered and the test fails with `expected only
  gauntlet.progress, got "game.end"`. The mechanism is real. But a 60-trial
  probe at `GOMAXPROCS=1` on a box at load average 29 measured a **worst-case
  filter-apply latency of 2.53ms against the 100ms budget — a 40x margin**.
  Corrected verdict: tight but defensible. Still worth converting to a
  condition wait (done — see Changes), because the conversion costs nothing and
  the file already contains the right helper shape.
- **`judge_watchdog_test.go:441` — `TestJudgeWatchdog_LivenessFinishDisarmsTimer`.**
  `beginGame` arms a real `time.AfterFunc(80ms)` at `judge_watchdog.go:251`; the
  test then does real work (`gameengine.NewGameState`) before `Finish` stops it.
  If the window exceeds 80ms the timer fires and the test fails reporting a hang
  that did not happen — a budget racing the test's own setup. A 300-trial probe
  measured a **worst-case `beginGame`→`Finish` window of 15.47ms against the
  80ms budget — a 5x margin**, and 400 iterations of the test itself at
  `GOMAXPROCS=1` under load produced 0 failures. Corrected verdict: tight but
  defensible. Left unchanged; shrinking real margin to chase an unproven theory
  would be worse than the status quo. Its sibling at :412 uses a 50ms budget but
  *wants* the timer to fire and polls up to 3s, so it is safe in the failing
  direction.


- **`tournament_stream_r60_test.go:335`** — `time.Sleep(50ms)` "to ensure the
  subscriber is registered" before `Broadcast`. Verified unnecessary:
  `tournament_stream_r60.go:252` calls `Subscribe` *before* the status event is
  written at :264, with a comment saying it is ordered that way precisely to
  close this race. The test has already read the status frame, so registration
  is guaranteed. Harmless, but it misleads the next reader into thinking the
  ordering is unguaranteed. **Sound, but redundant.**
- **`tournament_stream_r60_test.go:414` (`readSSEEvent`)** — the 3s `deadline` is
  only checked at the *top* of the loop; `r.ReadString('\n')` inside has no read
  deadline, so the helper can block well past 3s (until the handler's 15s
  `SSEKeepaliveInterval` ping) before noticing. The deadline is decorative.
  Not itself a false-failure source, but it converts any upstream miss into a
  ~15s hang plus a confusing "want match, got \"\"" message.
- **`health_r60_test.go:186-200`** — rewinds global `startedAt` 30s and asserts
  `28 <= uptime_sec <= 35`. 5s of upward slack on a trivial handler; the global
  is restored by `defer` and no test runs in parallel. Fine.
- **`snapshot_cache_r60_test.go:135`** — asserts the stored `unixepoch()` version
  is within `now ± 5` seconds. 5s of slack around a single SQLite insert.
- **`event_bus_test.go:212` (`TestEventBus_ConcurrentPublishersAndSubscribers`)**
  — 2s for *any one* of 400 already-completed publishes to be readable off a
  2048-deep buffer. The `wg.Wait()` precedes it, so the events are already in
  the channel; the deadline bounds a non-blocking read.
- **`tournament_stream_r60_test.go:125-131`** — the drain loop accepts
  "1–32 buffered events", and `select` picks uniformly at random when both
  `sub.ch` and the 50ms timer are ready, so load can truncate the count early.
  The assertion is loose enough to absorb that. Defensible *because* the
  assertion is weak — see "what this can no longer catch" below.

### SOUND

- **All 2s `time.After` guards on handler-goroutine exit after `cancel()`**
  (`events_sse_r60_test.go:451`, `showmatch_tournament_endpoint_r60_test.go:481,525,580`,
  `deck_events_cors_r60_test.go:60,126`, `tournament_stream_r60_test.go:306`).
  These bound a goroutine-leak assertion. 2s for a context-cancel to propagate is
  generous, and the alternative (no bound) is a hung test binary.
- **All `waitFor*` condition-poll helpers** — `waitForSubscribers`
  (`events_ws_test.go:350`), `waitForConnections` (:365), `drainSSEFrames`'s loop
  shape, `awaitSSEFrame` (`showmatch_tournament_endpoint_r60_test.go:413`),
  `waitForGauntletStatus` (`showmatch_gauntlet_refund_r60_test.go:305`),
  `readNextNonPing` (`graphql_subscriptions_test.go:106`). These are the correct
  pattern: poll a condition, time out only as a backstop. `waitForGauntletStatus`
  is the best of them — on timeout it `t.Logf`s and continues rather than failing,
  because the wait is politeness, not an assertion.
- **All negative-assertion windows** — `events_ws_test.go:106` (200ms: nothing
  else arrives), `events_sse_r60_test.go:247` (100ms: no second frame),
  `tournament_stream_r60_test.go:64,151` (50ms: isolation / post-unsubscribe
  silence). Load can only make these *more* likely to pass. They are weak
  assertions by construction, but they cannot produce the observed signature.
- **All TTL/clock-tick sleeps** — `game_replay_cache_r60_test.go:76,162`,
  `game_summary_pdf_cache_r60_test.go:88,226`, `snapshot_cache_r60_test.go:140,230`
  (`time.Sleep(time.Second + 100ms)` to let second-resolution `unixepoch()`
  advance). Sleeping *longer* than intended still satisfies "the clock ticked".
- **`ratelimit_test.go:194`** and the feedback limiter tests — `NewRateLimiter(3, 1.0/60.0)`
  needs 60 seconds to refill a single token, so a slow burst loop cannot
  accidentally refill. Comfortably sound.
- **`webhooks_retry_test.go:400-406`** — asserts `elapsed >= 90ms`. Load makes
  elapsed *larger*, so this is sound in the failing direction. Retry-policy
  tests use table-driven `backoffFor(n)` arithmetic, not wall clock.
- **`graphql_subscriptions*`, all 2s read deadlines** — the server keepalive is
  `graphqlSubscriptionsKeepalive = 30s`, so server pings cannot consume a 2s
  window, and the loops explicitly `continue` past pings anyway.
- **`judge_watchdog_test.go:330-390`** (the sampling-overhead tier benchmark) —
  measures and `t.Logf`s per-game cost across three tiers but makes **no timing
  assertion at all**. It is the package's main CPU cost (full 60-turn games ×3
  tiers) and the most likely reason the run takes 230s+, but it cannot fail on
  timing. Worth noting because it is the obvious suspect and is innocent.
- **`spectate_rooms_test.go` in its entirety** — no deadlines; `WaitGroup`-bounded.

---

## Reproduction attempts

All output captured to files under `flakeruns/`; nothing piped through
`tail`/`head`. Machine: 10 cores, load average 29–34 throughout (other
`go test` processes already saturating the box), Go 1.26.3.

| Run | Conditions | Result |
|-----|-----------|--------|
| A | full package, `-count=3`, `GOMAXPROCS=2` | 3243 tests, **0 failures** (1056s) |
| B | WS/SSE/bus/broadcaster subset, `-count=40`, `GOMAXPROCS=1` | 1320 tests, **0 failures** (68s) |
| C | same subset, **`-race`**, `-count=25`, `GOMAXPROCS=1` | **8 failures, 35 data races** — all `TestEventStreamSSE_*` |
| D | full package, **`-race`**, `-count=1` | **6 failures, 33 data races** — the same 6 tests, no other race in the package |
| E | `TestJudgeWatchdog_Liveness*`, `-count=400`, `GOMAXPROCS=1` | 1200 tests, **0 failures** |
| F | `TestEventStreamSSE_*`, `-race`, `-count=30`, **after the fix** | 240 tests, **0 failures, 0 races** |
| G | `TestEventsWS|TestTournamentStream|TestMatchBroadcaster`, `-race`, `-count=30`, **after the fix** | 480 tests, **0 failures, 0 races** |

Plus two calibration probes (temporary test files, since removed) measuring the
actual margin on the two budgets graded above.

**The original 2026-12-15 failure was NOT reproduced.** Zero failures in 3
additional full-package iterations plus the 4 clean runs already on record, in a
non-`-race` build — which is the configuration the original failure occurred in.
The `flushRecorder` race is a proven defect and a *plausible* cause of that
failure (it can corrupt the exact body reads those tests assert on), but no
observed non-`-race` failure has been attributed to it, and I am not claiming
the attribution. A race that is 100% reproducible under `-race` and apparently
rare without it is consistent with the one-in-many signature, and that is as far
as the evidence goes.

### Non-deadline hypotheses checked and ruled out

- **SQLite `SQLITE_BUSY` under I/O contention.** Test DBs are opened with a bare
  `sql.Open("sqlite", path)` — no `busy_timeout`, unlike production
  (`internal/db/sqlite.go:27` sets 5000ms), so default `busy_timeout=0` would
  return `SQLITE_BUSY` immediately on any concurrent access. **Ruled out:** no
  test in the package both opens a DB and spawns a goroutine, so there is no
  concurrency to contend, and each test gets its own `t.TempDir()` file.
- **Map-iteration nondeterminism** (the failure mode behind the repo's months-long
  `TestLord_Morophon` flake). Checked; the only map-order dependence is the
  teardown ordering in `TestRoomManager_TeardownRoom_Concurrent`, which affects
  only log line order, not an assertion.
- **Test interference via globals.** `health_r60_test.go:186` (`startedAt`) and
  `:208` (`Version`) mutate package globals, but both restore via `defer` and no
  test calls `t.Parallel()`.

## Changes

All in test files. No production bug found — the one production-adjacent
finding (`writeSSE` writing to a recorder a test reads concurrently) is the
test's synchronization failure, not the handler's.

1. **`events_sse_r60_test.go`** — gave `flushRecorder` a `Write` override and a
   `body()` accessor that take the same mutex, mirroring `sseRecorder`; routed
   the concurrent reads through `body()`. The only genuinely concurrent read was
   `drainSSEFrames` at :58; the rest already ran after `<-done` and were
   converted for consistency. *Can no longer catch:* **nothing.** No assertion
   was relaxed, no timeout changed. This strictly adds synchronization.
2. **`events_ws_test.go`** — replaced the blind `time.Sleep(100ms)` with a new
   `waitForSubscriberFilter` helper that polls until the subscriber accepts
   `gauntlet.progress` and rejects `game.end`, with a 2s backstop that
   `t.Fatalf`s. *Can no longer catch:* **nothing, and it catches strictly more.**
   The old code would silently proceed on a slow filter and then fail with a
   confusing "wrong event type"; the new code fails with "the filter was never
   applied", and the ordering assertion that follows is unchanged. It is also
   ~40x faster in the common case.
3. **`tournament_stream_r60_test.go`** — deleted the redundant
   `time.Sleep(50ms)` before `Broadcast`, replacing it with a comment citing the
   `Subscribe`-before-status ordering at `tournament_stream_r60.go:252` that
   makes it unnecessary. *Can no longer catch:* **nothing.** Having already read
   the status frame proves registration; the sleep was bounding a race the
   production code explicitly closes.

### Deliberately NOT changed

- The two measured-margin budgets above. Inflating them would trade a 5–40x
  margin for a slower test and no proven gain.
- **`tournament_stream_r60_test.go:414` (`readSSEEvent`)** — its 3s `deadline` is
  only checked at the *top* of the loop while `r.ReadString('\n')` inside has no
  read deadline, so the helper can block well past 3s (until the handler's 15s
  `SSEKeepaliveInterval` ping) before noticing. The deadline is decorative. This
  cannot cause a false failure on its own; it only turns an upstream miss into a
  ~15s hang and a confusing `want match, got ""`. Filed rather than fixed —
  plumbing a real read deadline is a behaviour change to a passing helper.
- **`tournament_stream_r60_test.go:125-131`** — the drain loop accepts "1–32
  buffered events" because `select` picks uniformly at random when both `sub.ch`
  and the 50ms timer are ready, so load can truncate the count. It is defensible
  only *because* the assertion is weak: it cannot distinguish a 32-deep buffer
  from a 1-deep one, so a regression shrinking the buffer by 31 would pass. Worth
  knowing, but tightening it is a separate decision from this flake hunt.

## Separate finding: the test suite dirties a tracked file on every run

Not a flake cause, but found while confirming the change scope and worth fixing
on its own. After any `go test ./internal/hexapi/` run, `git status` shows:

```
 M internal/hexapi/samples.jsonl      (+3676 lines in one run)
```

`Showmatch.trainingDir` defaults to `"data/training"` via the constructor
(`showmatch.go:709`), but 67 sites in the package's tests build `&Showmatch{...}`
as a **struct literal**, leaving `trainingDir` as the zero value `""`. The
training-sample emitters then write to `filepath.Join("", "samples.jsonl")` =
`"samples.jsonl"`, and because `go test` runs with the package directory as its
working directory, that lands on `internal/hexapi/samples.jsonl` — which is
itself a **tracked file**, committed by accident in `f7597642` (a perf commit
about the orphan-sweep id set).

Consequences: the file grows by thousands of lines per test run, every developer
who runs the package tests gets a spurious multi-thousand-line diff, and the
next unrelated commit that stages broadly will sweep it in again — which is
presumably how it got committed the first time.

Fix candidates: `git rm --cached internal/hexapi/samples.jsonl` plus a gitignore
entry, and/or have the sample emitters no-op when `trainingDir == ""` so a
zero-value `Showmatch` never writes to the working directory. The second is the
real fix — a zero-value struct writing into the source tree is a trap for any
future test.

Reverted in this worktree (`git checkout -- internal/hexapi/samples.jsonl`); not
otherwise addressed, since it is outside this ticket.
