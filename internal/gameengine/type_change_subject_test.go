package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// type_change_subject had no reader: "this creature becomes colorless until
// end of turn" (Ancient Kavu), "target land becomes the basic land type of
// your choice until end of turn" (Dream Thrush). Rows from a candidate
// export of main; 4 seats.
const typeChangeSubjectRows = `
{"name": "Dream Thrush", "oracle_text": "Flying\n{T}: Target land becomes the basic land type of your choice until end of turn.", "type_line": "Creature — Bird", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Dream Thrush", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "type_change_subject", "args": [["subj", "target land"], ["to", "the basic land type of your choice"]], "layer": null}, "timing_restriction": null, "raw": "{t}: target land becomes the basic land type of your choice until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ancient Kavu", "oracle_text": "{2}: This creature becomes colorless until end of turn.", "type_line": "Creature — Kavu", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Ancient Kavu", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "type_change_subject", "args": [["subj", "this creature"], ["to", "colorless"]], "layer": null}, "timing_restriction": null, "raw": "{2}: this creature becomes colorless until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func typeChangeGame(t *testing.T) (*GameState, func(string) *Permanent) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(typeChangeSubjectRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(1001)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	put := func(name string) *Permanent {
		ast, ok := c.Get(name)
		if !ok {
			t.Fatalf("no row for %s", name)
		}
		p := addBattlefield(gs, 0, name, 2, 2, "creature")
		p.Card.AST = ast
		p.Card.Colors = []string{"R"}
		return p
	}
	return gs, put
}

func TestTypeChange_AncientKavuColorless(t *testing.T) {
	gs, put := typeChangeGame(t)
	kavu := put("Ancient Kavu")
	gs.Seats[0].ManaPool = 5
	if err := ActivateAbility(gs, 0, kavu, 0, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if cs := GetEffectiveCharacteristics(gs, kavu).Colors; len(cs) != 0 {
		t.Fatalf("Ancient Kavu is colorless until end of turn: %v", cs)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if cs := GetEffectiveCharacteristics(gs, kavu).Colors; len(cs) != 1 || cs[0] != "R" {
		t.Fatalf("red again after the turn: %v", cs)
	}
}

// Sibling: Dream Thrush, an opponent's Tropical Island becomes one basic
// land type and loses the others until end of turn.
func TestTypeChange_DreamThrushLandType(t *testing.T) {
	gs, put := typeChangeGame(t)
	thrush := put("Dream Thrush")
	trop := addBattlefield(gs, 1, "Tropical Island", 0, 0, "land", "forest", "island")
	if err := ActivateAbility(gs, 0, thrush, 1, []Target{{Kind: TargetKindPermanent, Permanent: trop, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	n := 0
	for _, b := range []string{"forest", "island", "swamp", "mountain", "plains"} {
		if gs.HasSubtypeOf(trop, b) {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("exactly one basic land type, got %d", n)
	}
}
