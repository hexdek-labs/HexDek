package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Not Dead After All: "Until end of turn, target creature you control gains
// 'When this creature dies, return it to the battlefield tapped under its
// owner's control, then create a Wicked Role token attached to it.'" The
// exporter filed its body as the label "until eot ally buff", and the
// dies-return grant did not accept "you control" or the Role tail. Rows
// are verbatim; four seats.
const notDeadRows = `{"name": "Not Dead After All", "oracle_text": "Until end of turn, target creature you control gains \"When this creature dies, return it to the battlefield tapped under its owner's control, then create a Wicked Role token attached to it.\" (Enchanted creature gets +1/+1. When this token is put into a graveyard, each opponent loses 1 life.)", "type_line": "Instant", "mana_cost": "{B}", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Not Dead After All", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until eot ally buff"], "layer": null}], "layer": null}, "raw": "until end of turn, target creature you control gains \"when this creature dies, return it to the battlefield tapped under its owner's control, then create a wicked role token attached to it.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Murder", "oracle_text": "Destroy target creature.", "type_line": "Instant", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Murder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Demonic Gifts", "oracle_text": "Until end of turn, target creature gets +2/+0 and gains \"When this creature dies, return it to the battlefield under its owner's control.\"", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Demonic Gifts", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, target creature gets +2/+0 and gains \"when this creature dies, return it to the battlefield under its owner's control.\""], "layer": null}], "layer": null}, "raw": "until end of turn, target creature gets +2/+0 and gains \"when this creature dies, return it to the battlefield under its owner's control.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func notDeadRun(t *testing.T, spell string) (*GameState, *Card) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(notDeadRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *Card {
		a, ok := corpus.Get(n)
		if !ok {
			t.Fatalf("fixture missing %q", n)
		}
		return &Card{Name: n, Owner: 0, AST: a, Types: []string{"instant"}}
	}
	gs := NewGameState(4, rand.New(rand.NewSource(7102)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	wurm := addBattlefield(gs, 0, "Craw Wurm", 6, 4, "creature", "wurm")
	for _, n := range []string{spell, "Murder"} {
		c := get(n)
		PushStackItem(gs, &StackItem{Kind: "spell", Card: c, Controller: 0, Effect: collectSpellEffect(c),
			Targets: []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 0}}})
		DrainStack(gs)
	}
	return gs, wurm.Card
}

func TestNotDeadAfterAll_ReturnsWithWickedRole(t *testing.T) {
	gs, wc := notDeadRun(t, "Not Dead After All")
	var back *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == wc {
			back = p
		}
	}
	if back == nil || !back.Tapped {
		t.Fatal("Craw Wurm returns to the battlefield tapped")
	}
	if gs.PowerOf(back) != 7 || gs.ToughnessOf(back) != 5 {
		t.Fatalf("the Wicked Role gives +1/+1: %d/%d", gs.PowerOf(back), gs.ToughnessOf(back))
	}
}

// Control (not on the benchmark): Demonic Gifts still returns its creature.
func TestNotDeadAfterAll_DemonicGiftsControl(t *testing.T) {
	gs, wc := notDeadRun(t, "Demonic Gifts")
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == wc {
			return
		}
	}
	t.Fatal("Demonic Gifts returns the creature")
}
