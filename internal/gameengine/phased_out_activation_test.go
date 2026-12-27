package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r20 g1902 #1050-#1840: Robe of Stars ("{1}{W}: Equipped creature
// phases out") phased out Lyse Hext and itself every upkeep and was then
// activated again, while phased out, 2-5 times a turn, dragging the game
// to T43. A phased-out permanent is treated as though it doesn't exist
// (CR 702.26b): its abilities can't be activated. Verbatim prod row, 4
// seats.
func TestPhasedOutPermanentCannotActivate(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(robeOfStarsRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Robe of Stars")
	for _, phased := range []bool{false, true} {
		gs := NewGameState(4, rand.New(rand.NewSource(20)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 3, 32, "beginning", "upkeep"
		lyse := &Permanent{Card: &Card{Name: "Lyse Hext", Owner: 3, Types: []string{"legendary", "creature"}, BasePower: 2, BaseToughness: 2},
			Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}, PhasedOut: phased}
		robe := &Permanent{Card: &Card{Name: "Robe of Stars", AST: ast, Owner: 3, Types: []string{"artifact", "equipment"}},
			Controller: 3, Owner: 3, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}, PhasedOut: phased}
		robe.AttachedTo = lyse
		gs.Seats[3].Battlefield = append(gs.Seats[3].Battlefield, lyse, robe)
		AddMana(gs, gs.Seats[3], "W", 2, "probe")
		err := ActivateAbility(gs, 3, robe, 1, nil)
		DrainStack(gs)
		pool := EnsureTypedPool(gs.Seats[3])
		if phased {
			if err == nil {
				t.Errorf("a phased-out Robe of Stars was activated")
			}
			if pool.W != 2 {
				t.Errorf("a refused activation of a phased-out Robe spent mana (W 2 -> %d)", pool.W)
			}
			continue
		}
		if err != nil {
			t.Errorf("Robe of Stars (phased in): %v", err)
		}
		if !lyse.PhasedOut {
			t.Errorf("Robe of Stars (phased in) did not phase out its creature")
		}
	}
}

const robeOfStarsRows = `{"name": "Robe of Stars", "oracle_text": "Equipped creature gets +0/+3.\nAstral Projection — {1}{W}: Equipped creature phases out. (Treat it and anything attached to it as though they don't exist until its controller's next turn.)\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Robe of Stars", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [0, 3, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +0/+3"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["astral projection - {1}{w}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["equipped creature phases out"], "layer": null}, "timing_restriction": null, "raw": "astral projection - {1}{w}: equipped creature phases out"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
