package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r5 g402: Robe of Stars ("{1}{W}: Equipped creature phases out", ~20
// paid activations) and Slip Out the Back ("Put a +1/+1 counter on target
// creature. It phases out.") never phased anything: the phase-out arms
// stamped Flags["phased_out"], which nothing reads, or weren't handled.
// Verbatim prod AST rows.
const phaseRows = `
{"name": "Robe of Stars", "oracle_text": "Equipped creature gets +0/+3.\nAstral Projection — {1}{W}: Equipped creature phases out. (Treat it and anything attached to it as though they don't exist until its controller's next turn.)\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Robe of Stars", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "equip_buff", "args": [0, 3, {"__ast_type__": "Filter", "base": "equipped_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}], "layer": null}, "raw": "equipped creature gets +0/+3"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["astral projection - {1}{w}"]}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["equipped creature phases out"], "layer": null}, "timing_restriction": null, "raw": "astral projection - {1}{w}: equipped creature phases out"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Slip Out the Back", "oracle_text": "Put a +1/+1 counter on target creature. It phases out. (Treat it and anything attached to it as though they don't exist until its controller's next turn.)", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Slip Out the Back", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put a +1/+1 counter on target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "phase_out_typed", "args": ["creature"], "layer": null}], "layer": null}, "raw": "target creature phases out"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func phaseAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(phaseRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	return ast
}

func phaseGame() *GameState {
	gs := NewGameState(2, rand.New(rand.NewSource(17)), nil)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func TestPhaseOut_RobeOfStarsPhasesTheEquippedCreature(t *testing.T) {
	gs := phaseGame()
	robe := addBattlefieldWithAST(gs, 0, "Robe of Stars", 0, 0, phaseAST(t, "Robe of Stars"), "artifact", "equipment")
	lyse := addBattlefield(gs, 0, "Lyse Hext", 3, 3, "creature", "human")
	robe.AttachedTo = lyse
	gs.Seats[0].ManaPool = 2
	EnsureTypedPool(gs.Seats[0])
	gs.Seats[0].Mana.W = 2
	if err := ActivateAbility(gs, 0, robe, 1, nil); err != nil {
		t.Fatalf("Astral Projection refused: %v", err)
	}
	DrainStack(gs)
	if !lyse.PhasedOut {
		t.Fatal("the equipped creature didn't phase out")
	}
	if !robe.PhasedOut {
		t.Fatal("the Robe attached to it didn't phase out with it (indirect phasing)")
	}
}

func TestPhaseOut_SlipOutTheBackPhasesItsTarget(t *testing.T) {
	gs := phaseGame()
	target := addBattlefield(gs, 0, "Alesha", 3, 2, "creature", "human")
	other := addBattlefield(gs, 0, "Bystander", 2, 2, "creature", "elf")
	card := &Card{Name: "Slip Out the Back", Owner: 0, Types: []string{"instant"}, AST: phaseAST(t, "Slip Out the Back")}
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 0, Card: card, Effect: collectSpellEffect(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: target, Seat: 0}}})
	ResolveStackTop(gs)
	if target.Counters["+1/+1"] != 1 {
		t.Fatalf("target has %d +1/+1 counters, want 1", target.Counters["+1/+1"])
	}
	if !target.PhasedOut {
		t.Fatal("Slip Out the Back's target didn't phase out")
	}
	if other.PhasedOut {
		t.Fatal("a creature that wasn't the target phased out")
	}
}
