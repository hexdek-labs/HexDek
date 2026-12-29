package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// A spree spell pays each chosen mode's additional cost (CR 702.172a) on
// top of its mana cost; the legality cost check expected only the mana
// cost, so Unfortunate Accident ({B} + {1} for the Mercenary mode) read
// "announced 1, spent 2, over-paid" (judge seed 7 on the live
// re-export). Row verbatim from the re-export, CastSpell with the
// validator on, four seats.
func TestLegality_SpreeModeCostNotFlagged(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(spreeLegalityRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Unfortunate Accident")
	gs := NewGameState(4, rand.New(rand.NewSource(131)), nil)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
	gs.Legality = NewLegalityValidator(131)
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}})
	c := &Card{Name: "Unfortunate Accident", AST: ast, Owner: 0, Types: []string{"instant"}, Colors: []string{"B"}, ManaCostString: "{B}", CMC: 1}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "B", 1, "probe")
	AddMana(gs, gs.Seats[0], "C", 1, "probe")
	if err := CastSpell(gs, 0, c, nil); err != nil {
		t.Fatalf("Unfortunate Accident: %v", err)
	}
	if got := EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
		t.Fatalf("pool %d after {B} + the {1} mode with 2 mana, want 0 — fixture broken", got)
	}
	if v := violationsByRule(gs.Legality, "601.2f-h"); len(v) != 0 {
		t.Errorf("spree mode cost flagged as a cost violation: %v", v)
	}
}

const spreeLegalityRows = `{"name": "Unfortunate Accident", "oracle_text": "Spree (Choose one or more additional costs.)\n+ {2}{B} — Destroy target creature.\n+ {1} — Create a 1/1 red Mercenary creature token with \"{T}: Target creature you control gets +1/+0 until end of turn. Activate only as a sorcery.\"", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Unfortunate Accident", "abilities": [{"__ast_type__": "Keyword", "name": "spree", "args": [], "raw": "spree"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spree_mode", "args": ["{2}{b}", "destroy target creature", true], "layer": null}, "raw": "+ {2}{b} - destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spree_mode", "args": ["{1}", "create a 1/1 red mercenary creature token with \"{t}: target creature you control gets +1/+0 until end of turn. activate only as a sorcery.\"", true], "layer": null}, "raw": "+ {1} - create a 1/1 red mercenary creature token with \"{t}: target creature you control gets +1/+0 until end of turn. activate only as a sorcery.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
