package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13 (g1204, g1206): Simic Growth Chamber and Azorius Chancery
// tapped for one mana. Oracle: "{T}: Add {G}{U}" / "{T}: Add {W}{U}". The
// land tap shortcut read only a colour mask from the mana ability, so a
// multi-symbol pool collapsed to one mana of one colour.

func bounceLandGame(t *testing.T, name string) (*GameState, *Seat, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(bounceLandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
	gs.Cards = corpus
	seat := gs.Seats[2]
	land := &Permanent{Card: &Card{Name: name, AST: ast, Owner: 2, Types: []string{"land"}},
		Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	seat.Battlefield = append(seat.Battlefield, land)
	return gs, seat, land
}

func TestBounceLand_TapForColorAddsBoth(t *testing.T) {
	gs, seat, land := bounceLandGame(t, "Azorius Chancery")
	if !TapLandForColor(gs, seat, land, "U") {
		t.Fatal("tap failed")
	}
	if seat.Mana.W != 1 || seat.Mana.U != 1 || seat.Mana.Total() != 2 {
		t.Fatalf("Azorius Chancery tapped for U gave W=%d U=%d total=%d; want {W}{U}", seat.Mana.W, seat.Mana.U, seat.Mana.Total())
	}
}

func TestBounceLand_TapForManaAddsBoth(t *testing.T) {
	gs, seat, land := bounceLandGame(t, "Simic Growth Chamber")
	if !TapLandForMana(gs, seat, land, nil) {
		t.Fatal("tap failed")
	}
	if seat.Mana.G != 1 || seat.Mana.U != 1 || seat.Mana.Total() != 2 {
		t.Fatalf("Simic Growth Chamber gave G=%d U=%d total=%d; want {G}{U}", seat.Mana.G, seat.Mana.U, seat.Mana.Total())
	}
	if got := AvailableManaEstimate(gs, seat); got != 2 {
		t.Errorf("estimate after tapping = %d, want 2 (the floating {G}{U})", got)
	}
}

func TestBounceLand_ColorlessPairAndKaroo(t *testing.T) {
	gs, seat, land := bounceLandGame(t, "Guildless Commons")
	TapLandForMana(gs, seat, land, nil)
	if seat.Mana.C != 2 {
		t.Errorf("Guildless Commons gave C=%d, want 2", seat.Mana.C)
	}
	gs2, seat2, atoll := bounceLandGame(t, "Coral Atoll")
	TapLandForColor(gs2, seat2, atoll, "U")
	if seat2.Mana.U != 1 || seat2.Mana.C != 1 {
		t.Errorf("Coral Atoll gave U=%d C=%d, want {C}{U}", seat2.Mana.U, seat2.Mana.C)
	}
}

func TestBounceLand_EstimateCountsTheWholeTap(t *testing.T) {
	gs, seat, _ := bounceLandGame(t, "Azorius Chancery")
	if got := AvailableManaEstimate(gs, seat); got != 2 {
		t.Errorf("AvailableManaEstimate = %d, want 2", got)
	}
	est := AvailableColoredManaEstimate(gs, seat)
	if est.Fixed[manaSlotW] != 1 || est.Fixed[manaSlotU] != 1 {
		t.Errorf("coloured estimate W=%d U=%d, want 1 and 1", est.Fixed[manaSlotW], est.Fixed[manaSlotU])
	}
}

// Mishra's Workshop's {C}{C}{C} may be spent only on artifact spells
// (land_spend_restriction.go): it never hands out unrestricted mana, and
// with no artifact spell to pay for it isn't tapped at all.
func TestBounceLand_SpendRestrictedBundleUnchanged(t *testing.T) {
	gs, seat, land := bounceLandGame(t, "Mishra's Workshop")
	TapLandForMana(gs, seat, land, nil)
	if seat.Mana.Total() != 0 || land.Tapped {
		t.Errorf("Mishra's Workshop with no artifact spell: pool %+v, tapped %v; want nothing", *seat.Mana, land.Tapped)
	}
	seat.Hand = append(seat.Hand, &Card{Name: "Artifact", Types: []string{"artifact"}, TypeLine: "Artifact", ManaCostString: "{3}"})
	TapLandForMana(gs, seat, land, nil)
	p := seat.Mana
	if p.W+p.U+p.B+p.R+p.G+p.C+p.Any != 0 || p.Total() != 3 {
		t.Errorf("Mishra's Workshop for an artifact: pool %+v, want three restricted {C} only", *p)
	}
}

// Verbatim prod ast_dataset.jsonl rows.
const bounceLandRows = `
{"name": "Simic Growth Chamber", "oracle_text": "This land enters tapped.\nWhen this land enters, return a land you control to its owner's hand.\n{T}: Add {G}{U}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Simic Growth Chamber", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, return a land you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {g}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Azorius Chancery", "oracle_text": "This land enters tapped.\nWhen this land enters, return a land you control to its owner's hand.\n{T}: Add {W}{U}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Azorius Chancery", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, return a land you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{w}", "generic": 0, "color": ["W"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {w}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Coral Atoll", "oracle_text": "This land enters tapped.\nWhen this land enters, sacrifice it unless you return an untapped Island you control to its owner's hand.\n{T}: Add {C}{U}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Coral Atoll", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, sacrifice it unless you return an untapped island you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mishra's Workshop", "oracle_text": "{T}: Add {C}{C}{C}. Spend this mana only to cast artifact spells.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mishra's Workshop", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}{c}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast artifact spells"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Guildless Commons", "oracle_text": "This land enters tapped.\nWhen this land enters, return a land you control to its owner's hand.\n{T}: Add {C}{C}.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Guildless Commons", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "land", "quantifier": "one", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters, return a land you control to its owner's hand"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
