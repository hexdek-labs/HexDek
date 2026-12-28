package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// CR 903.8: the commander tax is an additional cost of casting a commander
// FROM THE COMMAND ZONE. A commander that is in its owner's hand (Command
// Beacon put it there) is cast for its mana cost, however many times it was
// cast from the command zone before. Real row, four seats.
func TestCommanderTax_OnlyFromCommandZone(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(commanderTaxZoneRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Gaddock Teeg")
	mk := func(owner int) *Card {
		return &Card{Name: "Gaddock Teeg", AST: ast, Owner: owner, Types: []string{"legendary", "creature", "kithkin", "advisor"},
			ManaCostString: "{G}{W}", CMC: 2, BasePower: 2, BaseToughness: 2}
	}
	gs := NewGameState(4, rand.New(rand.NewSource(9)), nil)
	decks := make([]*CommanderDeck, 4)
	for i := range decks {
		decks[i] = &CommanderDeck{CommanderCards: []*Card{mk(i)}}
	}
	SetupCommanderGame(gs, decks)
	gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
	seat := gs.Seats[0]
	seat.CommanderCastCounts["Gaddock Teeg"] = 2

	inZone := seat.CommandZone[0]
	if got := CalculateTotalCost(gs, inZone, 0); got != 6 {
		t.Errorf("commander in the command zone, cast twice before: cost %d, want 6 (2 + tax 4)", got)
	}

	// Command Beacon: the commander goes to its owner's hand.
	seat.CommandZone = nil
	seat.Hand = append(seat.Hand, inZone)
	if got := CalculateTotalCost(gs, inZone, 0); got != 2 {
		t.Errorf("commander in hand: cost %d, want 2 (no commander tax)", got)
	}
	AddMana(gs, seat, "G", 1, "probe")
	AddMana(gs, seat, "W", 1, "probe")
	if err := CastSpell(gs, 0, inZone, nil); err != nil {
		t.Fatalf("casting the commander from hand with two lands' worth of mana: %v", err)
	}
	found := false
	for _, p := range seat.Battlefield {
		if p.Card == inZone {
			found = true
		}
	}
	if !found {
		t.Errorf("Gaddock Teeg cast from hand is not on the battlefield")
	}
}

const commanderTaxZoneRows = `{"name": "Gaddock Teeg", "oracle_text": "Noncreature spells with mana value 4 or greater can't be cast.\nNoncreature spells with {X} in their mana costs can't be cast.", "type_line": "Legendary Creature — Kithkin Advisor", "mana_cost": "{G}{W}", "cmc": 2.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Gaddock Teeg", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "nc_spells_mv_cant_cast", "args": [4], "layer": null}, "raw": "noncreature spells with mana value 4 or greater can't be cast"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "nc_x_spells_cant_cast", "args": [], "layer": null}, "raw": "noncreature spells with {x} in their mana costs can't be cast"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
