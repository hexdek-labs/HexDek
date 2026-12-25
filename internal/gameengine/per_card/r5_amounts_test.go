package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r5 amount findings. Verbatim prod AST rows.
const r5PCRows = `
{"name": "Diregraf Captain", "oracle_text": "Deathtouch\nOther Zombie creatures you control get +1/+1.\nWhenever another Zombie you control dies, target opponent loses 1 life.", "type_line": "Creature — Zombie Soldier", "mana_cost": "{1}{U}{B}", "cmc": 3.0, "colors": ["B", "U"], "ast": {"__ast_type__": "CardAST", "name": "Diregraf Captain", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "other_yours_anthem", "args": [1, 1], "layer": null}, "raw": "other zombie creatures you control get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 1, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another zombie you control dies, target opponent loses 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reanimate", "oracle_text": "Put target creature card from a graveyard onto the battlefield under your control. You lose life equal to that card's mana value.", "type_line": "Sorcery", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Reanimate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "put target creature card from a graveyard onto the battlefield under your control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you lose life equal to that card's mana value"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func r5PCAST(t *testing.T, name string) *gameengine.Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(r5PCRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row %q", name)
	}
	return &gameengine.Card{Name: name, AST: ast}
}

// Reanimate: "You lose life equal to its mana value." The per_card handler
// read a power+toughness proxy instead of the card's mana value.
func TestReanimate_LosesLifeEqualToManaValue(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	culler := &gameengine.Card{Name: "Territory Culler", Owner: 0, Types: []string{"creature", "eldrazi"},
		ManaCostString: "{4}{G}", CMC: 5, BasePower: 5, BaseToughness: 6}
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, culler)
	before := gs.Seats[0].Life
	reanimateResolve(gs, &gameengine.StackItem{Controller: 0, Card: &gameengine.Card{Name: "Reanimate", Owner: 0}})
	if lost := before - gs.Seats[0].Life; lost != 5 {
		t.Fatalf("Reanimate on a mana value 5 creature cost %d life, want 5", lost)
	}
}

// Diregraf Captain: "Other Zombie creatures you control get +1/+1." The
// per_card handler and the raw-sentence lord registration both applied it
// (tape r5 g403: a 2/1 Siren hit for 4).
func TestDiregrafCaptain_AnthemAppliesOnce(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	capt := addPerm(gs, 0, "Diregraf Captain", "creature", "zombie", "soldier")
	capt.Card.AST = r5PCAST(t, "Diregraf Captain").AST
	capt.Card.BasePower, capt.Card.BaseToughness = 2, 2
	z := addPerm(gs, 0, "Siren of the Silent Song", "creature", "zombie", "siren")
	z.Card.BasePower, z.Card.BaseToughness = 2, 1
	// (FirePermanentETBTriggers registers the statics.)
	gameengine.FirePermanentETBTriggers(gs, capt)
	gameengine.DrainStack(gs)
	gs.InvalidateCharacteristicsCache()
	if got := gs.PowerOf(z); got != 3 {
		t.Fatalf("a 2/1 Zombie under one Diregraf Captain has power %d, want 3", got)
	}
}
