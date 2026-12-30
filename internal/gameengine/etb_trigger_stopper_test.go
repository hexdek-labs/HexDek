package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Creatures entering don't cause abilities to trigger" (Static
// suppress_etb_triggers) was read by nothing: Mulldrifter drew twice under
// Torpor Orb and Panharmonicon. Rows are verbatim export entries.
const etbStopperRows = `{"name": "Mulldrifter", "oracle_text": "Flying\nWhen this creature enters, draw two cards.\nEvoke {2}{U} (You may cast this spell for its evoke cost. If you do, it's sacrificed when it enters.)", "type_line": "Creature — Elemental", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mulldrifter", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, draw two cards"}, {"__ast_type__": "Keyword", "name": "evoke", "args": ["{2}{u}"], "raw": "evoke {2}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Torpor Orb", "oracle_text": "Creatures entering don't cause abilities to trigger.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Torpor Orb", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "suppress_etb_triggers", "args": [], "layer": null}, "raw": "creatures entering don't cause abilities to trigger"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hushwing Gryff", "oracle_text": "Flash\nFlying\nCreatures entering don't cause abilities to trigger.", "type_line": "Creature — Hippogriff", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Hushwing Gryff", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "suppress_etb_triggers", "args": [], "layer": null}, "raw": "creatures entering don't cause abilities to trigger"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Soul Warden", "oracle_text": "Whenever another creature enters, you gain 1 life.", "type_line": "Creature — Human Cleric", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soul Warden", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_enters", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "raw": "whenever another creature enters, you gain 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func etbStopperCard(t *testing.T, name string, owner int) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(etbStopperRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: owner, AST: ast}
}

func etbStopperGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(4, rand.New(rand.NewSource(31)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 5, "main", "precombat_main"
	for s := range gs.Seats {
		for i := 0; i < 10; i++ {
			gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "Wastes", Owner: s, Types: []string{"basic", "land"}})
		}
	}
	return gs
}

func etbStopperOnBattlefield(t *testing.T, gs *GameState, seat int, name string, types ...string) *Permanent {
	t.Helper()
	c := etbStopperCard(t, name, seat)
	c.Types = types
	p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}, Counters: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	RegisterReplacementsForPermanent(gs, p)
	return p
}

func castMulldrifter(t *testing.T, gs *GameState) {
	t.Helper()
	m := etbStopperCard(t, "Mulldrifter", 0)
	m.Types, m.ManaCostString, m.CMC, m.BasePower, m.BaseToughness = []string{"creature", "elemental"}, "{4}{U}", 5, 2, 2
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, m)
	AddMana(gs, gs.Seats[0], "U", 5, "probe")
	if err := CastSpell(gs, 0, m, nil); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	DrainStack(gs)
}

func TestETBStopper_TorporOrbBeatsPanharmonicon(t *testing.T) {
	gs := etbStopperGame(t)
	pan := &Permanent{Card: &Card{Name: "Panharmonicon", Owner: 0, Types: []string{"artifact"}}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, pan)
	RegisterReplacementsForPermanent(gs, pan)
	etbStopperOnBattlefield(t, gs, 1, "Torpor Orb", "artifact")

	castMulldrifter(t, gs)
	if n := len(gs.Seats[0].Hand); n != 0 {
		t.Fatalf("Torpor Orb: Mulldrifter's enters trigger should not fire at all; hand has %d cards", n)
	}
}

func TestETBStopper_WithoutStopperPanharmoniconDoubles(t *testing.T) {
	gs := etbStopperGame(t)
	pan := &Permanent{Card: &Card{Name: "Panharmonicon", Owner: 0, Types: []string{"artifact"}}, Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, pan)
	RegisterReplacementsForPermanent(gs, pan)
	castMulldrifter(t, gs)
	if n := len(gs.Seats[0].Hand); n != 4 {
		t.Fatalf("Panharmonicon alone: Mulldrifter should draw twice (4 cards), hand has %d", n)
	}
}

// Sibling (not on the benchmark): Hushwing Gryff stops another permanent's
// "whenever another creature enters" (Soul Warden).
func TestETBStopper_HushwingGryffStopsObserver(t *testing.T) {
	gs := etbStopperGame(t)
	etbStopperOnBattlefield(t, gs, 2, "Soul Warden", "creature", "human", "cleric")
	etbStopperOnBattlefield(t, gs, 3, "Hushwing Gryff", "creature", "hippogriff")
	life := gs.Seats[2].Life
	castMulldrifter(t, gs)
	if gs.Seats[2].Life != life {
		t.Fatalf("Hushwing Gryff: Soul Warden should not trigger; life %d -> %d", life, gs.Seats[2].Life)
	}
}
