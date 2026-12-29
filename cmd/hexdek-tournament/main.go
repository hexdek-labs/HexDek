// hexdek-tournament — Phase 11 parallel tournament runner CLI.
//
// Runs N games of Magic: The Gathering Commander across a goroutine
// pool, reports winrate by commander, and optionally writes a Markdown
// report. Semantic peer of scripts/gauntlet_poker.py; the Go engine is
// where the 50k-games-per-second performance thesis ships.
//
// Usage:
//
//	hexdek-tournament \
//	    --decks data/decks/cage_match                          # directory of .txt decks
//	    --decks deck1.txt,deck2.txt,deck3.txt,deck4.txt        # or comma-separated paths
//	    --moxfield url1,url2,...                                # fetch decks from Moxfield URLs
//	    --games 1000 \
//	    --seed 42 \
//	    [--seats 4] \
//	    [--workers 0]         # 0 = runtime.NumCPU()
//	    [--hat greedy|poker]  # uniform for every seat (default greedy)
//	    [--matchup]           # show full matchup matrix
//	    [--audit]             # capture event stream for rule auditor
//	    [--report path.md]    # write Markdown summary
//	    [--commander]         # CR §903 mode (default true)
//	    [--ast path]          # override AST dataset path
//
// Default AST dataset path: data/rules/ast_dataset.jsonl.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"runtime"
	rpprof "runtime/pprof"
	"sort"
	"strings"
	"time"

	"github.com/hexdek/hexdek/internal/analytics"
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
	moxfieldfetch "github.com/hexdek/hexdek/internal/moxfield"
	"github.com/hexdek/hexdek/internal/tournament"
)

// checkFreyaData returns true if the deck has Freya analysis data available.
func checkFreyaData(deckPath string) bool {
	dir := filepath.Dir(deckPath)
	base := filepath.Base(deckPath)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	freyaPath := filepath.Join(dir, "freya", base+"_freya.md")
	_, err := os.Stat(freyaPath)
	return err == nil
}

