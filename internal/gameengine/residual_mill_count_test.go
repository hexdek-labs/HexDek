package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// #1127 — variable-count mill clauses resolved as raw text and milled
// nothing. Harness mirrors the issue's: populated 4-seat board, 40-card
// libraries, each clause through resolveResidualByText.

func millCountGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	gs := NewGameState(4, nil, nil)
	for s := 0; s < 4; s++ {
		for i := 0; i < 40; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Filler", Owner: s})
		}
	}
	src := addBattlefield(gs, 0, "Mill Source", 3, 5, "creature")
	return gs, src
}

func libSizes(gs *GameState) []int {
	out := make([]int, len(gs.Seats))
	for i, s := range gs.Seats {
		out[i] = len(s.Library)
	}
	return out
}

func milledTotal(before, after []int) int {
	n := 0
	for i := range before {
		n += before[i] - after[i]
	}
	return n
}

func TestMillCount_ResidualWordings(t *testing.T) {
	cases := []struct {
		raw   string
		setup func(gs *GameState, src *Permanent)
		want  int
	}{
		{raw: "target player mills half their library, rounded up", want: 20},
		{raw: "target player mills half their library, rounded down", want: 20},
		{raw: "target player mills x cards, where x is this creature's toughness", want: 5},
		{raw: "up to one target player mills cards equal to this creature's power", want: 3},
		{raw: "target player mills x cards, where x is the number of charge counters on this artifact",
			setup: func(_ *GameState, src *Permanent) { src.Counters["charge"] = 4 }, want: 4},
		{raw: "each opponent mills cards equal to the number of cards in their hand",
			setup: func(gs *GameState, _ *Permanent) {
				for s := 1; s < 4; s++ {
					gs.Seats[s].Hand = append(gs.Seats[s].Hand, &Card{Name: "a"}, &Card{Name: "b"})
				}
			}, want: 6},
		{raw: "target player mills x cards, where x is the number of cards in that player's graveyard",
			setup: func(gs *GameState, _ *Permanent) {
				for s := 1; s < 4; s++ {
					gs.Seats[s].Graveyard = append(gs.Seats[s].Graveyard, &Card{Name: "g"}, &Card{Name: "g"}, &Card{Name: "g"})
				}
			}, want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			gs, src := millCountGame(t)
			if tc.setup != nil {
				tc.setup(gs, src)
			}
			before := libSizes(gs)
			if !resolveResidualByText(gs, src, tc.raw) {
				t.Fatalf("clause not handled")
			}
			after := libSizes(gs)
			if got := milledTotal(before, after); got != tc.want {
				t.Errorf("milled %d, want %d (libraries %v -> %v)", got, tc.want, before, after)
			}
			if after[0] != before[0] && !strings.HasPrefix(tc.raw, "each player") {
				t.Errorf("the controller's own library was milled")
			}
		})
	}
}

func TestMillCount_RoundingIsPerLibrarySize(t *testing.T) {
	gs, src := millCountGame(t)
	for s := 1; s < 4; s++ {
		gs.Seats[s].Library = gs.Seats[s].Library[:7]
	}
	before := libSizes(gs)
	resolveResidualByText(gs, src, "target player mills half their library, rounded up")
	if got := milledTotal(before, libSizes(gs)); got != 4 {
		t.Errorf("half of 7 rounded up milled %d, want 4", got)
	}
	before = libSizes(gs)
	resolveResidualByText(gs, src, "target player mills half their library, rounded down")
	if got := milledTotal(before, libSizes(gs)); got != 1 && got != 3 {
		// the greedy target may move to a different opponent (lowest life,
		// all equal here): 3 left -> 1, or a fresh 7 -> 3.
		t.Errorf("half rounded down milled %d, want 1 or 3", got)
	}
}

// Context-dependent subjects stay unhandled (visible) rather than milling
// a guessed player.
func TestMillCount_ContextSubjectsStayUnhandled(t *testing.T) {
	for _, raw := range []string{
		"that player mills twice that many cards instead",
		"that permanent's controller mills a card",
		"target player mills cards equal to the sacrificed creature's power",
	} {
		gs, src := millCountGame(t)
		before := libSizes(gs)
		if resolveMillCountResidual(gs, src, raw) {
			t.Errorf("%q should not be handled by the count resolver", raw)
		}
		if milledTotal(before, libSizes(gs)) != 0 {
			t.Errorf("%q milled cards", raw)
		}
	}
}

// Fleet Swallower's attack trigger, from the verbatim prod
// ast_dataset.jsonl row (export 2026-10-16), resolved through the real
// ModificationEffect dispatch.
const fleetSwallowerRow = `
{"name": "Fleet Swallower", "oracle_text": "Whenever this creature attacks, target player mills half their library, rounded up.", "type_line": "Creature — Fish", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Fleet Swallower", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["target player mills half their library, rounded up"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, target player mills half their library, rounded up"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestMillCount_FleetSwallowerAttackTrigger(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(fleetSwallowerRow)))
	if err != nil {
		t.Fatal(err)
	}
	gs := newFixtureGame(t)
	for i := 0; i < 31; i++ {
		gs.Seats[1].Library = append(gs.Seats[1].Library, &Card{Name: "Filler", Owner: 1})
	}
	ast, _ := corpus.Get("Fleet Swallower")
	fleet := addBattlefieldWithAST(gs, 0, "Fleet Swallower", 6, 6, ast, "creature", "fish")
	var trig *gameast.Triggered
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			trig = tr
		}
	}
	if trig == nil {
		t.Fatal("no attack trigger in the AST")
	}
	ResolveEffect(gs, fleet, trig.Effect)
	if got := len(gs.Seats[1].Library); got != 15 {
		t.Errorf("opponent library after Fleet Swallower's trigger = %d, want 15 (31 - 16)", got)
	}
	if n := fleet.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d", n)
	}
}
