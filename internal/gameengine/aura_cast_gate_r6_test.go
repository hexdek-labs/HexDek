package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r6 g502/g506: Ethereal Armor (and Super-Soldier Serum, All That
// Glitters) was cast while no creature was on the battlefield; it entered
// with nothing to enchant and died to state-based actions. An Aura spell
// targets the object it will enchant, so it can't be cast without one.
// Verbatim prod AST row.
const etherealArmorRow = `{"name": "Ethereal Armor", "oracle_text": "Enchant creature\nEnchanted creature gets +1/+1 for each enchantment you control and has first strike.", "type_line": "Enchantment — Aura", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Ethereal Armor", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [1, 1], "layer": null}, "raw": "enchanted creature gets +1/+1 for each enchantment you control and has first strike"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestAuraCast_NeedsSomethingToEnchant(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(etherealArmorRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get("Ethereal Armor")
	mk := func() (*GameState, *Card) {
		gs := NewGameState(2, rand.New(rand.NewSource(53)), nil)
		gs.Turn, gs.Active = 3, 0
		gs.Phase, gs.Step = "main", "precombat_main"
		card := &Card{Name: "Ethereal Armor", Owner: 0, Types: []string{"enchantment", "aura"},
			ManaCostString: "{W}", CMC: 1, AST: ast}
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
		gs.Seats[0].ManaPool = 1
		EnsureTypedPool(gs.Seats[0])
		gs.Seats[0].Mana.W = 1
		return gs, card
	}
	gs, card := mk()
	if err := CastSpell(gs, 0, card, nil); err == nil {
		t.Fatal("Ethereal Armor was cast with no creature to enchant")
	}
	if len(gs.Seats[0].Hand) != 1 {
		t.Fatal("the refused Aura left the hand")
	}
	gs, card = mk()
	addBattlefield(gs, 0, "Bear", 2, 2, "creature", "bear")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("Ethereal Armor refused with a creature to enchant: %v", err)
	}
}
