package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r13: Imprisoned in the Moon on Steam Vents (g1201) and Song of the
// Dryads on Castle Doom (g1206) stripped the land's abilities in the layer
// system, but the land tapper read the printed card: Steam Vents kept
// making {U} and Castle Doom kept making blue for the rest of the game.

func auraLandManaGame(t *testing.T, landName, auraName string) (*GameState, *Seat, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(auraLandRows) + "\n" + strings.TrimSpace(auraLandManaRows)))
	if err != nil {
		t.Fatal(err)
	}
	landAST, ok := corpus.Get(landName)
	if !ok {
		t.Fatalf("no row %q", landName)
	}
	auraAST, ok := corpus.Get(auraName)
	if !ok {
		t.Fatalf("no row %q", auraName)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
	types := []string{"land"}
	tl := "Land"
	if landName == "Steam Vents" {
		types = append(types, "island", "mountain")
		tl = "Land — Island Mountain"
	}
	land := &Permanent{Card: &Card{Name: landName, AST: landAST, Owner: 3, Types: types, TypeLine: tl},
		Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, land)
	aura := &Permanent{Card: &Card{Name: auraName, AST: auraAST, Owner: 3, Types: []string{"enchantment", "aura"}, TypeLine: "Enchantment — Aura"},
		Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	aura.AttachedTo = land
	gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, aura)
	RegisterContinuousEffectsForPermanent(gs, aura)
	gs.InvalidateCharacteristicsCache()
	gs.Seats[3].Hand = []*Card{{Name: "Blue Spell", Owner: 3, Types: []string{"instant"}, ManaCostString: "{U}"}}
	return gs, gs.Seats[3], land
}

func TestAuraLandMana_ImprisonedSteamVentsMakesOnlyColorless(t *testing.T) {
	gs, seat, vents := auraLandManaGame(t, "Steam Vents", "Imprisoned in the Moon")
	if TapLandForColor(gs, seat, vents, "U") {
		t.Fatal("Steam Vents under Imprisoned in the Moon tapped for {U}")
	}
	if !TapLandForMana(gs, seat, vents, nil) {
		t.Fatal("Steam Vents under Imprisoned in the Moon could not tap for {C}")
	}
	if seat.Mana.C != 1 || seat.Mana.Total() != 1 {
		t.Fatalf("pool C=%d total=%d (U=%d R=%d), want one {C}", seat.Mana.C, seat.Mana.Total(), seat.Mana.U, seat.Mana.R)
	}
}

func TestAuraLandMana_SongCastleDoomMakesOnlyGreen(t *testing.T) {
	gs, seat, doom := auraLandManaGame(t, "Castle Doom", "Song of the Dryads")
	if TapLandForColor(gs, seat, doom, "U") {
		t.Fatal("Castle Doom under Song of the Dryads tapped for {U}")
	}
	if !TapLandForMana(gs, seat, doom, nil) {
		t.Fatal("Castle Doom under Song of the Dryads could not tap for {G}")
	}
	if seat.Mana.G != 1 || seat.Mana.Total() != 1 {
		t.Fatalf("pool G=%d total=%d, want one {G} (it is a Forest)", seat.Mana.G, seat.Mana.Total())
	}
	est := AvailableColoredManaEstimate(gs, seat)
	if est.Fixed[manaSlotU] != 0 {
		t.Errorf("estimate still counts blue from Castle Doom")
	}
}

// Verbatim prod ast_dataset.jsonl rows (the auras are in auraLandRows).
const auraLandManaRows = `
{"name": "Steam Vents", "oracle_text": "({T}: Add {U} or {R}.)\nAs this land enters, you may pay 2 life. If you don't, it enters tapped.", "type_line": "Land — Island Mountain", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Steam Vents", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "paid_optional_cost", "args": ["pay 2 life"]}, "body": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}}, "intervening_if": null, "timing_restriction": null, "raw": "as this land enters, you may pay 2 life. if you don't, it enters tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Castle Doom", "oracle_text": "{T}: Add {C}.\n{T}: Add one mana of any color. Spend this mana only to cast an artifact spell.\n{3}, {T}, Sacrifice an artifact: Create a 3/3 colorless Robot Villain artifact creature token named Doombot. Activate only as a sorcery.", "type_line": "Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Castle Doom", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "mana_restriction", "args": [], "layer": null}, "raw": "spend this mana only to cast an artifact spell"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{3}", "generic": 3, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 3/3 colorless robot villain artifact creature token named doombot"], "layer": null}, "timing_restriction": "sorcery", "raw": "{3}, {t}, sacrifice an artifact: create a 3/3 colorless robot villain artifact creature token named doombot"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
