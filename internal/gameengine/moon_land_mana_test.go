package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A nonbasic land under Blood Moon has lost its own abilities (CR 305.7,
// 613.8a): it makes only the mana of the land types it has after the
// layers. The mana profile still read the printed text, so Command Tower
// and City of Brass kept making every colour. Urza's Saga under Blood Moon
// has no chapter abilities: it gets no lore counter (714.3c) and is not
// sacrificed (714.4). Rows are verbatim; four seats.
const moonLandRows = `{"name": "Command Tower", "oracle_text": "{T}: Add one mana of any color in your commander's color identity.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Command Tower", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color in your commander's color identity"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urza's Saga", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — This Saga gains \"{T}: Add {C}.\"\nII — This Saga gains \"{2}, {T}: Create a 0/0 colorless Construct artifact creature token with 'This token gets +1/+1 for each artifact you control.'\"\nIII — Search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle.", "type_line": "Enchantment Land — Urza's Saga", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Saga", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["i - this saga gains \"{t}"]}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "i - this saga gains \"{t}: add {c}.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["ii - this saga gains \"{2}"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [0, 0], "types": ["construct"], "color": ["colorless"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "ii - this saga gains \"{2}, {t}: create a 0/0 colorless construct artifact creature token with 'this token gets +1/+1 for each artifact you control.'\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle"], "layer": null}, "raw": "iii - search your library for an artifact card with mana cost {0} or {1}, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blood Moon", "oracle_text": "Nonbasic lands are Mountains.", "type_line": "Enchantment", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Blood Moon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "nonbasic_become", "args": ["mountain"], "layer": null}, "raw": "nonbasic lands are mountains"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dryad of the Ilysian Grove", "oracle_text": "You may play an additional land on each of your turns.\nLands you control are every basic land type in addition to their other types.", "type_line": "Enchantment Creature — Nymph Dryad", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Dryad of the Ilysian Grove", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "extra_land_per_turn", "args": [1], "layer": null}], "layer": null}, "raw": "you may play an additional land on each of your turns"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["lands you control are every basic land type in addition to their other types"], "layer": null}, "raw": "lands you control are every basic land type in addition to their other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "City of Brass", "oracle_text": "Whenever this land becomes tapped, it deals 1 damage to you.\n{T}: Add one mana of any color.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "City of Brass", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "becomes_tapped", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "you", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "intervening_if": null, "raw": "whenever this land becomes tapped, it deals 1 damage to you"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func moonGame(t *testing.T) (*GameState, func(seat int, name string, types ...string) *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(moonLandRows))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(613)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	return gs, func(seat int, name string, types ...string) *Permanent {
		a, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("fixture missing %q", name)
		}
		p := addBattlefieldWithAST(gs, seat, name, 0, 0, a, types...)
		RegisterContinuousEffectsForPermanent(gs, p)
		gs.InvalidateCharacteristicsCache()
		return p
	}
}

func TestMoonLand_CommandTowerTimestampOrder(t *testing.T) {
	// Dryad first, Blood Moon newer: Command Tower is a Mountain only.
	gs, put := moonGame(t)
	ct := put(1, "Command Tower", "land")
	put(1, "Dryad of the Ilysian Grove", "enchantment", "creature")
	put(3, "Blood Moon", "enchantment")
	if m, _ := landProducedProfileOn(gs, ct); m != colorLetterBit("R") {
		t.Fatalf("Blood Moon newer: Command Tower makes only {R}, mask=%05b", m)
	}
	// Blood Moon first, Dryad newer: it is every basic land type again.
	gs, put = moonGame(t)
	ct = put(1, "Command Tower", "land")
	put(3, "Blood Moon", "enchantment")
	put(1, "Dryad of the Ilysian Grove", "enchantment", "creature")
	if m, _ := landProducedProfileOn(gs, ct); m != 0b11111 {
		t.Fatalf("Dryad newer: Command Tower is every basic type, mask=%05b", m)
	}
}

// Sibling (not on the benchmark): City of Brass under Blood Moon.
func TestMoonLand_CityOfBrassMakesRed(t *testing.T) {
	gs, put := moonGame(t)
	cob := put(1, "City of Brass", "land")
	put(2, "Blood Moon", "enchantment")
	if m, _ := landProducedProfileOn(gs, cob); m != colorLetterBit("R") {
		t.Fatalf("City of Brass under Blood Moon makes only {R}, mask=%05b", m)
	}
	if landCanProduceColorOn(gs, cob, "U") {
		t.Fatal("City of Brass under Blood Moon can't make {U}")
	}
}

func TestMoonLand_UrzasSagaStays(t *testing.T) {
	gs, put := moonGame(t)
	saga := put(1, "Urza's Saga", "enchantment", "land", "saga")
	saga.Counters["lore"] = 2
	put(2, "Blood Moon", "enchantment")
	TickSagaChapters(gs, 1)
	if saga.Counters["lore"] != 2 {
		t.Fatalf("no chapter abilities: no lore counter, lore=%d", saga.Counters["lore"])
	}
	saga.Counters["lore"] = 3
	StateBasedActions(gs)
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Fatal("Urza's Saga without chapter abilities is not sacrificed")
	}
	if m, _ := landProducedProfileOn(gs, saga); m != colorLetterBit("R") {
		t.Fatalf("it is a Mountain: {R}, mask=%05b", m)
	}
}
