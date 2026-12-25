package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r5 g404: Lord of the Accursed's "{1}{B}, {T}: All Zombies gain menace
// until end of turn" gave menace only to itself. The effect's filter base is
// the plural "zombies", which matched no permanent (singularize turned it
// into "zomby"), so the grant fell back to the source. Verbatim prod AST row.
const lordAccursedRow = `{"name": "Lord of the Accursed", "oracle_text": "Other Zombies you control get +1/+1.\n{1}{B}, {T}: All Zombies gain menace until end of turn.", "type_line": "Creature — Zombie", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Lord of the Accursed", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other zombies you control get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "menace", "target": {"__ast_type__": "Filter", "base": "zombies", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "{1}{b}, {t}: all zombies gain menace until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestLordOfTheAccursed_AllZombiesGainMenace(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(lordAccursedRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get("Lord of the Accursed")
	if !ok {
		t.Fatal("no row")
	}
	gs := NewGameState(2, rand.New(rand.NewSource(13)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	lord := addBattlefieldWithAST(gs, 0, "Lord of the Accursed", 2, 3, ast, "creature", "zombie")
	mine := addBattlefield(gs, 0, "Wayward Servant", 2, 2, "creature", "zombie")
	theirs := addBattlefield(gs, 1, "Their Zombie", 2, 2, "creature", "zombie")
	bear := addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	gs.Seats[0].ManaPool = 2
	EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.B = 2
	if err := ActivateAbility(gs, 0, lord, 1, nil); err != nil {
		t.Fatalf("activation refused: %v", err)
	}
	DrainStack(gs)
	for _, z := range []*Permanent{lord, mine, theirs} {
		if !gs.HasKeywordOf(z, "menace") {
			t.Errorf("%s (a Zombie) didn't gain menace", z.Card.Name)
		}
	}
	if gs.HasKeywordOf(bear, "menace") {
		t.Error("a non-Zombie gained menace")
	}
}

func TestSingularize_IeSubtypes(t *testing.T) {
	for in, want := range map[string]string{"zombies": "zombie", "faeries": "faerie", "goblins": "goblin", "elves": "elf"} {
		if got := singularize(in); got != want {
			t.Errorf("singularize(%q) = %q, want %q", in, got, want)
		}
	}
}
