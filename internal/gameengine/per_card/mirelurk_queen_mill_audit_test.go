package per_card

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"strings"
	"testing"
)

// Verbatim row from the exported corpus used in the failing probe.
const queenAuditASTRow = `{"name": "Mirelurk Queen", "oracle_text": "Vigilance\nWhen this creature enters, target player gets two rad counters.\nWhenever one or more nonland cards are milled, draw a card, then put a +1/+1 counter on this creature. This ability triggers only once each turn.", "type_line": "Creature — Crab Mutant", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mirelurk Queen", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "rad", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, target player gets two rad counters"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "one_or_more_milled", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["draw a card, then put a +1/+1 counter on this creature"], "layer": null}, "intervening_if": null, "timing_restriction": "once_per_turn", "raw": "whenever one or more nonland cards are milled, draw a card, then put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func queenAuditGame(t *testing.T, seats int) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, seats)
	gs.EventPolicy = gameengine.EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	return gs
}

func queenAuditAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(queenAuditASTRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok || ast == nil {
		t.Fatalf("exact AST row not found for %s", name)
	}
	return ast
}

func TestAuditRemaining_MirelurkQueenParsed(t *testing.T) {
	ast := queenAuditAST(t, "Mirelurk Queen")
	gs := queenAuditGame(t, 4)
	queen := addPerm(gs, 0, "Mirelurk Queen", "creature")
	queen.Card.BasePower, queen.Card.BaseToughness = 4, 4
	queen.Card.AST = ast
	addLibrary(gs, 0, "Draw 1", "Draw 2", "Draw 3", "Draw 4")
	gs.Seats[1].Library = []*gameengine.Card{addCard(gs, 1, "Land", "land"), addCard(gs, 1, "Spell 1", "sorcery"), addCard(gs, 1, "Spell 2", "sorcery"), addCard(gs, 1, "Spell 3", "sorcery")}
	gs.Seats[2].Library = []*gameengine.Card{addCard(gs, 2, "Spell 4", "instant")}
	check := func(label string, want int) {
		t.Helper()
		if got := len(gs.Seats[0].Hand); got != want {
			t.Errorf("%s: draws=%d, want %d", label, got, want)
		}
		if got := queen.Counters["+1/+1"]; got != want {
			t.Errorf("%s: counters=%d, want %d", label, got, want)
		}
	}
	gameengine.MillBatch(gs, []int{1}, 1, nil)
	check("land only", 0)
	gameengine.MillBatch(gs, []int{1, 2}, 1, nil)
	check("first nonland batch", 1)
	gameengine.MillBatch(gs, []int{1}, 1, nil)
	check("second instruction same turn", 1)
	gs.Turn++
	gameengine.MillBatch(gs, []int{1}, 1, nil)
	check("next turn", 2)
}

func TestAuditRemaining_MirelurkQueenFormation(t *testing.T) {
	ast := queenAuditAST(t, "Mirelurk Queen")
	gs := queenAuditGame(t, 2)
	first := addPerm(gs, 0, "Mirelurk Queen", "creature")
	first.Card.BasePower, first.Card.BaseToughness = 4, 4
	first.Card.AST = ast
	second := addPerm(gs, 0, "Mirelurk Queen", "creature")
	second.Card.BasePower, second.Card.BaseToughness = 4, 4
	second.Card.AST = ast
	addLibrary(gs, 0, "Draw 1", "Draw 2", "Draw 3", "Draw 4")
	addLibrary(gs, 1, "Milled 1", "Milled 2")
	driver := addPerm(gs, 0, "Audit driver", "enchantment")
	ran := false
	gameengine.PushPerCardTrigger(gs, driver, func(gs *gameengine.GameState, _ *gameengine.Permanent, _ map[string]interface{}) {
		ran = true
		gameengine.MillBatch(gs, []int{1}, 1, nil)
		gameengine.MillBatch(gs, []int{1}, 1, nil)
		if len(gs.Seats[0].Hand) != 0 {
			t.Error("Queen resolved within parent ability")
		}
	}, nil)
	if !ran {
		t.Fatal("parent ability did not resolve")
	}
	if len(gs.Seats[0].Hand) != 2 || first.Counters["+1/+1"] != 1 || second.Counters["+1/+1"] != 1 {
		t.Fatalf("once per object at formation: hand=%d counters=%d/%d", len(gs.Seats[0].Hand), first.Counters["+1/+1"], second.Counters["+1/+1"])
	}
}

// Same AST shape on a differently named object: this must not depend on a
// named per-card hook or a flag keyed by a particular card.
func TestAuditRemaining_GenericNonlandMillPayoff(t *testing.T) {
	for _, scenario := range []string{"ordinary", "phased_out", "face_down", "lost_abilities", "doubled_counters", "removed_after_formation", "changed_controller"} {
		t.Run(scenario, func(t *testing.T) {
			ast := queenAuditAST(t, "Mirelurk Queen")
			gs := queenAuditGame(t, 3)
			p := addPerm(gs, 0, "Audit nonland mill payoff", "creature")
			p.Card.BasePower, p.Card.BaseToughness = 4, 4
			p.Card.AST = ast
			addLibrary(gs, 0, "First draw", "Second draw")
			addLibrary(gs, 1, "Other draw")
			addLibrary(gs, 2, "Milled card")
			driver := addPerm(gs, 0, "Audit driver", "enchantment")
			if scenario == "phased_out" {
				p.PhasedOut = true
			}
			if scenario == "face_down" {
				if !gameengine.TurnPermanentFaceDown(gs, p, "morph") {
					t.Fatal("face-down fixture failed")
				}
			}
			if scenario == "lost_abilities" {
				hum := addPerm(gs, 1, "Humility", "enchantment")
				gameengine.RegisterHumility(gs, hum)
				gs.InvalidateCharacteristicsCache()
				if !gs.HasLostAllAbilities(p) {
					t.Fatal("ability-loss fixture failed")
				}
			}
			if scenario == "doubled_counters" {
				season := addPerm(gs, 0, "Doubling Season", "enchantment")
				gameengine.RegisterDoublingSeason(gs, season)
			}
			gameengine.PushPerCardTrigger(gs, driver, func(gs *gameengine.GameState, _ *gameengine.Permanent, _ map[string]interface{}) {
				gameengine.MillBatch(gs, []int{2}, 1, nil)
				if scenario == "removed_after_formation" {
					if !gameengine.DestroyPermanent(gs, p, nil) {
						t.Error("removal fixture failed")
					}
				}
				if scenario == "changed_controller" {
					gs.Seats[0].Battlefield = []*gameengine.Permanent{driver}
					gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, p)
					p.Controller = 1
					gs.InvalidateCharacteristicsCache()
				}
			}, nil)
			wantDraw, wantCounter := 1, 1
			if scenario == "phased_out" || scenario == "face_down" || scenario == "lost_abilities" {
				wantDraw, wantCounter = 0, 0
			}
			if scenario == "doubled_counters" {
				wantCounter = 2
			}
			if scenario == "removed_after_formation" {
				wantCounter = 0
			}
			if got := len(gs.Seats[0].Hand); got != wantDraw {
				t.Errorf("trigger controller drew %d, want %d", got, wantDraw)
			}
			if got := len(gs.Seats[1].Hand); got != 0 {
				t.Errorf("new source controller drew %d", got)
			}
			if got := p.Counters["+1/+1"]; got != wantCounter {
				t.Errorf("source counters=%d, want %d", got, wantCounter)
			}
		})
	}
}

// The residual matcher supports three spellings of the same self-reference.
// Exercise each through the actual AST trigger and resolution path.
func TestAuditRemaining_NonlandMillResidualAliases(t *testing.T) {
	for _, raw := range []string{
		"draw a card, then put a +1/+1 counter on this creature",
		"draw a card, then put a +1/+1 counter on this permanent",
		"draw a card, then put a +1/+1 counter on ~",
	} {
		t.Run(raw, func(t *testing.T) {
			ast := queenAuditAST(t, "Mirelurk Queen")
			found := false
			for _, a := range ast.Abilities {
				tr, ok := a.(*gameast.Triggered)
				if !ok || tr.Trigger.Event != "one_or_more_milled" {
					continue
				}
				mod, ok := tr.Effect.(*gameast.ModificationEffect)
				if !ok || len(mod.Args) != 1 {
					t.Fatal("missing residual fixture")
				}
				mod.Args[0] = raw
				tr.Raw = "whenever one or more nonland cards are milled, " + raw
				found = true
			}
			if !found {
				t.Fatal("missing mill trigger fixture")
			}
			gs := queenAuditGame(t, 2)
			p := addPerm(gs, 0, "Audit nonland mill payoff", "creature")
			p.Card.BasePower, p.Card.BaseToughness = 4, 4
			p.Card.AST = ast
			addLibrary(gs, 0, "Draw 1", "Draw 2")
			gs.Seats[1].Library = []*gameengine.Card{addCard(gs, 1, "Milled spell", "sorcery")}
			gameengine.MillBatch(gs, []int{1}, 1, nil)
			if got := len(gs.Seats[0].Hand); got != 1 {
				t.Errorf("draws=%d, want 1", got)
			}
			if got := p.Counters["+1/+1"]; got != 1 {
				t.Errorf("counters=%d, want 1", got)
			}
		})
	}
}