func main() {
	var (
		decksArg    = flag.String("decks", "", "comma-separated deck paths OR a directory of .txt files")
		moxfieldArg = flag.String("moxfield", "", "comma-separated Moxfield URLs to fetch and use as decks")
		games       = flag.Int("games", 100, "number of games to simulate")
		seed        = flag.Int64("seed", 42, "master RNG seed")
		seats       = flag.Int("seats", 4, "seats per game")
		workers     = flag.Int("workers", 0, "goroutine pool size (0 = NumCPU)")
		hatKind     = flag.String("hat", "yggdrasil", "hat policy: yggdrasil (default) | greedy | poker | octo (stress-test)")
		hatBudget     = flag.Int("hat-budget", 50, "yggdrasil budget: 0=heuristic, 1-199=evaluator-guided, 200+=rollout")
		hatTurnBudget = flag.Int("turn-budget", 0, "per-turn eval budget (0=legacy per-action, 100=recommended). Hat allocates evals across decisions within a turn.")
		logGame   = flag.String("log-game", "", "write a readable log of the game to this file (with --games 1)")
		podRules  = flag.Bool("table-rules", false, "yggdrasil: play by the pod's table rules (no early knockouts, spread attacks, ...)")
		deckPlans = flag.Bool("deck-plans", false, "yggdrasil: use the hand-written plan of decks that have one")
		hatNoise      = flag.Float64("hat-noise", 0.2, "gaussian σ on targeting scores (0=deterministic, 0.2=default human-scale fuzz)")
		legacyWeights = flag.Bool("legacy-hat-weights", false, "force midrange eval weights for every archetype (pre-b0b6db4 baseline for A/B winrate comparisons)")
		applyFeedback = flag.String("apply-feedback", "", "path to a Heimdall feedback JSON (or directory containing heimdall_feedback.json); loaded via hat.SetActiveFeedback before games begin. Closes the Heimdall → hat learning loop. See docs/heimdall-hat-self-tune-r60.md.")
		feedbackOut   = flag.String("feedback-out", "", "directory to write heimdall_feedback.json after the gauntlet completes; computed from result.Analyses via analytics.ComputeWeightDeltas. Feeds the NEXT gauntlet's --apply-feedback.")
		feedbackPolicy = flag.String("feedback-policy", "direct", "policy when consuming --apply-feedback: direct | confidence-weighted | advisory | skip")
		evidencePath  = flag.String("event-jsonl", "", "write per-game event evidence for a fixed pod")
		resultJSON    = flag.String("result-json", "", "write the canonical TournamentResult JSON to this path (used by scripts/self-tune-loop.sh to diff gauntlets)")
		matchup     = flag.Bool("matchup", false, "show full matchup matrix in output")
		audit       = flag.Bool("audit", false, "capture full event stream")
		reportPath  = flag.String("report", "data/rules/go_tournament_report.md", "markdown report output path")
		commander   = flag.Bool("commander", true, "enable commander format (CR §903)")
		astPath     = flag.String("ast", "data/rules/ast_dataset.jsonl", "AST dataset JSONL path")
		oraclePath  = flag.String("oracle", "data/rules/oracle-cards.json", "Scryfall oracle-cards.json for P/T supplement")
		maxTurns    = flag.Int("max-turns", 0, "max turns per game (0 = default 80)")
		gameTimeout = flag.Int("game-timeout", 0, "per-game wall-clock timeout in seconds (0 = default 180)")
		roundRobin  = flag.Bool("round-robin", false, "round-robin: every C(N,seats) combination plays --games games")
		poolMode    = flag.Bool("pool", false, "pool mode: each game picks --seats random decks from the full pool (bug hunting)")
		lazyPool    = flag.Bool("lazy-pool", false, "lazy pool: like --pool but loads decks on demand (low memory for large pools)")
		pprofFlag     = flag.Bool("pprof", false, "enable pprof profiling (HTTP :6060 + heap dump after first game)")
		progressEvery = flag.Int("progress-every", 0, "log progress every N games (0 = auto)")
		// Rollback safety net for --apply-feedback (PR #965's closed-loop
		// integration). Captures pre-feedback win rate, compares against
		// post-gauntlet observed rate; if the drop exceeds the threshold
		// the feedback is auto-marked as rejected (sidecar at
		// <feedbackPath>.rejected) so the NEXT --apply-feedback invocation
		// with the same path skips the bad attribution. See internal/hat/
		// heimdall_feedback.go ShouldRollback / MarkFeedbackRejected.
		baselineWinRate    = flag.Float64("baseline-winrate", 0, "baseline win rate (fraction in [0,1]) for the rollback safety net. When supplied alongside --apply-feedback, the runner compares post-gauntlet aggregate win rate against this baseline; if dropped > --rollback-threshold, the feedback is auto-rejected via a sidecar marker and the active overlay is reset. 0 disables the rollback gate.")
		rollbackThreshold  = flag.Float64("rollback-threshold", 0.05, "max allowed win-rate drop in fractional points before --apply-feedback is rolled back. Default 0.05 (5pp). 0 disables the gate even when --baseline-winrate is supplied.")
	)
	flag.Parse()
	if *evidencePath != "" && (*poolMode || *lazyPool || *roundRobin) {
		log.Fatal("--event-jsonl requires a fixed pod")
	}

	if *legacyWeights {
		hat.LegacyMidrangeOnly = true
		log.Printf("  legacy-hat-weights: ON — all archetypes forced to midrange profile")
	}

	// Heimdall → hat closed-loop integration. When --apply-feedback is
	// set, load the feedback JSON (file or directory containing the
	// canonical heimdall_feedback.json) and install it as the active
	// overlay via hat.SetActiveFeedback BEFORE any evaluator is built.
	// Tests: internal/hat/heimdall_feedback_apply_test.go pin the
	// overlay semantics; this is the gauntlet-side ingress wiring.
	// feedbackApplied tracks whether SetActiveFeedback succeeded so the
	// post-gauntlet rollback gate knows whether there's anything to
	// roll back. Stays false on rejected/missing/empty feedback paths.
	feedbackApplied := false
	if *applyFeedback != "" && hat.IsFeedbackRejected(*applyFeedback) {
		// Rollback-safety check: a prior gauntlet auto-rejected this
		// feedback path (sidecar marker at <feedbackPath>.rejected).
		// Skip application this run; operator can delete the sidecar
		// manually to re-enable after investigation.
		rej, _ := hat.LoadFeedbackRejection(*applyFeedback)
		if rej != nil {
			log.Printf("  apply-feedback: SKIPPED — feedback %s was auto-rejected at %s (baseline=%.3f, observed=%.3f, threshold=%.3f, note=%q). Delete %s.rejected to re-enable.",
				*applyFeedback, rej.RejectedAt, rej.BaselineWinRate, rej.CurrentWinRate, rej.Threshold, rej.Note, *applyFeedback)
		} else {
			log.Printf("  apply-feedback: SKIPPED — feedback %s has a .rejected sidecar (delete to re-enable)", *applyFeedback)
		}
	} else if *applyFeedback != "" {
		dir := *applyFeedback
		// Accept either a directory or a direct JSON path.
		if info, err := os.Stat(dir); err == nil && !info.IsDir() {
			dir = filepath.Dir(dir)
		}
		fb, err := analytics.LoadHeimdallFeedback(dir)
		if err != nil {
			log.Fatalf("--apply-feedback: %v", err)
		}
		if fb == nil {
			log.Printf("  apply-feedback: no feedback file at %s — running baseline weights", dir)
		} else {
			policy := hat.PolicyDirect
			switch *feedbackPolicy {
			case "direct":
				policy = hat.PolicyDirect
			case "confidence-weighted":
				policy = hat.PolicyConfidenceWeighted
			case "advisory":
				policy = hat.PolicyAdvisoryOnly
			case "skip":
				policy = hat.PolicySkip
			default:
				log.Fatalf("--feedback-policy: unknown policy %q (want direct|confidence-weighted|advisory|skip)", *feedbackPolicy)
			}
			if err := hat.SetActiveFeedback(fb, policy); err != nil {
				log.Fatalf("--apply-feedback: SetActiveFeedback: %v", err)
			}
			feedbackApplied = true
			log.Printf("  apply-feedback: ON — %d archetypes, %d gauntlet games, provenance=%q, policy=%s",
				len(fb.Archetypes), fb.GauntletGames, fb.Provenance, *feedbackPolicy)
		}
	}

	// Start pprof HTTP server if enabled.
	var cpuProfFile *os.File
	if *pprofFlag {
		go func() {
			log.Println("pprof server listening on :6060")
			log.Println(http.ListenAndServe(":6060", nil))
		}()
		if f, err := os.Create("/tmp/hexdek_cpu.prof"); err == nil {
			if err := rpprof.StartCPUProfile(f); err == nil {
				cpuProfFile = f
				log.Println("CPU profile capture started → /tmp/hexdek_cpu.prof")
			} else {
				log.Printf("StartCPUProfile failed: %v", err)
				f.Close()
			}
		} else {
			log.Printf("create cpu prof: %v", err)
		}
	}

	if *decksArg == "" && *moxfieldArg == "" {
		log.Fatal("--decks or --moxfield is required")
	}

	// Fetch Moxfield decks if provided, save to data/decks/imported/.
	var moxfieldPaths []string
	if *moxfieldArg != "" {
		urls := strings.Split(*moxfieldArg, ",")
		for _, url := range urls {
			url = strings.TrimSpace(url)
			if url == "" {
				continue
			}
			log.Printf("fetching Moxfield deck: %s", url)
			text, err := moxfieldfetch.FetchDeck(url)
			if err != nil {
				log.Fatalf("moxfield fetch %s: %v", url, err)
			}
			// Save to data/decks/imported/{id}.txt
			deckID := moxfieldfetch.ExtractDeckID(url)
			if deckID == "" {
				deckID = fmt.Sprintf("mox_%d", time.Now().UnixNano())
			}
			importDir := "data/decks/imported"
			if err := os.MkdirAll(importDir, 0755); err != nil {
				log.Fatalf("mkdir %s: %v", importDir, err)
			}
			outPath := filepath.Join(importDir, deckID+".txt")
			if err := os.WriteFile(outPath, []byte(text), 0644); err != nil {
				log.Fatalf("write %s: %v", outPath, err)
			}
			log.Printf("  saved to %s", outPath)
			moxfieldPaths = append(moxfieldPaths, outPath)
		}
	}

	// Resolve deck paths: combine file decks + moxfield imports.
	var deckPaths []string
	if *decksArg != "" {
		resolved, err := resolveDeckPaths(*decksArg)
		if err != nil {
			log.Fatalf("resolve decks: %v", err)
		}
		deckPaths = append(deckPaths, resolved...)
	}
	deckPaths = append(deckPaths, moxfieldPaths...)
	if len(deckPaths) < *seats {
		log.Fatalf("need at least %d decks for %d seats (got %d)", *seats, *seats, len(deckPaths))
	}

	log.Printf("hexdek-tournament starting")
	log.Printf("  decks:      %d files", len(deckPaths))
	if len(deckPaths) <= 50 {
		for _, p := range deckPaths {
			log.Printf("              %s", p)
		}
	} else {
		log.Printf("              (%d paths, suppressing individual listing)", len(deckPaths))
	}
	log.Printf("  games:      %d", *games)
	log.Printf("  seed:       %d", *seed)
	log.Printf("  seats:      %d", *seats)
	log.Printf("  workers:    %d", *workers)
	log.Printf("  hat:        %s (budget=%d, turn-budget=%d, noise=%.2f)", *hatKind, *hatBudget, *hatTurnBudget, *hatNoise)
	log.Printf("  matchup:    %v", *matchup)
	log.Printf("  commander:  %v", *commander)
	log.Printf("  audit:      %v", *audit)

	// Load AST corpus + meta.
	log.Printf("loading AST corpus from %s ...", *astPath)
	t0 := time.Now()
	corpus, err := astload.Load(*astPath)
	if err != nil {
		log.Fatalf("astload: %v", err)
	}
	log.Printf("  %d cards in %s (warnings: %d)",
		corpus.Count(), time.Since(t0), len(corpus.ParseWarnings))
	meta, err := deckparser.LoadMetaFromJSONL(*astPath)
	if err != nil {
		log.Fatalf("deckparser meta: %v", err)
	}
	log.Printf("  %d card-meta entries", meta.Count())
	if *oraclePath != "" {
		if err := meta.SupplementWithOracleJSON(*oraclePath); err != nil {
			log.Printf("  oracle P/T supplement: %v (continuing without)", err)
		} else {
			log.Printf("  oracle P/T supplement: applied from %s", *oraclePath)
		}
	}

	// Write baseline heap profile after AST loading (before deck parse).
	if *pprofFlag {
		runtime.GC()
		if f, err := os.Create("/tmp/hexdek_heap_baseline.prof"); err == nil {
			if werr := rpprof.WriteHeapProfile(f); werr != nil {
				log.Printf("baseline heap profile write failed: %v", werr)
			}
			if cerr := f.Close(); cerr != nil {
				log.Printf("baseline heap profile close failed: %v", cerr)
			} else {
				log.Println("baseline heap profile written to /tmp/hexdek_heap_baseline.prof")
			}
		}
	}

	// Parse decks (skip for lazy-pool — they load on demand).
	var decks []*deckparser.TournamentDeck
	if !*lazyPool {
		for _, p := range deckPaths {
			d, perr := deckparser.ParseDeckFile(p, corpus, meta)
			if perr != nil {
				log.Fatalf("parse %s: %v", p, perr)
			}
			if *evidencePath != "" && *commander {
				if len(d.CommanderCards) == 0 || len(d.CommanderCards)+len(d.Library) != 100 || len(d.Unresolved) != 0 {
					log.Fatalf("invalid Commander input %q: %d commander(s), %d library cards, unresolved %v",
						p, len(d.CommanderCards), len(d.Library), d.Unresolved)
				}
			}
			log.Printf("  deck %q — commander %q, lib %d, unresolved %d",
				p, d.CommanderName, len(d.Library), len(d.Unresolved))
			decks = append(decks, d)
		}
	} else {
		log.Printf("  lazy-pool: %d deck paths registered (loading on demand)", len(deckPaths))
	}

	// Check for Freya analysis data — warn if missing (non-blocking).
	if !*lazyPool {
		for _, p := range deckPaths {
			if !checkFreyaData(p) {
				log.Printf("  WARNING: deck %s has no Freya analysis — Hat will play without strategy intelligence", filepath.Base(p))
			}
		}
	}

	// PR #949's per-deck applier ran here originally; PR #965 ships
	// the higher-level closed-loop integration via SetActiveFeedback
	// at the top of main (around line 105). The per-deck apply blocks
	// were removed in dev/hat-feedback-rollback-r60 (2026-05-31) since
	// the active-overlay path supersedes them — the per-deck hat.
	// ApplyHeimdallFeedback / hat.LoadHeimdallFeedback primitives stay
	// available in internal/hat/heimdall_feedback.go for callers that
	// want byte-level per-StrategyProfile control, but the tournament
	// runner now uses the closed-loop active-overlay path only.

	// Hat factory — per-seat when poker hats need Freya strategy data.
	var hatFactories []tournament.HatFactory
	switch strings.ToLower(*hatKind) {
	case "greedy":
		hatFactories = []tournament.HatFactory{
			func() gameengine.Hat { return &hat.GreedyHat{} },
		}
	case "poker":
		// Build per-seat factories so each seat's PokerHat carries its
		// own StrategyProfile from Freya analysis (if available).
		hatFactories = make([]tournament.HatFactory, len(deckPaths))
		for i, p := range deckPaths {
			profile := hat.LoadStrategyFromFreya(p) // may be nil
			if profile != nil {
				log.Printf("  deck %s: loaded Freya strategy (archetype=%s, combos=%d, tutor_targets=%d)",
					filepath.Base(p), profile.Archetype, len(profile.ComboPieces), len(profile.TutorTargets))
			}
			// Capture loop variable for closure.
			prof := profile
			hatFactories[i] = func() gameengine.Hat {
				if prof != nil {
					return hat.NewPokerHatWithStrategy(prof)
				}
				return hat.NewPokerHat()
			}
		}
	case "octo":
		hatFactories = []tournament.HatFactory{
			func() gameengine.Hat { return &hat.OctoHat{} },
		}
	case "yggdrasil":
		hatFactories = make([]tournament.HatFactory, len(deckPaths))
		for i, p := range deckPaths {
			profile := hat.LoadStrategyFromFreya(p)
			if profile != nil {
				log.Printf("  deck %s: loaded Freya strategy (archetype=%s, combos=%d, tutor_targets=%d)",
					filepath.Base(p), profile.Archetype, len(profile.ComboPieces), len(profile.TutorTargets))
			}
			prof := profile
			b := *hatBudget
			if prof != nil && prof.PowerPercentile > 0 {
				b = hat.BudgetForPower(b, prof.PowerPercentile)
			}
			tb := *hatTurnBudget
			commander := ""
			if i < len(decks) {
				commander = decks[i].CommanderName
			}
			n := *hatNoise
			hatFactories[i] = func() gameengine.Hat {
				yh := hat.NewYggdrasilHatWithNoise(prof, b, n)
				yh.TurnBudget = tb
				if *podRules {
					yh.Table = hat.PodTableRules()
				}
				if *deckPlans {
					yh.Plan = hat.PlanFor(commander)
				}
				return yh
			}
		}
	default:
		log.Fatalf("unknown hat %q (want greedy|poker|octo|yggdrasil)", *hatKind)
	}

	if *roundRobin {
		rrCfg := tournament.RoundRobinConfig{
			Decks:            decks,
			NSeats:           *seats,
			GamesPerPod:      *games,
			Seed:             *seed,
			HatFactories:     hatFactories,
			Workers:          *workers,
			CommanderMode:    *commander,
			AuditEnabled:     *audit,
			AnalyticsEnabled: false,
			ReportPath:       *reportPath,
			MaxTurnsPerGame:  *maxTurns,
			GameTimeout:      time.Duration(*gameTimeout) * time.Second,
		}
		result, err := tournament.RunRoundRobin(rrCfg)
		if err != nil {
			log.Fatalf("round-robin: %v", err)
		}
		result.PrintDashboard(*matchup)
		if len(result.CrashLogs) > 0 {
			fmt.Printf("\n=== CRASH LOGS (%d) ===\n", len(result.CrashLogs))
			for i, cl := range result.CrashLogs {
				fmt.Printf("\n--- Crash %d ---\n%s\n", i+1, cl)
			}
		}
		fmt.Printf("\nSELF-TRIGGER-COUNTER fires: %d\n", hat.SelfTriggerCounterFires())
		if *reportPath != "" {
			fmt.Printf("\nReport written to %s\n", *reportPath)
		}
		os.Exit(0)
	}

	if *logGame != "" {
		if *games != 1 {
			log.Fatal("--log-game writes one game: use it with --games 1")
		}
		f, err := os.Create(*logGame)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		tournament.WatchGame = func(_ int, gs *gameengine.GameState, winner int) { tournament.WriteGameLog(f, gs, winner) }
	}

	cfg := tournament.TournamentConfig{
		Decks:           decks,
		NSeats:          *seats,
		NGames:          *games,
		Seed:            *seed,
		HatFactories:    hatFactories,
		Workers:         *workers,
		CommanderMode:   *commander,
		AuditEnabled:    *audit,
		ReportPath:      *reportPath,
		MaxTurnsPerGame: *maxTurns,
		GameTimeout:     time.Duration(*gameTimeout) * time.Second,
		PoolMode:        *poolMode,
		LazyPool:        *lazyPool,
		DeckPaths:       deckPaths,
		Corpus:          corpus,
		Meta:            meta,
		PprofEnabled:     *pprofFlag,
		ProgressLogEvery: *progressEvery,
	}

	var evidenceFile *os.File
	if *evidencePath != "" {
		var err error
		evidenceFile, err = os.OpenFile(*evidencePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			log.Fatalf("--event-jsonl: %v", err)
		}
		cfg.Evidence = evidenceFile
	}
	result, err := tournament.Run(cfg)
	if evidenceFile != nil {
		if closeErr := evidenceFile.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		log.Fatalf("tournament run: %v", err)
	}

	// Pool / lazy-pool modes print their own dashboard, crash logs, and do
	// not write a markdown report — skip the rotate-mode output to avoid
	// emitting an empty "TOURNAMENT RESULTS" block with zeroed rankings.
	if !*poolMode && !*lazyPool {
		result.PrintDashboard(*matchup)
		if len(result.CrashLogs) > 0 {
			fmt.Printf("\n=== CRASH LOGS (%d) ===\n", len(result.CrashLogs))
			for i, cl := range result.CrashLogs {
				fmt.Printf("\n--- Crash %d ---\n%s\n", i+1, cl)
			}
		}
		fmt.Printf("\nSELF-TRIGGER-COUNTER fires: %d\n", hat.SelfTriggerCounterFires())
		if *reportPath != "" {
			fmt.Printf("\nReport written to %s\n", *reportPath)
		}
	}

	// Rollback safety gate. When --apply-feedback was applied AND
	// --baseline-winrate + --rollback-threshold are set, compare the
	// observed mean per-commander win rate against the baseline.
	// If the drop exceeds the threshold, mark the feedback as rejected
	// (sidecar at <feedbackPath>.rejected) and reset the active overlay.
	// The next --apply-feedback invocation with the same path will
	// detect the marker and skip application until an operator clears
	// it. Guards against bad attribution propagating across gauntlets.
	if feedbackApplied && *baselineWinRate > 0 && *rollbackThreshold > 0 {
		currentWinRate := meanPerCommanderWinRate(result)
		if hat.ShouldRollback(*baselineWinRate, currentWinRate, *rollbackThreshold) {
			drop := *baselineWinRate - currentWinRate
			note := fmt.Sprintf("auto-rollback after %d-game gauntlet (mode=%s)", result.Games, result.Mode)
			if err := hat.MarkFeedbackRejected(*applyFeedback, *baselineWinRate, currentWinRate, *rollbackThreshold, note); err != nil {
				log.Printf("  rollback: mark-rejected failed: %v", err)
			}
			// Reset the active overlay so any in-process callers
			// after this point (analytics passes, --feedback-out
			// recomputation) see un-nudged baseline weights.
			_ = hat.SetActiveFeedback(nil, hat.PolicyDirect)
			log.Printf("  rollback: TRIPPED — observed %.3f vs baseline %.3f (drop %.3f > threshold %.3f). Feedback %s marked as rejected; reset active overlay. Next --apply-feedback run will skip until %s.rejected is removed.",
				currentWinRate, *baselineWinRate, drop, *rollbackThreshold, *applyFeedback, *applyFeedback)
		} else {
			log.Printf("  rollback: CLEAN — observed %.3f vs baseline %.3f (within threshold %.3f). Feedback retained.",
				currentWinRate, *baselineWinRate, *rollbackThreshold)
		}
	}

	// Heimdall → hat closed-loop egress: after the gauntlet completes,
	// compute the per-archetype feedback delta from result.Analyses and
	// persist it for the NEXT gauntlet's --apply-feedback to consume.
	// While analytics.ComputeWeightDeltas is still a stub (PR #955
	// rebasing), this emits an empty-but-valid feedback file — the
	// self-tune loop still runs end-to-end; the apply path will no-op
	// until the real attribution lands. See docs/heimdall-hat-self-tune-r60.md.
	if *feedbackOut != "" {
		provenance := fmt.Sprintf("tournament:%s:games=%d", filepath.Base(*reportPath), result.Games)
		fb := analytics.ComputeWeightDeltas(result.Analyses, provenance)
		if err := analytics.SaveHeimdallFeedback(*feedbackOut, fb); err != nil {
			log.Printf("--feedback-out: save failed: %v", err)
		} else {
			fmt.Printf("Heimdall feedback written to %s/heimdall_feedback.json (%d archetypes, provenance=%q)\n",
				*feedbackOut, len(fb.Archetypes), fb.Provenance)
		}
	}

	// --result-json emits the canonical structured TournamentResult so
	// scripts/self-tune-loop.sh can diff gauntlet outcomes without
	// scraping the markdown report.
	if *resultJSON != "" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			log.Printf("--result-json: marshal failed: %v", err)
		} else if err := os.WriteFile(*resultJSON, data, 0o644); err != nil {
			log.Printf("--result-json: write failed: %v", err)
		} else {
			fmt.Printf("Result JSON written to %s\n", *resultJSON)
		}
	}
	if *pprofFlag {
		if cpuProfFile != nil {
			rpprof.StopCPUProfile()
			if cerr := cpuProfFile.Close(); cerr != nil {
				log.Printf("CPU profile close: %v", cerr)
			} else {
				log.Println("CPU profile written to /tmp/hexdek_cpu.prof")
			}
		}
		runtime.GC()
		if f, err := os.Create("/tmp/hexdek_heap_final.prof"); err == nil {
			if werr := rpprof.WriteHeapProfile(f); werr != nil {
				log.Printf("final heap profile write: %v", werr)
			}
			if cerr := f.Close(); cerr != nil {
				log.Printf("final heap profile close: %v", cerr)
			} else {
				log.Println("final heap profile written to /tmp/hexdek_heap_final.prof")
			}
		}
		if p := rpprof.Lookup("allocs"); p != nil {
			if f, err := os.Create("/tmp/hexdek_allocs.prof"); err == nil {
				if werr := p.WriteTo(f, 0); werr != nil {
					log.Printf("allocs profile write: %v", werr)
				}
				if cerr := f.Close(); cerr != nil {
					log.Printf("allocs profile close: %v", cerr)
				} else {
					log.Println("allocs profile written to /tmp/hexdek_allocs.prof")
				}
			}
		}
	}
	os.Exit(0)
}

