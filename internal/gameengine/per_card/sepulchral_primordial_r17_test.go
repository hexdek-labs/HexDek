package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod row.
const sepulchralPrimordialR17Row = `{"name": "Sepulchral Primordial", "oracle_text": "Intimidate (This creature can't be blocked except by artifact creatures and/or creatures that share a color with it.)\nWhen this creature enters, for each opponent, you may put up to one target creature card from that player's graveyard onto the battlefield under your control.", "type_line": "Creature — Avatar", "mana_cost": "{5}{B}{B}", "cmc": 7.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sepulchral Primordial", "abilities": [{"__ast_type__": "Keyword", "name": "intimidate", "args": [], "raw": "intimidate"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["opponent"]}, "body": {"__ast_type__": "Modification", "kind": "optional_effect", "args": ["you may put up to one target creature card from that player's graveyard onto the battlefield under your control"], "layer": null}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, for each opponent, you may put up to one target creature card from that player's graveyard onto the battlefield under your control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r17 g1604 #1045-#1050: Sepulchral Primordial entered with Bone
// Miser and Temmet in an opponent's graveyard; its "for each opponent,
// you may put up to one target creature card from that player's graveyard
// onto the battlefield under your control" logged condition_unrecognized
// {for_each} and returned nothing.
func TestSepulchralPrimordialR17_ReturnsOneCreaturePerOpponent(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(sepulchralPrimordialR17Row))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sepulchral Primordial")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 35, 0, "main", "precombat_main"
	miser := &gameengine.Card{Name: "Bone Miser", Owner: 1, Types: []string{"creature", "zombie", "wizard"}, CMC: 4, ManaCostString: "{2}{B}{B}", BasePower: 1, BaseToughness: 3}
	temmet := &gameengine.Card{Name: "Temmet, Vizier of Naktamun", Owner: 1, Types: []string{"legendary", "creature", "human", "cleric"}, CMC: 2, ManaCostString: "{W}{U}", BasePower: 2, BaseToughness: 2}
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, temmet, miser)
	knight := &gameengine.Card{Name: "Knight of Grace", Owner: 2, Types: []string{"creature", "human", "knight"}, CMC: 2, ManaCostString: "{W}{W}", BasePower: 2, BaseToughness: 2}
	gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard, knight)
	gs.Seats[3].Graveyard = append(gs.Seats[3].Graveyard, &gameengine.Card{Name: "Opt", Owner: 3, Types: []string{"instant"}, CMC: 1})
	sp := &gameengine.Card{Name: "Sepulchral Primordial", Owner: 0, Types: []string{"creature", "avatar"}, TypeLine: "creature — avatar",
		AST: ast, CMC: 7, ManaCostString: "{5}{B}{B}", BasePower: 5, BaseToughness: 4}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, sp)
	gameengine.AddMana(gs, gs.Seats[0], "B", 7, "probe")
	if err := gameengine.CastSpell(gs, 0, sp, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	on := map[*gameengine.Card]bool{}
	for _, p := range gs.Seats[0].Battlefield {
		on[p.Card] = true
	}
	if !on[miser] || !on[knight] {
		t.Fatalf("expected Bone Miser (S1) and Knight of Grace (S2) under S0's control; miser=%v knight=%v", on[miser], on[knight])
	}
	if on[temmet] {
		t.Fatal("two creature cards came back from the same opponent's graveyard (up to one per opponent)")
	}
}
