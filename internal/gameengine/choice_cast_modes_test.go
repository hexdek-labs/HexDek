package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Mystic Confluence (and the other orphan-header modal spells) chose their
// modes as they resolved, through resolveChoice. Modes are chosen as the
// spell is cast (CR 700.2a). Verbatim prod row.
const mysticConfluenceRow = `{"name": "Mystic Confluence", "oracle_text": "Choose three. You may choose the same mode more than once.\n• Counter target spell unless its controller pays {3}.\n• Return target creature to its owner's hand.\n• Draw a card.", "type_line": "Instant", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mystic Confluence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose three"], "layer": null}, "raw": "choose three"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modes_repeatable", "args": [], "layer": null}, "raw": "you may choose the same mode more than once"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "• counter target spell unless its controller pays {3}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "• return target creature to its owner's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func confluenceSetup(t *testing.T) (*GameState, *Card, *StackItem) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(mysticConfluenceRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Mystic Confluence")
	if !ok {
		t.Fatal("no Mystic Confluence row")
	}
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 12, 1, "main", "precombat_main"
	for i := 0; i < 5; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Card", Owner: 0, Types: []string{"instant"}})
	}
	oppSpell := &StackItem{Controller: 1, Card: &Card{Name: "Opposing Sorcery", Owner: 1, Types: []string{"sorcery"}, CMC: 3}}
	gs.Stack = append(gs.Stack, oppSpell)
	card := &Card{Name: "Mystic Confluence", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{3}{U}{U}", CMC: 5, Colors: []string{"U"}}
	return gs, card, oppSpell
}

func TestChoiceCastModes_MysticConfluenceChoosesAtCast(t *testing.T) {
	gs, card, _ := confluenceSetup(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	AddMana(gs, gs.Seats[0], "U", 2, "test")
	AddMana(gs, gs.Seats[0], "C", 3, "test")
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	chosenAt, resolvedAt := -1, -1
	for i, e := range gs.EventLog {
		if e.Kind == "modal_modes_chosen" && e.Source == "Mystic Confluence" && chosenAt < 0 {
			if m, ok := e.Details["modes"].([]int); ok && len(m) == 3 {
				chosenAt = i
			}
		}
		if e.Kind == "stack_resolve" && e.Source == "Mystic Confluence" && resolvedAt < 0 {
			resolvedAt = i
		}
	}
	if chosenAt < 0 {
		t.Fatal("Mystic Confluence did not choose its three modes as it was cast")
	}
	if resolvedAt >= 0 && resolvedAt < chosenAt {
		t.Fatal("the modes were chosen after the spell resolved")
	}
}

func TestChoiceCastModes_ResolutionRunsTheCastChoice(t *testing.T) {
	gs, card, oppSpell := confluenceSetup(t)
	item := &StackItem{Controller: 0, Card: card, Effect: collectSpellEffect(card)}
	stampChoiceCastModes(gs, 0, card, item, nil)
	node, _ := item.CostMeta[costMetaChoiceNode].(*gameast.Choice)
	if node == nil {
		t.Fatal("no cast-time choice recorded")
	}
	var draws []int
	for i, o := range node.Options {
		if _, ok := o.(*gameast.Draw); ok {
			draws = append(draws, i)
		}
	}
	if len(draws) != 3 {
		t.Fatalf("%d draw options, want 3 (the draw mode offered three times)", len(draws))
	}
	// The caster chose "draw a card" three times as it cast the spell;
	// resolution must not re-choose (it would counter the opposing spell).
	item.CostMeta[costMetaChoiceModes] = draws
	delete(item.CostMeta, costMetaChoiceCounter)
	gs.Stack = append(gs.Stack, item)
	ResolveStackTop(gs)
	if got := len(gs.Seats[0].Hand); got != 3 {
		t.Fatalf("hand %d after resolving three draw modes, want 3", got)
	}
	if oppSpell.Countered {
		t.Fatal("the opposing spell was countered by a mode that was not chosen")
	}
}
