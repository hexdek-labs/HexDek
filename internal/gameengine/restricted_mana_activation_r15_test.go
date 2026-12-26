package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r15 g1406: Castle Doom's "{T}: Add one mana of any color. Spend
// this mana only to cast an artifact spell." paid Retrofitter Foundry's
// {1} activation. Restricted mana must not pay for an activated ability
// unless its restriction says so. 4 seats; rows are verbatim prod
// ast_dataset.jsonl.

func restrictedActivationGame(t *testing.T) (*GameState, *Seat, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(restrictedActivationRows)))
	if err != nil {
		t.Fatal(err)
	}
	doomAST, _ := corpus.Get("Castle Doom")
	wallAST, _ := corpus.Get("Wall of Opposition")
	if doomAST == nil || wallAST == nil {
		t.Fatal("missing rows")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(15)), nil)
	gs.Active, gs.Turn = 0, 6
	gs.Phase, gs.Step = "main", "precombat_main"
	seat := gs.Seats[0]
	doom := &Permanent{Card: &Card{Name: "Castle Doom", AST: doomAST, Owner: 0, Types: []string{"land"}, TypeLine: "Land"},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	wall := addBattlefieldWithAST(gs, 0, "Wall of Opposition", 0, 6, wallAST, "creature", "wall")
	seat.Battlefield = append(seat.Battlefield, doom)
	seat.Hand = []*Card{{Name: "Blue Artifact", Owner: 0, Types: []string{"artifact"}, TypeLine: "Artifact", CMC: 1, ManaCostString: "{U}"}}
	return gs, seat, doom, wall
}

func TestRestrictedActivation_CastleDoomArtifactManaCantPayAnAbility(t *testing.T) {
	gs, seat, doom, wall := restrictedActivationGame(t)
	if !TapLandForMana(gs, seat, doom, seat.Hand[0]) {
		t.Fatal("setup: Castle Doom didn't tap")
	}
	if len(EnsureTypedPool(seat).Restricted) == 0 {
		t.Fatalf("setup: expected Castle Doom's artifact-only mana, pool=%+v", *seat.Mana)
	}
	err := ActivateAbility(gs, 0, wall, 1, nil)
	DrainStack(gs)
	if err == nil || wall.Power() != 0 {
		t.Errorf("artifact-spell-only mana paid {1} for an activated ability (err=%v, wall power %d)", err, wall.Power())
	}
	if seat.Mana.Total() != 1 {
		t.Errorf("the restricted mana was spent: pool total %d", seat.Mana.Total())
	}
}

func TestRestrictedActivation_UnrestrictedManaStillPays(t *testing.T) {
	gs, seat, _, wall := restrictedActivationGame(t)
	AddRestrictedMana(gs, seat, 1, "", "spend_spell:artifact", "Castle Doom")
	AddMana(gs, seat, "C", 1, "Castle Doom")
	if err := ActivateAbility(gs, 0, wall, 1, nil); err != nil {
		t.Fatalf("activation with an unrestricted {C} failed: %v", err)
	}
	DrainStack(gs)
	if wall.Power() != 1 {
		t.Errorf("wall power %d, want 1", wall.Power())
	}
	if p := EnsureTypedPool(seat); p.C != 0 || len(p.Restricted) != 1 {
		t.Errorf("paid with the wrong mana: C=%d restricted=%v", p.C, p.Restricted)
	}
}

const restrictedActivationRows = `
{"name": "Wall of Opposition", "oracle_text": "Defender (This creature can't attack.)\n{1}: This creature gets +1/+0 until end of turn.", "type_line": "Creature — Wall", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Wall of Opposition", "abilities": [{"__ast_type__": "Keyword", "name": "defender", "args": [], "raw": "defender"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{1}: this creature gets +1/+0 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Castle Doom", "oracle_text": "{T}: Add {C}.\n{T}: Add one mana of any color. Spend this mana only to cast an artifact spell.\n{3}, {T}, Sacrifice an artifact: Create a 3/3 colorless Robot Villain artifact creature token named Doombot. Activate only as a sorcery.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Castle Doom", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast an artifact spell"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 3/3 colorless robot villain artifact creature token named doombot"], "layer": null}, "timing_restriction": "sorcery", "raw": "{3}, {t}, sacrifice an artifact: create a 3/3 colorless robot villain artifact creature token named doombot"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
