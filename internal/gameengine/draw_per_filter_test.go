package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "draw a card for each <filter>" (draw_per) counted the controller's
// creatures for any filter it did not recognize. Rows are verbatim prod
// ast_dataset.jsonl entries.
const drawPerFilterRows = `
{"name": "Winged Portent", "oracle_text": "Cleave {4}{G}{U} (You may cast this spell for its cleave cost. If you do, remove the words in square brackets.)\nDraw a card for each creature you control [with flying].", "type_line": "Instant", "mana_cost": "{1}{U}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Winged Portent", "abilities": [{"__ast_type__": "Keyword", "name": "cleave", "args": ["{4}{g}{u}"], "raw": "cleave {4}{g}{u}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "draw_per", "args": ["creature you control [with flying]"], "layer": null}], "layer": null}, "raw": "draw a card for each creature you control [with flying]"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shaman of the Great Hunt", "oracle_text": "Haste\nWhenever a creature you control deals combat damage to a player, put a +1/+1 counter on it.\nFerocious — {2}{G/U}{G/U}: Draw a card for each creature you control with power 4 or greater.", "type_line": "Creature — Orc Shaman", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shaman of the Great Hunt", "abilities": [{"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "it", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control deals combat damage to a player, put a +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["ferocious - {2}{g/u}{g/u}"]}, "effect": {"__ast_type__": "Modification", "kind": "draw_per", "args": ["creature you control with power 4 or greater"], "layer": null}, "timing_restriction": null, "raw": "ferocious - {2}{g/u}{g/u}: draw a card for each creature you control with power 4 or greater"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bloodtracker", "oracle_text": "Flying\n{B}, Pay 2 life: Put a +1/+1 counter on this creature.\nWhen this creature leaves the battlefield, draw a card for each +1/+1 counter on it.", "type_line": "Creature — Vampire Wizard", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bloodtracker", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": 2, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{b}, pay 2 life: put a +1/+1 counter on this creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "draw_per", "args": ["+1/+1 counter on it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature leaves the battlefield, draw a card for each +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

// drawPerGame seats four players. Seat 0 controls the named card plus
// four 2/2s and one 5/5; every library has cards to draw.
func drawPerGame(t *testing.T, name string) (*GameState, *Permanent, *gameast.CardAST) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(drawPerFilterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	for s := 0; s < 4; s++ {
		fillLibrary(gs, s, 20)
		addCreature(gs, s, "Bear", 2, 2)
	}
	for i := 0; i < 3; i++ {
		addCreature(gs, 0, "Bear", 2, 2)
	}
	addCreature(gs, 0, "Big", 5, 5)
	p := addCreature(gs, 0, name, 2, 2)
	p.Card.AST = ast
	return gs, p, ast
}

func drawPerEffect(t *testing.T, ast *gameast.CardAST) gameast.Effect {
	t.Helper()
	for _, ab := range ast.Abilities {
		var eff gameast.Effect
		switch a := ab.(type) {
		case *gameast.Activated:
			eff = a.Effect
		case *gameast.Triggered:
			eff = a.Effect
		case *gameast.Static:
			// The spell body as the engine casts it (typedSpellBodyEffect
			// promotes a nested Modification to a ModificationEffect).
			if a.Modification != nil && len(a.Modification.Args) > 0 {
				if m, ok := a.Modification.Args[0].(*gameast.Modification); ok {
					eff = &gameast.ModificationEffect{ModKind: m.ModKind, Args: m.Args}
				}
			}
		}
		if me, ok := eff.(*gameast.ModificationEffect); ok && me.ModKind == "draw_per" {
			return me
		}
	}
	t.Fatalf("%s has no draw_per effect", ast.Name)
	return nil
}

func TestDrawPer_ShamanOfTheGreatHuntPowerFourOrGreater(t *testing.T) {
	gs, p, ast := drawPerGame(t, "Shaman of the Great Hunt")
	ResolveEffect(gs, p, drawPerEffect(t, ast))
	if got := len(gs.Seats[0].Hand); got != 1 {
		t.Fatalf("drew %d cards with one creature of power 4 or greater (6 creatures), want 1", got)
	}
}

func TestDrawPer_BloodtrackerCountersOnIt(t *testing.T) {
	gs, p, ast := drawPerGame(t, "Bloodtracker")
	p.Counters["+1/+1"] = 2
	ResolveEffect(gs, p, drawPerEffect(t, ast))
	if got := len(gs.Seats[0].Hand); got != 2 {
		t.Fatalf("drew %d cards for two +1/+1 counters on Bloodtracker (6 creatures), want 2", got)
	}
}

func TestDrawPer_WingedPortentFlyers(t *testing.T) {
	gs, p, ast := drawPerGame(t, "Winged Portent")
	addCreature(gs, 0, "Bird", 1, 1, "flying")
	ResolveEffect(gs, p, drawPerEffect(t, ast))
	if got := len(gs.Seats[0].Hand); got != 1 {
		t.Fatalf("drew %d cards with one flyer among 7 creatures, want 1", got)
	}
	for s := 1; s < 4; s++ {
		if n := len(gs.Seats[s].Hand); n != 0 {
			t.Fatalf("seat %d drew %d", s, n)
		}
	}
}