// resolveDeckPaths handles two forms of --decks:
//   - A directory path: scans recursively for all .txt files, sorted alphabetically.
//   - A comma-separated list of file paths.
func resolveDeckPaths(arg string) ([]string, error) {
	// Check if arg is a directory.
	info, err := os.Stat(arg)
	if err == nil && info.IsDir() {
		return scanDeckDir(arg)
	}
	// Comma-separated list.
	parts := strings.Split(arg, ",")
	paths := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		paths = append(paths, p)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no deck paths found in %q", arg)
	}
	return paths, nil
}

// scanDeckDir finds all .txt files in dir (recursively) and returns
// them sorted alphabetically.
// meanPerCommanderWinRate computes the average win rate across all
// commanders in the tournament result. Per-commander win rate =
// wins / total-games-played-by-that-commander; the mean averages
// across commanders so commanders that played more games don't
// dominate. Returns 0 when the result has no commander data (e.g.
// crashed early) — the caller's rollback gate handles 0 as "no
// signal, don't roll back".
//
// Used by the rollback safety gate: --apply-feedback's --baseline-
// winrate is compared against this metric to decide whether the
// applied feedback HARMED the next gauntlet's outcome.
func meanPerCommanderWinRate(r *tournament.TournamentResult) float64 {
	if r == nil || len(r.WinsByCommander) == 0 || r.GamesByCommanderBySeat == nil {
		return 0
	}
	sumRate := 0.0
	count := 0
	for name, wins := range r.WinsByCommander {
		games := 0
		for _, g := range r.GamesByCommanderBySeat[name] {
			games += g
		}
		if games <= 0 {
			continue
		}
		sumRate += float64(wins) / float64(games)
		count++
	}
	if count == 0 {
		return 0
	}
	return sumRate / float64(count)
}

func scanDeckDir(dir string) ([]string, error) {
	var paths []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".txt") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", dir, err)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no .txt deck files found in %s", dir)
	}
	sort.Strings(paths)
	return paths, nil
}
