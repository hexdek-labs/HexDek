package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220 — commander lords and landwalk tails. Rows are the prod AST export
// verbatim (layer null, kind tribe_yours_anthem_have).
const commanderLordRows = `
{"name": "Bastion Protector", "oracle_text": "Commander creatures you control get +2/+2 and have indestructible.", "type_line": "Creature — Human Soldier", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Bastion Protector", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribe_yours_anthem_have", "args": ["commander", 2, 2, "indestructible"], "layer": null}, "raw": "commander creatures you control get +2/+2 and have indestructible"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bloodsworn Steward", "oracle_text": "Flying\nCommander creatures you control get +2/+2 and have haste.", "type_line": "Creature — Vampire Knight", "mana_cost": "{2}{R}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Bloodsworn Steward", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribe_yours_anthem_have", "args": ["commander", 2, 2, "haste"], "layer": null}, "raw": "commander creatures you control get +2/+2 and have haste"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestLord_CommanderCreaturesYouControl(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(commanderLordRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, kw string
	}{
		{"Bloodsworn Steward", "haste"},
		{"Bastion Protector", "indestructible"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newFixtureGame(t)
			gs.CommanderFormat = true
			gs.Seats[0].CommanderNames = []string{"My Commander"}
			gs.Seats[1].CommanderNames = []string{"Their Commander"}
			cmdr := lordCreature(gs, 0, "My Commander", "Legendary Creature — Human")
			other := lordCreature(gs, 0, "Grizzly Bears", "Creature — Bear")
			theirs := lordCreature(gs, 1, "Their Commander", "Legendary Creature — Human")
			tok := lordCreature(gs, 0, "My Commander", "Legendary Creature — Human")
			tok.Card.Types = append(tok.Card.Types, "token")
			castLord(t, gs, c, tc.name, "Creature — Human", []string{"creature"})
			gs.InvalidateCharacteristicsCache()
			if got := lordPT(gs, cmdr); got != [2]int{4, 4} {
				t.Errorf("your commander %v, want [4 4]", got)
			}
			if !gs.HasKeywordOf(cmdr, tc.kw) {
				t.Errorf("your commander lacks %s", tc.kw)
			}
			if got := lordPT(gs, other); got != [2]int{2, 2} {
				t.Errorf("non-commander %v, want [2 2]", got)
			}
			if got := lordPT(gs, theirs); got != [2]int{2, 2} {
				t.Errorf("opponent's commander %v, want [2 2] (\"you control\")", got)
			}
			if got := lordPT(gs, tok); got != [2]int{2, 2} {
				t.Errorf("token copy of the commander %v, want [2 2]", got)
			}
		})
	}
}

func TestLord_LandwalkTail(t *testing.T) {
	gs := newFixtureGame(t)
	myMer := lordCreature(gs, 0, "My Merfolk", "Creature — Merfolk Wizard", "U")
	oppMer := lordCreature(gs, 1, "Opp Merfolk", "Creature — Merfolk", "U")
	bear := lordCreature(gs, 0, "Grizzly Bears", "Creature — Bear", "G")
	castLord(t, gs, lordCorpus(t), "Lord of Atlantis", "Creature — Merfolk", []string{"creature"}, "U")
	gs.InvalidateCharacteristicsCache()
	if !gs.HasKeywordOf(myMer, "islandwalk") || !gs.HasKeywordOf(oppMer, "islandwalk") {
		t.Fatalf("Lord of Atlantis: other Merfolk should have islandwalk")
	}
	if gs.HasKeywordOf(bear, "islandwalk") {
		t.Fatalf("a Bear got islandwalk")
	}
	// The grant changes block legality: an Island on the defender's side
	// makes the Merfolk unblockable for them.
	island := addBattlefield(gs, 1, "Island", 0, 0, "land")
	island.Card.TypeLine = "Basic Land — Island"
	island.Card.Types = append(island.Card.Types, "island")
	blocker := lordCreature(gs, 1, "Wall", "Creature — Wall", "W")
	if canBlockGS(gs, myMer, blocker) {
		t.Fatalf("an islandwalking Merfolk was blockable by a player with an Island")
	}
}
