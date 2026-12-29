package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hexdek/hexdek/internal/deckparser"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
	"github.com/hexdek/hexdek/internal/tournament"
)

// GameConfig is one recorded game. Decks are already parsed; Paths are
// only used for the header and the Freya strategy lookup.
type GameConfig struct {
	Decks     []*deckparser.TournamentDeck
	Paths     []string
	Seed      int64
	MaxTurns  int
	HatBudget int
	HatNoise  float64
	AllEvents bool
	// Opt-in, as in hexdek-tournament; both off is the default AI.
	TableRules bool
	DeckPlans  bool
}

// RecordGame plays one game with the same turn driver the tournament
// runner uses (tournament.TakeTurn + AdvanceActiveSeat + the shared
// adjudicator) and returns its tape. Card text is filled in separately.
func RecordGame(cfg GameConfig) (*Tape, error) {
	n := len(cfg.Decks)
	if n < 2 {
		return nil, fmt.Errorf("need at least 2 decks, got %d", n)
	}
	if cfg.MaxTurns <= 0 {
		cfg.MaxTurns = 80
	}
	rng := rand.New(rand.NewSource(cfg.Seed))
	gs := gameengine.NewGameState(n, rng, nil)
	gs.Seed = cfg.Seed
	gs.EventPolicy = gameengine.EventLogNone // the tap sees everything; no need to retain

	cds := make([]*gameengine.CommanderDeck, n)
	for i, d := range cfg.Decks {
		lib := deckparser.CloneLibrary(d.Library)
		cmdrs := deckparser.CloneCards(d.CommanderCards)
		for _, c := range cmdrs {
			c.Owner = i
		}
		for _, c := range lib {
			c.Owner = i
		}
		rng.Shuffle(len(lib), func(a, b int) { lib[a], lib[b] = lib[b], lib[a] })
		cds[i] = &gameengine.CommanderDeck{CommanderCards: cmdrs, Library: lib}
	}
	gameengine.SetupCommanderGame(gs, cds)

	rec := NewRecorder(n)
	rec.AllEvents = cfg.AllEvents
	header := []string{fmt.Sprintf("seed: %d   seats: %d   hat: yggdrasil budget=%d noise=%.2f",
		cfg.Seed, n, cfg.HatBudget, cfg.HatNoise)}
	if cfg.TableRules {
		header = append(header, "table rules: on")
	}
	if !cfg.AllEvents {
		header = append(header, "hidden bookkeeping events (record with --all-events): "+
			"priority_pass phase_step state untap_done conviction_diagnostic sba_cycle_complete pool_drain "+
			"unspent_mana_untapped (the AI floats its whole mana base; what it never spends goes back to the source as the step ends), "+
			"trigger_evaluated with no handler")
	}
	header = append(header, "format: '#N T<turn> <phase/step> active=S<k> | <actor> <event>'; '?' = decisions made since the previous frame "+
		"(options passed over where the AI recorded them, else 'choice not recorded'); '@' = board after this frame, printed only when changed; '-> Sk' = affected seat (S0 shown only for damage/life/discard/mill-type events, since the engine's target field defaults to 0)")
	for i := 0; i < n; i++ {
		path := ""
		if i < len(cfg.Paths) {
			path = cfg.Paths[i]
		}
		prof := hat.LoadStrategyFromFreya(path)
		yh := hat.NewYggdrasilHatWithNoise(prof, cfg.HatBudget, cfg.HatNoise)
		buf := []string{}
		if cfg.TableRules {
			yh.Table = hat.PodTableRules()
		}
		if cfg.DeckPlans {
			yh.Plan = hat.PlanFor(cfg.Decks[i].CommanderName)
		}
		yh.DecisionLog = &buf
		rec.DecisionLogs[i] = &buf
		gs.Seats[i].Hat = yh
		arch := "no Freya profile"
		if prof != nil {
			arch = "archetype " + prof.Archetype
		}
		if yh.Plan != nil {
			arch += ", deck plan"
		}
		header = append(header, fmt.Sprintf("seat S%d: %s  commander: %s  (%s)",
			i, filepath.Base(path), cfg.Decks[i].CommanderName, arch))
	}
	hat.InstallCombatPlans(gs)
	gs.EventTap = rec.Tap

	gs.Turn = 0
	for i := 0; i < n; i++ {
		tournament.RunLondonMulligan(gs, i)
	}
	gs.Active = rng.Intn(n)
	gs.Turn = 1
	rec.Snapshot(gs, "start", fmt.Sprintf("opening hands kept; S%d on the play", gs.Active))

	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	// Same driver shape as tournament.runOneGame (round bookkeeping included).
	startingSeat, round := gs.Active, 1
	ended := false
	turnsTaken, extraTurn := make([]int, n), false
	for turn := 1; turn <= cfg.MaxTurns && !ended; turn++ {
		gs.Turn = turn
		gs.Flags["round"] = round
		if !extraTurn {
			turnsTaken[gs.Active]++
			gs.Flags["table_round"] = max(gs.Flags["table_round"], turnsTaken[gs.Active])
		}
		tournament.TakeTurn(gs)
		gameengine.StateBasedActions(gs)
		if gs.CheckEnd() {
			ended = true
			break
		}
		prev := gs.Active
		extraTurn = gameengine.AdvanceActiveSeat(gs)
		if !extraTurn && (gs.Active <= prev || gs.Active == startingSeat) {
			round++
		}
	}
	winner, reason := tournament.AdjudicateGameEnd(gs, n, ended)
	result := "no winner"
	if winner >= 0 {
		result = fmt.Sprintf("winner S%d", winner)
	}
	if reason != "" {
		result += " (" + reason + ")"
	}
	gs.EventTap = nil
	rec.drainHatTraces()
	rec.Snapshot(gs, "end", result)
	rec.Steps[len(rec.Steps)-1].Decisions = rec.pending

	header = append(header, "result: "+result, fmt.Sprintf("frames: %d", len(rec.Steps)))
	return &Tape{Header: header, Steps: rec.Steps, Footer: nil, seen: rec.CardsSeen}, nil
}

const cardTextHeading = "== CARD TEXT"

// CardTextAppendix looks up oracle text in the AST dataset JSONL for every
// card name the tape mentions, so a reviewer needs nothing else.
func CardTextAppendix(astPath string, names map[string]bool) ([]string, error) {
	f, err := os.Open(astPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	want := map[string]bool{}
	for n := range names {
		want[strings.ToLower(n)] = true
	}
	found := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	for sc.Scan() {
		ln := sc.Bytes()
		var row struct {
			Name     string `json:"name"`
			Oracle   string `json:"oracle_text"`
			TypeLine string `json:"type_line"`
			ManaCost string `json:"mana_cost"`
		}
		if json.Unmarshal(ln, &row) != nil || row.Name == "" {
			continue
		}
		key := strings.ToLower(row.Name)
		if !want[key] {
			// DFC entries are keyed "Front // Back"; match the front face.
			i := strings.Index(key, " // ")
			if i < 0 || !want[key[:i]] {
				continue
			}
			key = key[:i]
		}
		if _, dup := found[key]; dup {
			continue
		}
		found[key] = fmt.Sprintf("%s  %s  [%s]\n    %s", row.Name, row.ManaCost, row.TypeLine,
			strings.ReplaceAll(row.Oracle, "\n", "\n    "))
	}
	out := []string{fmt.Sprintf("%s (%d cards) ==", cardTextHeading, len(names))}
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if txt, ok := found[k]; ok {
			out = append(out, txt)
		} else {
			out = append(out, k+"  (no oracle text found: token or unknown)")
		}
	}
	return out, sc.Err()
}
