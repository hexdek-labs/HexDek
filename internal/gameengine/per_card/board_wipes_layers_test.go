package per_card

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Destroy all creatures" destroys what is a creature NOW, after continuous
// effects (CR 613): a creature turned into a land by Song of the Dryads is
// not a creature and survives. The board-wipe handlers read the printed
// types (Permanent.IsCreature), so they destroyed it anyway. Damnation's
// "they can't be regenerated" still applies. Real rows, CastSpell with
// the registered handlers, four seats.
func TestBoardWipes_DestroyWhatIsACreatureNow(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(boardWipeRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *gameengine.Card {
		ast, _ := corpus.Get(n)
		c := &gameengine.Card{Name: n, AST: ast}
		return c
	}
	for _, tc := range []struct {
		wipe, color string
		cost        int
		noRegen     bool
	}{
		{"Damnation", "B", 4, true},
		{"Day of Judgment", "W", 4, false},
		{"Vanquish the Horde", "W", 8, false},
	} {
		gs := gameengine.NewGameState(4, rand.New(rand.NewSource(41)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 7, "main", "precombat_main"
		giant := &gameengine.Permanent{Card: get("Hill Giant"), Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		giant.Card.Owner, giant.Card.Types, giant.Card.BasePower, giant.Card.BaseToughness = 1, []string{"creature", "giant"}, 3, 3
		wurm := &gameengine.Permanent{Card: get("Craw Wurm"), Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		wurm.Card.Owner, wurm.Card.Types, wurm.Card.BasePower, wurm.Card.BaseToughness = 2, []string{"creature", "wurm"}, 6, 4
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, giant)
		gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, wurm)
		song := get("Song of the Dryads")
		song.Owner, song.Types, song.ManaCostString, song.CMC = 0, []string{"enchantment", "aura"}, "{2}{G}", 3
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, song)
		gameengine.AddMana(gs, gs.Seats[0], "G", 3, "probe")
		if err := gameengine.CastSpell(gs, 0, song, []gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: giant, Seat: 1}}); err != nil {
			t.Fatalf("Song of the Dryads: %v", err)
		}
		gameengine.DrainStack(gs)
		if gs.IsCreatureOf(giant) {
			t.Fatalf("%s: Song of the Dryads did not make the Hill Giant a land — fixture broken", tc.wipe)
		}
		gameengine.GrantRegenerationShield(gs, wurm)
		w := get(tc.wipe)
		w.Owner, w.Types, w.CMC = 0, []string{"sorcery"}, tc.cost
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, w)
		gameengine.AddMana(gs, gs.Seats[0], tc.color, tc.cost, "probe")
		if err := gameengine.CastSpell(gs, 0, w, nil); err != nil {
			t.Fatalf("%s: %v", tc.wipe, err)
		}
		gameengine.DrainStack(gs)
		gameengine.StateBasedActions(gs)
		on := func(seat int, p *gameengine.Permanent) bool {
			for _, x := range gs.Seats[seat].Battlefield {
				if x == p {
					return true
				}
			}
			return false
		}
		if !on(1, giant) {
			t.Errorf("%s destroyed the Hill Giant that Song of the Dryads made a land", tc.wipe)
		}
		if tc.noRegen && on(2, wurm) {
			t.Errorf("%s: the Craw Wurm regenerated, but it can't be regenerated", tc.wipe)
		}
		if !tc.noRegen && !on(2, wurm) {
			t.Errorf("%s: the Craw Wurm's regeneration shield did not save it", tc.wipe)
		}
	}
}

const boardWipeRows = `{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Craw Wurm", "oracle_text": "", "type_line": "Creature — Wurm", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Craw Wurm", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Song of the Dryads", "oracle_text": "Enchant permanent\nEnchanted permanent is a colorless Forest land.", "type_line": "Enchantment — Aura", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Song of the Dryads", "abilities": [{"__ast_type__": "Keyword", "name": "enchant permanent", "args": [], "raw": "enchant permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_state", "args": ["a colorless forest land", {"__ast_type__": "Filter", "base": "enchanted_permanent", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "enchanted permanent is a colorless forest land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vanquish the Horde", "oracle_text": "This spell costs {1} less to cast for each creature on the battlefield.\nDestroy all creatures.", "type_line": "Sorcery", "mana_cost": "{6}{W}{W}", "cmc": 8.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Vanquish the Horde", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "this_spell_colored_cost_reduce", "args": ["{1}", "for each creature on the battlefield"], "layer": null}, "raw": "this spell costs {1} less to cast for each creature on the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Day of Judgment", "oracle_text": "Destroy all creatures.", "type_line": "Sorcery", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Day of Judgment", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Damnation", "oracle_text": "Destroy all creatures. They can't be regenerated.", "type_line": "Sorcery", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Damnation", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail", "args": [], "layer": null}, "raw": "they can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
