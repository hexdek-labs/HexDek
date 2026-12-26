package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r11 g1003 #318: Seedship Impact destroyed a Boros Signet (MV 2) and
// made no Lander: "If its mana value was 2 or less, ..." exported as an
// if_intervening_tail with a plain-text condition nothing evaluated, so
// the rider never resolved. Same shape on Extinguish the Light, Tainted
// Treats, Raze to the Ground + 6. Rows are verbatim prod entries.
const targetMVTailRows = `{"name": "Tainted Treats", "oracle_text": "Destroy target artifact or creature. If its mana value was 4 or less, create a Food token. (It's an artifact with \"{2}, {T}, Sacrifice this token: You gain 3 life.\")", "type_line": "Instant", "mana_cost": "{1}{B}{G}", "cmc": 3.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Tainted Treats", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["its mana value was 4 or less", "create a food token"], "layer": null}, "raw": "if its mana value was 4 or less, create a food token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Extinguish the Light", "oracle_text": "Destroy target creature or planeswalker. If its mana value was 3 or less, you gain 3 life.", "type_line": "Instant", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Extinguish the Light", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature or planeswalker"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["its mana value was 3 or less", "you gain 3 life"], "layer": null}, "raw": "if its mana value was 3 or less, you gain 3 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Seedship Impact", "oracle_text": "Destroy target artifact or enchantment. If its mana value was 2 or less, create a Lander token. (It's an artifact with \"{2}, {T}, Sacrifice this token: Search your library for a basic land card, put it onto the battlefield tapped, then shuffle.\")", "type_line": "Instant", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Seedship Impact", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact or enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["its mana value was 2 or less", "create a lander token"], "layer": null}, "raw": "if its mana value was 2 or less, create a lander token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func targetMVTailAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(targetMVTailRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return ast
}

func castExtinguishOn(t *testing.T, victimCMC int) (*GameState, *Permanent) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 8, 0, "main", "precombat_main"
	victim := addBattlefield(gs, 2, "Victim", 3, 3, "creature")
	victim.Card.CMC = victimCMC
	card := &Card{Name: "Extinguish the Light", Owner: 0, Types: []string{"sorcery"},
		AST: targetMVTailAST(t, "Extinguish the Light"), ManaCostString: "{2}{B}", CMC: 3, Colors: []string{"B"}}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 2, "test")
	if err := CastSpell(gs, 0, card, []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 2}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, victim) {
		t.Fatal("the target was not destroyed")
	}
	return gs, victim
}

func TestTargetMVTail_ExtinguishTheLightGainsLifeOnlyForCheapTarget(t *testing.T) {
	gs, _ := castExtinguishOn(t, 2)
	if got := gs.Seats[0].Life; got != 23 {
		t.Fatalf("life %d after destroying a mana value 2 creature, want 23 (20 + 3)", got)
	}
	gs, _ = castExtinguishOn(t, 5)
	if got := gs.Seats[0].Life; got != 20 {
		t.Fatalf("life %d after destroying a mana value 5 creature, want 20 (no rider)", got)
	}
}

func TestTargetMVTail_SeedshipImpactMakesLanderForSignet(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 17, 3, "main", "precombat_main"
	signet := addBattlefield(gs, 1, "Boros Signet", 0, 0, "artifact")
	signet.Card.CMC = 2
	card := &Card{Name: "Seedship Impact", Owner: 3, Types: []string{"instant"},
		AST: targetMVTailAST(t, "Seedship Impact"), ManaCostString: "{1}{G}", CMC: 2, Colors: []string{"G"}}
	gs.Seats[3].Hand = append(gs.Seats[3].Hand, card)
	AddMana(gs, gs.Seats[3], "G", 1, "test")
	AddMana(gs, gs.Seats[3], "C", 1, "test")
	if err := CastSpell(gs, 3, card, []Target{{Kind: TargetKindPermanent, Permanent: signet, Seat: 1}}); err != nil {
		t.Fatal(err)
	}
	DrainStack(gs)
	if permanentOnBattlefield(gs, signet) {
		t.Fatal("Boros Signet was not destroyed")
	}
	landers := 0
	for _, p := range gs.Seats[3].Battlefield {
		if p.Card.Name == "Lander Token" {
			landers++
		}
	}
	if landers != 1 {
		t.Fatalf("%d Lander tokens, want 1 (the Signet's mana value was 2)", landers)
	}
}
