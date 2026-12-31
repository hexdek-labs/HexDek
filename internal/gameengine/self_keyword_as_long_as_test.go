package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "This creature has <keyword> as long as <condition>."
// (conditional_static_self_buff.go selfKeywordAsLongAs): the parsed_tail
// static was read by nothing, so the keyword never came. Verbatim live
// rows, 4 seats, the creature on seat 0.
func selfKwSetup(t *testing.T, name string, colors []string, types ...string) (*GameState, *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(selfKwRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(29)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "precombat_main", "main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	p := addBattlefieldWithAST(gs, 0, name, 2, 2, ast, types...)
	p.Card.Colors = colors
	RegisterContinuousEffectsForPermanent(gs, p)
	gs.InvalidateCharacteristicsCache()
	return gs, p
}

func TestSelfKeywordAsLongAs_ParadiseDruid(t *testing.T) {
	gs, p := selfKwSetup(t, "Paradise Druid", []string{"G"}, "creature", "elf", "druid")
	if !gs.HasKeywordOf(p, "hexproof") {
		t.Fatalf("untapped Paradise Druid lacks hexproof")
	}
	p.Tapped = true
	gs.InvalidateCharacteristicsCache()
	if gs.HasKeywordOf(p, "hexproof") {
		t.Errorf("tapped Paradise Druid still has hexproof")
	}
}

func TestSelfKeywordAsLongAs_Bloodghast(t *testing.T) {
	gs, p := selfKwSetup(t, "Bloodghast", []string{"B"}, "creature", "vampire", "spirit")
	if gs.HasKeywordOf(p, "haste") {
		t.Fatalf("haste while every opponent is at 40")
	}
	gs.Seats[2].Life = 10
	gs.InvalidateCharacteristicsCache()
	if !gs.HasKeywordOf(p, "haste") {
		t.Errorf("no haste with an opponent at 10")
	}
}

const selfKwRows = `{"name": "Toxic Iguanar", "oracle_text": "This creature has deathtouch as long as you control a green permanent. (Any amount of damage a creature with deathtouch deals to a creature is enough to destroy it.)", "type_line": "Creature — Lizard", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Toxic Iguanar", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has deathtouch as long as you control a green permanent"], "layer": null}, "raw": "this creature has deathtouch as long as you control a green permanent"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Paradise Druid", "oracle_text": "This creature has hexproof as long as it's untapped. (It can't be the target of spells or abilities your opponents control.)\n{T}: Add one mana of any color.", "type_line": "Creature — Elf Druid", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Paradise Druid", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has hexproof as long as it's untapped"], "layer": null}, "raw": "this creature has hexproof as long as it's untapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bloodghast", "oracle_text": "This creature can't block.\nThis creature has haste as long as an opponent has 10 or less life.\nLandfall — Whenever a land you control enters, you may return this card from your graveyard to the battlefield.", "type_line": "Creature — Vampire Spirit", "mana_cost": "{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bloodghast", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has haste as long as an opponent has 10 or less life"], "layer": null}, "raw": "this creature has haste as long as an opponent has 10 or less life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, you may return this card from your graveyard to the battlefield"}], "layer": null}, "raw": "landfall - whenever a land you control enters, you may return this card from your graveyard to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
