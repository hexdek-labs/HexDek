package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "If you control a commander, you may cast this spell without paying its
// mana cost" is an alternative cost of {0} (CR 118.9) offered to every
// card that prints it, not only to Fierce Guardianship (by name, as a
// response). Flawless Maneuver cast from an empty pool while its caster
// controls their commander resolves; without the commander on the
// battlefield it is refused. Real row, CastSpell, validator on, four
// seats.
func TestCommanderFree_CastForZeroWithACommander(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(commanderFreeRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Flawless Maneuver")
	giantAST, _ := corpus.Get("Hill Giant")
	for _, onBattlefield := range []bool{true, false} {
		gs := NewGameState(4, rand.New(rand.NewSource(67)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
		gs.CommanderFormat = true
		gs.Legality = NewLegalityValidator(67)
		cmdr := &Card{Name: "Hill Giant", AST: giantAST, Owner: 0, Types: []string{"legendary", "creature", "giant"}, BasePower: 3, BaseToughness: 3}
		gs.Seats[0].CommanderNames = []string{"Hill Giant"}
		if onBattlefield {
			gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{Card: cmdr, Controller: 0, Owner: 0,
				Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
		} else {
			gs.Seats[0].CommandZone = append(gs.Seats[0].CommandZone, cmdr)
		}
		c := &Card{Name: "Flawless Maneuver", AST: ast, Owner: 0, Types: []string{"instant"}, Colors: []string{"W"}, ManaCostString: "{2}{W}", CMC: 3}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
		err := CastSpell(gs, 0, c, nil)
		if onBattlefield {
			if err != nil {
				t.Fatalf("Flawless Maneuver with my commander out and no mana: %v", err)
			}
			if v := violationsByRule(gs.Legality, "601.2f-h"); len(v) != 0 {
				t.Errorf("free cast flagged as a cost violation: %v", v)
			}
		} else if err == nil {
			t.Errorf("Flawless Maneuver was cast for free with the commander in the command zone")
		}
	}
}

const commanderFreeRows = `{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature — Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Flawless Maneuver", "oracle_text": "If you control a commander, you may cast this spell without paying its mana cost.\nCreatures you control gain indestructible until end of turn.", "type_line": "Instant", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Flawless Maneuver", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander, you may cast this spell without paying its mana cost"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "creatures_gain_keyword_eot", "args": ["indestructible"], "layer": "6"}, "raw": "creatures you control gain indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
