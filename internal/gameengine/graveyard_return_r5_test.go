package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape review r5 g403 #115-119 (#1465 pattern 3): Regrowth ("Return target
// card from your graveyard to your hand") returned nothing with three
// cards in its caster's graveyard. Rows are the verbatim prod
// ast_dataset.jsonl entries.
const graveyardReturnRows = `
{"name": "Raise Dead", "oracle_text": "Return target creature card from your graveyard to your hand.", "type_line": "Sorcery", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Raise Dead", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return target creature card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Regrowth", "oracle_text": "Return target card from your graveyard to your hand.", "type_line": "Sorcery", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Regrowth", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "return target card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func graveyardReturnCast(t *testing.T, name string, gyCards ...*Card) *GameState {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(graveyardReturnRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %s", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(4)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, gyCards...)
	addCreature(gs, 1, "Opposing Bear", 2, 2)
	spell := &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, CMC: 2, ManaCostString: "{1}{G}", AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	AddMana(gs, gs.Seats[0], "B", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, spell, nil); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	DrainStack(gs)
	return gs
}

func inHand(gs *GameState, seat int, c *Card) bool {
	for _, h := range gs.Seats[seat].Hand {
		if h == c {
			return true
		}
	}
	return false
}

func TestGraveyardReturn_RegrowthReturnsAGraveyardCard(t *testing.T) {
	reanimate := &Card{Name: "Reanimate", Owner: 0, Types: []string{"sorcery"}}
	gs := graveyardReturnCast(t, "Regrowth", reanimate)
	if !inHand(gs, 0, reanimate) {
		t.Fatal("Regrowth did not return the graveyard card to hand")
	}
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Fatal("Regrowth bounced a permanent")
	}
}

func TestGraveyardReturn_RaiseDeadReturnsACreatureCard(t *testing.T) {
	bear := &Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2}
	gs := graveyardReturnCast(t, "Raise Dead", bear)
	if !inHand(gs, 0, bear) {
		t.Fatal("Raise Dead did not return the creature card to hand")
	}
	if len(gs.Seats[1].Battlefield) != 1 {
		t.Fatal("Raise Dead bounced an opponent's creature")
	}
}

func TestGraveyardReturn_RegrowthNeedsAGraveyardCard(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(graveyardReturnRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Regrowth")
	gs := NewGameState(2, rand.New(rand.NewSource(4)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	addCreature(gs, 1, "Opposing Bear", 2, 2)
	spell := &Card{Name: "Regrowth", Owner: 0, Types: []string{"sorcery"}, CMC: 2, ManaCostString: "{1}{G}", AST: ast}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, spell)
	AddMana(gs, gs.Seats[0], "G", 2, "test")
	if err := CastSpell(gs, 0, spell, nil); err == nil {
		t.Fatal("Regrowth was cast with an empty graveyard")
	}
}
