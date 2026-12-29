package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Elves you control have '{T}: Add {B}.'" (Tyvar Kell) is a mana grant
// (granted_mana.go). The 2026-12-29 re-export writes the line as one
// Static{parsed_tail} string instead of the Activated node the grant reader
// takes, so the elf could not tap for mana (Chromatic Lantern and
// Cryptolith Rite lost theirs the same way). The loader restores the node.
// Row verbatim from the re-export, four seats: an elf with Tyvar Kell out
// pays for a {B} spell; without Tyvar it can't.
func TestQuotedManaGrant_ReexportShape(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(quotedManaGrantRows))
	if err != nil {
		t.Fatal(err)
	}
	tyvarAST, _ := corpus.Get("Tyvar Kell")
	for _, withTyvar := range []bool{true, false} {
		gs := NewGameState(4, rand.New(rand.NewSource(113)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		elf := &Permanent{Card: &Card{Name: "Elvish Visionary", Owner: 0, Types: []string{"creature", "elf", "shaman"}, BasePower: 1, BaseToughness: 1},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, elf)
		if withTyvar {
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{
				Card:       &Card{Name: "Tyvar Kell", AST: tyvarAST, Owner: 0, Types: []string{"legendary", "planeswalker", "tyvar"}},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"loyalty": 3}, Flags: map[string]int{}})
		}
		spell := &Card{Name: "Black Spell", Owner: 0, Types: []string{"instant"}, ManaCostString: "{B}", CMC: 1}
		funded := FundManaForCost(gs, gs.Seats[0], "{B}", 1, spell)
		if funded != withTyvar {
			t.Errorf("Tyvar Kell on the battlefield=%v: the elf paid {B}=%v, want %v", withTyvar, funded, withTyvar)
		}
	}
}

// The re-export also writes attached grants as equip_inline_ability /
// aura_inline_ability (Paradise Mantle, Abundant Growth) and slivers' as
// group_quoted_ability_grant; they load as grants too. Paradise Mantle's
// row verbatim from the re-export: the equipped creature pays {G}; the
// same creature unequipped can't.
func TestQuotedManaGrant_EquipInlineShape(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(equipManaGrantRows))
	if err != nil {
		t.Fatal(err)
	}
	mantleAST, _ := corpus.Get("Paradise Mantle")
	for _, equipped := range []bool{true, false} {
		gs := NewGameState(4, rand.New(rand.NewSource(127)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		bear := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		mantle := &Permanent{Card: &Card{Name: "Paradise Mantle", AST: mantleAST, Owner: 0, Types: []string{"artifact", "equipment"}},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		if equipped {
			mantle.AttachedTo = bear
		}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear, mantle)
		spell := &Card{Name: "Green Spell", Owner: 0, Types: []string{"instant"}, ManaCostString: "{G}", CMC: 1}
		if funded := FundManaForCost(gs, gs.Seats[0], "{G}", 1, spell); funded != equipped {
			t.Errorf("Paradise Mantle attached=%v: the creature paid {G}=%v, want %v", equipped, funded, equipped)
		}
	}
}

const equipManaGrantRows = `{"name": "Paradise Mantle", "oracle_text": "Equipped creature has \"{T}: Add one mana of any color.\"\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{0}", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Paradise Mantle", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_inline_ability", "args": ["{t}: add one mana of any color.", {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature has \"{t}: add one mana of any color.\""}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

const quotedManaGrantRows = `{"name": "Tyvar Kell", "oracle_text": "Elves you control have \"{T}: Add {B}.\"\n+1: Put a +1/+1 counter on up to one target Elf. Untap it. It gains deathtouch until end of turn.\n0: Create a 1/1 green Elf Warrior creature token.\n−6: You get an emblem with \"Whenever you cast an Elf spell, it gains haste until end of turn and you draw two cards.\"", "type_line": "Legendary Planeswalker — Tyvar", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tyvar Kell", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["elves you control have \"{t}: add {b}.\""], "layer": null}, "raw": "elves you control have \"{t}: add {b}.\""}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "elf", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+1: put a +1/+1 counter on up to one target elf"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["deathtouch"], "layer": null}, "raw": "it gains deathtouch until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["0"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["green", "elf", "warrior"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "0: create a 1/1 green elf warrior creature token"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["whenever you cast an elf spell, it gains haste until end of turn and you draw two cards."], "layer": null}, "timing_restriction": null, "raw": "−6: you get an emblem with \"whenever you cast an elf spell, it gains haste until end of turn and you draw two cards.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
