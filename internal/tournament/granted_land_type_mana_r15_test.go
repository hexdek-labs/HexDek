package tournament

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
	"github.com/hexdek/hexdek/internal/hat"
)

// Tape r15 g1402 / g1406: Urborg, Tomb of Yawgmoth ("Each land is a Swamp
// in addition to its other land types") and Yavimaya, Cradle of Growth
// ("... a Forest ...") get their only mana from the basic land type their
// own static grants. Urborg was S0's only land and S0 never cast a spell
// all game. These run a real main phase in a 4-seat game. Rows are
// verbatim prod ast_dataset.jsonl.

func grantedTypeMainPhase(t *testing.T, perms []string, hand ...*gameengine.Card) *gameengine.GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(grantedLandTypeRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := gameengine.NewGameState(4, rand.New(rand.NewSource(15)), nil)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Active, gs.Turn = 0, 3
	gs.Phase, gs.Step = "main", "precombat_main"
	for i, s := range gs.Seats {
		s.Hat = &hat.GreedyHat{}
		s.Library = []*gameengine.Card{{Name: "Library Card", Owner: i}}
	}
	for _, name := range perms {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		types, tl := []string{"land"}, "Land"
		if name == "Prismatic Omen" {
			types, tl = []string{"enchantment"}, "Enchantment"
		}
		p := &gameengine.Permanent{Card: &gameengine.Card{Name: name, AST: ast, Owner: 0, Types: types, TypeLine: tl},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, p)
		gameengine.RegisterContinuousEffectsForPermanent(gs, p)
	}
	gs.InvalidateCharacteristicsCache()
	for _, h := range hand {
		h.Owner = 0
	}
	gs.Seats[0].Hand = hand
	runMainPhase(gs, 0, true)
	return gs
}

func grantedTypeCreature(name, cost, color string) *gameengine.Card {
	return &gameengine.Card{Name: name, Types: []string{"creature", "spirit"}, TypeLine: "Creature — Spirit",
		BasePower: 1, BaseToughness: 1, CMC: 1, ManaCostString: cost, Colors: []string{color}}
}

func grantedTypeInHand(gs *gameengine.GameState, name string) bool {
	for _, c := range gs.Seats[0].Hand {
		if c.Name == name {
			return true
		}
	}
	return false
}

func TestGrantedLandType_UrborgPaysForABlackSpell(t *testing.T) {
	gs := grantedTypeMainPhase(t, []string{"Urborg, Tomb of Yawgmoth"}, grantedTypeCreature("Black Creature", "{B}", "B"))
	if grantedTypeInHand(gs, "Black Creature") {
		t.Fatal("Urborg (a Swamp by its own static) didn't pay {B}")
	}
}

func TestGrantedLandType_UrborgPaysForSolRing(t *testing.T) {
	ring := &gameengine.Card{Name: "Sol Ring", Types: []string{"artifact"}, TypeLine: "Artifact", CMC: 1, ManaCostString: "{1}"}
	gs := grantedTypeMainPhase(t, []string{"Urborg, Tomb of Yawgmoth"}, ring)
	if grantedTypeInHand(gs, "Sol Ring") {
		t.Fatal("Urborg didn't pay {1} for Sol Ring (g1402)")
	}
}

func TestGrantedLandType_YavimayaPaysForAGreenSpell(t *testing.T) {
	gs := grantedTypeMainPhase(t, []string{"Yavimaya, Cradle of Growth"}, grantedTypeCreature("Green Creature", "{G}", "G"))
	if grantedTypeInHand(gs, "Green Creature") {
		t.Fatal("Yavimaya (a Forest by its own static) didn't pay {G}")
	}
}

func TestGrantedLandType_PrismaticOmenMakesYavimayaTapForBlue(t *testing.T) {
	gs := grantedTypeMainPhase(t, []string{"Yavimaya, Cradle of Growth", "Prismatic Omen"}, grantedTypeCreature("Blue Creature", "{U}", "U"))
	if grantedTypeInHand(gs, "Blue Creature") {
		t.Fatal("under Prismatic Omen Yavimaya is an Island too, but it didn't pay {U}")
	}
}

func TestGrantedLandType_StillOnlyItsColours(t *testing.T) {
	gs := grantedTypeMainPhase(t, []string{"Urborg, Tomb of Yawgmoth"}, grantedTypeCreature("Red Creature", "{R}", "R"))
	if !grantedTypeInHand(gs, "Red Creature") {
		t.Fatal("Urborg paid {R}")
	}
}

const grantedLandTypeRows = `
{"name": "Stormtide Leviathan", "oracle_text": "Islandwalk (This creature can't be blocked as long as defending player controls an Island.)\nAll lands are Islands in addition to their other types.\nCreatures without flying or islandwalk can't attack.", "type_line": "Creature — Leviathan", "mana_cost": "{5}{U}{U}{U}", "cmc": 8.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Stormtide Leviathan", "abilities": [{"__ast_type__": "Keyword", "name": "islandwalk", "args": [], "raw": "islandwalk"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["all lands are islands in addition to their other types"], "layer": null}, "raw": "all lands are islands in addition to their other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures without flying or islandwalk can't attack"], "layer": null}, "raw": "creatures without flying or islandwalk can't attack"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yavimaya, Cradle of Growth", "oracle_text": "Each land is a Forest in addition to its other land types.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Yavimaya, Cradle of Growth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land is a forest in addition to its other land types"], "layer": null}, "raw": "each land is a forest in addition to its other land types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prismatic Omen", "oracle_text": "Lands you control are every basic land type in addition to their other types.", "type_line": "Enchantment", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Prismatic Omen", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["lands you control are every basic land type in addition to their other types"], "layer": null}, "raw": "lands you control are every basic land type in addition to their other types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urborg, Tomb of Yawgmoth", "oracle_text": "Each land is a Swamp in addition to its other land types.", "type_line": "Legendary Land", "mana_cost": "", "cmc": 0.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urborg, Tomb of Yawgmoth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each land is a swamp in addition to its other land types"], "layer": null}, "raw": "each land is a swamp in addition to its other land types"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
