package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// become_basic_land had no reader: "target land becomes a Forest until end
// of turn" (Kavu Recluse), "target land becomes a Swamp" (Cyclopean
// Giant). Rows from a candidate export of main; 4 seats.
const becomeBasicRows = `
{"name": "Cyclopean Giant", "oracle_text": "When this creature dies, target land becomes a Swamp. Exile this card.", "type_line": "Creature — Zombie Giant", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cyclopean Giant", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_basic_land", "args": [["subj", "target land"], ["type", "swamp"]], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, target land becomes a swamp"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile this card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kavu Recluse", "oracle_text": "{T}: Target land becomes a Forest until end of turn.", "type_line": "Creature — Kavu", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Kavu Recluse", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "become_basic_land", "args": [["subj", "target land"], ["type", "forest"]], "layer": null}, "timing_restriction": null, "raw": "{t}: target land becomes a forest until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func becomeBasicAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(becomeBasicRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func basicTypesOf(gs *GameState, p *Permanent) []string {
	var out []string
	for _, b := range basicLandOrder {
		if gs.HasSubtypeOf(p, b) {
			out = append(out, b)
		}
	}
	return out
}

func TestBecomeBasicLand_KavuRecluse(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1501)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	kavu := addBattlefield(gs, 0, "Kavu Recluse", 2, 2, "creature")
	kavu.Card.AST = becomeBasicAST(t, "Kavu Recluse")
	island := addBattlefield(gs, 1, "Volcanic Island", 0, 0, "land")
	island.Card.TypeLine = "Land — Island Mountain"
	if err := ActivateAbility(gs, 0, kavu, 0, []Target{{Kind: TargetKindPermanent, Permanent: island, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if got := basicTypesOf(gs, island); len(got) != 1 || got[0] != "forest" {
		t.Fatalf("a Forest until end of turn, got %v", got)
	}
	ScanExpiredDurations(gs, "ending", "cleanup")
	if got := basicTypesOf(gs, island); len(got) != 2 {
		t.Fatalf("back to Island Mountain, got %v", got)
	}
}

// Sibling: Cyclopean Giant's death trigger, permanent.
func TestBecomeBasicLand_CyclopeanGiant(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1502)), nil)
	ast := becomeBasicAST(t, "Cyclopean Giant")
	giant := addBattlefield(gs, 0, "Cyclopean Giant", 4, 2, "creature")
	giant.Card.AST = ast
	land := addBattlefield(gs, 2, "Tropical Island", 0, 0, "land")
	land.Card.TypeLine = "Land — Forest Island"
	var eff gameast.Effect
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			eff = tr.Effect
		}
	}
	PushStackItem(gs, &StackItem{Controller: 0, Source: giant, Card: giant.Card, Kind: "triggered", Effect: eff,
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: land, Seat: 2}}})
	ResolveStackTop(gs)
	ScanExpiredDurations(gs, "ending", "cleanup")
	if got := basicTypesOf(gs, land); len(got) != 1 || got[0] != "swamp" {
		t.Fatalf("a Swamp from now on, got %v", got)
	}
}
