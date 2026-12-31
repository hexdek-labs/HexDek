package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// "Whenever a land / Swamp you control enters, you may return this card
// from your graveyard ..." functions from the graveyard (CR 113.6m); the
// enter observers walked battlefields only. Rows are verbatim; four seats;
// the real land play.
const graveyardEnterRows = `{"name": "Bloodghast", "oracle_text": "This creature can't block.\nThis creature has haste as long as an opponent has 10 or less life.\nLandfall — Whenever a land you control enters, you may return this card from your graveyard to the battlefield.", "type_line": "Creature — Vampire Spirit", "mana_cost": "{B}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Bloodghast", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["this creature has haste as long as an opponent has 10 or less life"], "layer": null}, "raw": "this creature has haste as long as an opponent has 10 or less life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, you may return this card from your graveyard to the battlefield"}], "layer": null}, "raw": "landfall - whenever a land you control enters, you may return this card from your graveyard to the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Veilborn Ghoul", "oracle_text": "This creature can't block.\nWhenever a Swamp you control enters, you may return this card from your graveyard to your hand.", "type_line": "Creature — Zombie", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Veilborn Ghoul", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["cant_block"], "layer": null}, "raw": "this creature can't block"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}}, "intervening_if": null, "raw": "whenever a swamp you control enters, you may return this card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func graveyardEnterGame(t *testing.T, name string, land string) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(graveyardEnterRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(1136)), nil)
	gs.Active, gs.Phase, gs.Step = 3, "main", "precombat_main"
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, &gameengine.Card{Name: name, Owner: 3, AST: ast, Types: []string{"creature"}, BasePower: 2, BaseToughness: 1})
	l := &gameengine.Card{Name: land, Owner: 3, Types: []string{"basic", "land", strings.ToLower(land)}, TypeLine: "basic land — " + strings.ToLower(land)}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, l)
	if !PlayLandFromHand(gs, 3, l) {
		t.Fatal("land play refused")
	}
	gameengine.DrainStack(gs)
	return gs
}

func TestGraveyardEnter_BloodghastReturns(t *testing.T) {
	gs := graveyardEnterGame(t, "Bloodghast", "Swamp")
	if len(gs.Seats[3].Graveyard) != 0 {
		t.Fatalf("Bloodghast returns on landfall, graveyard=%v", gs.Seats[3].Graveyard)
	}
	found := false
	for _, p := range gs.Seats[3].Battlefield {
		if p.Card.Name == "Bloodghast" {
			found = true
		}
	}
	if !found {
		t.Fatal("Bloodghast should be on the battlefield")
	}
}

// Sibling (not on the benchmark): Veilborn Ghoul returns to hand when a
// Swamp enters, and not for a Forest.
func TestGraveyardEnter_VeilbornGhoulToHand(t *testing.T) {
	gs := graveyardEnterGame(t, "Veilborn Ghoul", "Swamp")
	if len(gs.Seats[3].Hand) != 1 || gs.Seats[3].Hand[0].Name != "Veilborn Ghoul" {
		t.Fatalf("a Swamp entering returns Veilborn Ghoul to hand, hand=%v", gs.Seats[3].Hand)
	}
	gs = graveyardEnterGame(t, "Veilborn Ghoul", "Forest")
	if len(gs.Seats[3].Graveyard) != 1 {
		t.Fatal("a Forest does not trigger Veilborn Ghoul")
	}
}
