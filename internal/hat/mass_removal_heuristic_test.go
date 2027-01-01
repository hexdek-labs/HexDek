package hat

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Yggdrasil activated Elspeth, Sun's Champion's "−3: Destroy all creatures
// with power 4 or greater" with no such creature on the table instead of
// making three Soldiers (MAS decision board use-the-planeswalker). A mass
// removal ability that would remove none of the opponents' permanents now
// scores below passing. Rows are verbatim.
const massRemovalRows = `{"name": "Elspeth, Sun's Champion", "oracle_text": "+1: Create three 1/1 white Soldier creature tokens.\n−3: Destroy all creatures with power 4 or greater.\n−7: You get an emblem with \"Creatures you control get +2/+2 and have flying.\"", "type_line": "Legendary Planeswalker — Elspeth", "mana_cost": "{4}{W}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Elspeth, Sun's Champion", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 3, "pt": [1, 1], "types": ["white", "soldier"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "timing_restriction": null, "raw": "+1: create three 1/1 white soldier creature tokens"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "−3: destroy all creatures with power 4 or greater"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["creatures you control get +2/+2 and have flying."], "layer": null}, "timing_restriction": null, "raw": "−7: you get an emblem with \"creatures you control get +2/+2 and have flying.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Nevinyrral's Disk", "oracle_text": "This artifact enters tapped.\n{1}, {T}: Destroy all artifacts, creatures, and enchantments.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Nevinyrral's Disk", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this artifact enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{1}, {t}: destroy all artifacts, creatures, and enchantments"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func massRemovalSetup(t *testing.T, name string, types ...string) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(massRemovalRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := newTestGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, Owner: 0, AST: a, Types: types}, Controller: 0, Owner: 0,
		Flags: map[string]int{}, Counters: map[string]int{"loyalty": 4}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
	return gs, p
}

func addCreature(gs *gameengine.GameState, seat int, name string, pw, tg int) {
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, &gameengine.Permanent{
		Card: &gameengine.Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: pw, BaseToughness: tg},
		Controller: seat, Owner: seat, Flags: map[string]int{}, Counters: map[string]int{}})
}

func TestMassRemovalHeuristic_ElspethMinusThree(t *testing.T) {
	gs, el := massRemovalSetup(t, "Elspeth, Sun's Champion", "legendary", "planeswalker")
	addCreature(gs, 1, "Llanowar Elves", 1, 1)
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	minus := gameengine.Activation{Permanent: el, Ability: 1}
	if s := h.activationHeuristic(gs, 0, &minus); s >= 0 {
		t.Fatalf("−3 with no creature of power 4 or greater scores below passing, got %v", s)
	}
	addCreature(gs, 2, "Craw Wurm", 6, 4)
	gs.InvalidateCharacteristicsCache()
	if s := h.activationHeuristic(gs, 0, &minus); s < 0 {
		t.Fatalf("with an opponent's 6/4 the −3 is not penalized, got %v", s)
	}
}

// Sibling (not on the benchmark): Nevinyrral's Disk with nothing of the
// opponents' to destroy.
func TestMassRemovalHeuristic_NevinyrralsDisk(t *testing.T) {
	gs, disk := massRemovalSetup(t, "Nevinyrral's Disk", "artifact")
	addCreature(gs, 0, "Grizzly Bears", 2, 2)
	h := NewYggdrasilHatWithNoise(nil, 50, 0)
	act := gameengine.Activation{Permanent: disk, Ability: 1}
	if s := h.activationHeuristic(gs, 0, &act); s >= 0 {
		t.Fatalf("the Disk would destroy only its own side: below passing, got %v", s)
	}
}
