package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "When this land enters untapped, you may put target instant or sorcery
// card from your graveyard on top of your library." The trigger exported
// as a plain enters trigger whose text kept "untapped, ", which nothing
// read. Rows are verbatim; four seats; the real land play.
const entersUntappedRows = `{"name": "Mystic Sanctuary", "oracle_text": "({T}: Add {U}.)\nThis land enters tapped unless you control three or more other Islands.\nWhen this land enters untapped, you may put target instant or sorcery card from your graveyard on top of your library.", "type_line": "Land — Island", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mystic Sanctuary", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_tapped_unless", "args": ["you control three or more other islands"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_tapped_unless", "args": ["you control three or more other islands"], "layer": null}, "raw": "this land enters tapped unless you control three or more other islands"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["untapped, you may put target instant or sorcery card from your graveyard on top of your library"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this land enters untapped, you may put target instant or sorcery card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Witch's Cottage", "oracle_text": "({T}: Add {B}.)\nThis land enters tapped unless you control three or more other Swamps.\nWhen this land enters untapped, you may put target creature card from your graveyard on top of your library.", "type_line": "Land — Swamp", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Witch's Cottage", "abilities": [{"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "etb_tapped_unless", "args": ["you control three or more other swamps"]}, "modification": {"__ast_type__": "Modification", "kind": "etb_tapped_unless", "args": ["you control three or more other swamps"], "layer": null}, "raw": "this land enters tapped unless you control three or more other swamps"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["untapped, you may put target creature card from your graveyard on top of your library"], "layer": null}, "intervening_if": null, "raw": "when this land enters untapped, you may put target creature card from your graveyard on top of your library"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func entersUntappedPlay(t *testing.T, land, basic string, basics int, gy ...*gameengine.Card) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(entersUntappedRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(land)
	if !ok {
		t.Fatalf("fixture missing %q", land)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(611)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	for i := 0; i < basics; i++ {
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: basic, Owner: 2, Types: []string{"basic", "land", strings.ToLower(basic)},
			TypeLine: "basic land — " + strings.ToLower(basic)}, Controller: 2, Owner: 2, Flags: map[string]int{}, Counters: map[string]int{}}
		gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, p)
	}
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, gy...)
	gs.Seats[2].Library = append(gs.Seats[2].Library, &gameengine.Card{Name: "Wastes", Owner: 2, Types: []string{"basic", "land"}})
	c := &gameengine.Card{Name: land, Owner: 2, AST: ast, Types: []string{"land"}}
	gs.Seats[2].Hand = append(gs.Seats[2].Hand, c)
	if !PlayLandFromHand(gs, 2, c) {
		t.Fatalf("play %s refused", land)
	}
	gameengine.DrainStack(gs)
	return gs
}

func TestEntersUntapped_MysticSanctuary(t *testing.T) {
	cs := &gameengine.Card{Name: "Counterspell", Owner: 2, Types: []string{"instant"}}
	wurm := &gameengine.Card{Name: "Craw Wurm", Owner: 2, Types: []string{"creature"}}
	gs := entersUntappedPlay(t, "Mystic Sanctuary", "Island", 3, wurm, cs)
	if lib := gs.Seats[2].Library; len(lib) != 2 || lib[0] != cs {
		t.Fatalf("entering untapped: Counterspell goes on top of the library, library=%v", lib)
	}
	cs2 := &gameengine.Card{Name: "Counterspell", Owner: 2, Types: []string{"instant"}}
	gs = entersUntappedPlay(t, "Mystic Sanctuary", "Island", 2, cs2)
	if len(gs.Seats[2].Graveyard) != 1 {
		t.Fatalf("entering tapped (two other Islands): nothing moves, graveyard=%v", gs.Seats[2].Graveyard)
	}
}

// Sibling (not on the benchmark): Witch's Cottage puts a creature card back.
func TestEntersUntapped_WitchsCottage(t *testing.T) {
	cs := &gameengine.Card{Name: "Counterspell", Owner: 2, Types: []string{"instant"}}
	wurm := &gameengine.Card{Name: "Craw Wurm", Owner: 2, Types: []string{"creature"}}
	gs := entersUntappedPlay(t, "Witch's Cottage", "Swamp", 3, cs, wurm)
	if lib := gs.Seats[2].Library; len(lib) != 2 || lib[0] != wurm {
		t.Fatalf("Witch's Cottage untapped: Craw Wurm goes on top, library=%v", lib)
	}
}
