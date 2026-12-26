package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r9 g801 #502-507 / r10 g906 #927-938: Requisition Raid was cast for
// {W} alone with no Spree mode and resolved doing nothing. Spree (CR
// 702.172): choose one or more modes, paying each mode's cost; the spell
// does only what the chosen modes say. Row is the verbatim prod entry.
const requisitionRaidRow = `{"name": "Requisition Raid", "oracle_text": "Spree (Choose one or more additional costs.)\n+ {1} \u2014 Destroy target artifact.\n+ {1} \u2014 Destroy target enchantment.\n+ {1} \u2014 Put a +1/+1 counter on each creature target player controls.", "type_line": "Sorcery", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Requisition Raid", "abilities": [{"__ast_type__": "Keyword", "name": "spree", "args": [], "raw": "spree"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spree_mode", "args": ["{1}", "destroy target artifact", true], "layer": null}, "raw": "+ {1} - destroy target artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spree_mode", "args": ["{1}", "destroy target enchantment", true], "layer": null}, "raw": "+ {1} - destroy target enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "spree_mode", "args": ["{1}", "put a +1/+1 counter on each creature target player controls", true], "layer": null}, "raw": "+ {1} - put a +1/+1 counter on each creature target player controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func raidCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(requisitionRaidRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Requisition Raid")
	return &Card{Name: "Requisition Raid", Owner: 0, Types: []string{"sorcery"}, AST: ast,
		ManaCostString: "{W}", CMC: 1, Colors: []string{"W"}}
}

func raidOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestSpree_RequisitionRaidPaysAndResolvesChosenModes(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	rock := addBattlefield(gs, 2, "Mox Opal", 0, 0, "artifact")
	tremors := addBattlefield(gs, 3, "Impact Tremors", 0, 0, "enchantment")
	mine := addBattlefield(gs, 0, "My Signet", 0, 0, "artifact")

	// {W} alone affords no mode: the spell can't be cast.
	raid := raidCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, raid)
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	if err := CastSpell(gs, 0, raid, nil); err == nil {
		t.Fatal("Requisition Raid was cast for {W} with no Spree mode")
	}

	// {W} + 2: destroy target artifact + destroy target enchantment.
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, raid, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if raidOnBattlefield(gs, rock) {
		t.Error("the artifact mode didn't destroy the opponent's Mox Opal")
	}
	if raidOnBattlefield(gs, tremors) {
		t.Error("the enchantment mode didn't destroy the opponent's Impact Tremors")
	}
	if !raidOnBattlefield(gs, mine) {
		t.Error("Requisition Raid destroyed its caster's own artifact")
	}
	if got := EnsureTypedPool(gs.Seats[0]).Total(); got != 0 {
		t.Errorf("%d mana left, want 0 ({W} + two modes at {1})", got)
	}
}

func TestSpree_RequisitionRaidCountersGoOnTheCastersCreatures(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	my := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	raid := raidCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, raid)
	AddMana(gs, gs.Seats[0], "W", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	// No artifact or enchantment to destroy: the counters mode is chosen.
	if err := CastSpell(gs, 0, raid, nil); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if my.Counters["+1/+1"] != 1 {
		t.Errorf("caster's creature has %d +1/+1 counters, want 1", my.Counters["+1/+1"])
	}
	if opp.Counters["+1/+1"] != 0 {
		t.Error("Requisition Raid put a counter on an opponent's creature")
	}
}
