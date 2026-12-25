package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g705 (#743, #882, #887, #923): with Sami, Wildcat Captain out,
// "Spells you cast have affinity for artifacts" never reduced a cost (Wake
// the Past paid 7 with two artifacts, Toggo paid 3 with three). Row is the
// verbatim prod ast_dataset.jsonl entry.
const samiRow = `{"name": "Sami, Wildcat Captain", "oracle_text": "Double strike, vigilance\nSpells you cast have affinity for artifacts. (They cost {1} less to cast for each artifact you control.)", "type_line": "Legendary Creature — Human Artificer Rogue", "mana_cost": "{4}{R}{W}", "cmc": 6.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Sami, Wildcat Captain", "abilities": [{"__ast_type__": "Keyword", "name": "double strike", "args": [], "raw": "double strike"}, {"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_affinity", "args": ["", "artifacts"], "layer": null}, "raw": "spells you cast have affinity for artifacts"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func samiGame(t *testing.T, artifacts int) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(samiRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sami, Wildcat Captain")
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	sami := addBattlefield(gs, 0, "Sami, Wildcat Captain", 4, 4, "creature", "legendary")
	sami.Card.AST = ast
	for i := 0; i < artifacts; i++ {
		addBattlefield(gs, 0, "Rock", 0, 0, "artifact")
	}
	return gs
}

func samiReduction(gs *GameState, seat int, c *Card) int {
	n := 0
	for _, m := range ScanCostModifiers(gs, c, seat) {
		if m.Kind == CostModReduction {
			n += m.Amount
		}
	}
	return n
}

func TestSami_SpellsYouCastHaveAffinityForArtifacts(t *testing.T) {
	gs := samiGame(t, 3)
	toggo := &Card{Name: "Toggo", Owner: 0, Types: []string{"creature"}, CMC: 4, ManaCostString: "{3}{R}", Colors: []string{"R"}}
	if got := samiReduction(gs, 0, toggo); got != 3 {
		t.Fatalf("reduction %d, want 3 (one per artifact)", got)
	}
	bolt := &Card{Name: "Bolt", Owner: 1, Types: []string{"instant"}, CMC: 1}
	if got := samiReduction(gs, 1, bolt); got != 0 {
		t.Fatalf("Sami reduced an opponent's spell by %d", got)
	}
}

func TestSami_CastPaysTheReducedCost(t *testing.T) {
	gs := samiGame(t, 3)
	toggo := &Card{Name: "Toggo", Owner: 0, Types: []string{"creature"}, CMC: 4, ManaCostString: "{3}{R}", Colors: []string{"R"}, BasePower: 2, BaseToughness: 2}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, toggo)
	AddMana(gs, gs.Seats[0], "R", 1, "probe")
	if err := CastSpell(gs, 0, toggo, nil); err != nil {
		t.Fatalf("a {3}{R} spell with three artifacts and Sami out couldn't be cast with {R}: %v", err)
	}
}
