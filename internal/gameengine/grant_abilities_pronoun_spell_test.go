package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Malakir Rebirth as the current exporter writes it: "Choose target
// creature. ... Until end of turn, that creature gains '<dies trigger>'"
// is one grant_abilities node whose subject is "that_creature". The
// "choose target creature" sentence is a no-op, so nothing earlier in the
// spell acted on the creature; "that creature" must still be the spell's
// target, not the spell itself (mas board mdfc-spell). Row is verbatim
// from the 2026-12-31 re-export candidate.
const grantPronounSpellRows = `
{"name": "Malakir Rebirth // Malakir Mire", "oracle_text": "Choose target creature. You lose 2 life. Until end of turn, that creature gains \"When this creature dies, return it to the battlefield tapped under its owner's control.\"\nThis land enters tapped.\n{T}: Add {B}.", "type_line": "Instant // Land", "mana_cost": "", "cmc": 1.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Malakir Rebirth // Malakir Mire", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "orphan_choice", "args": ["choose target creature"], "layer": null}, "raw": "choose target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you lose 2 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "grant_abilities", "args": [{"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until_end_of_turn", 0, 0, [], [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "return_effect", "args": ["return it to the battlefield tapped under its owner's control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, return it to the battlefield tapped under its owner's control"}], ["when this creature dies, return it to the battlefield tapped under its owner's control"]], "layer": null}], "layer": null}, "raw": "until end of turn, that creature gains \"when this creature dies, return it to the battlefield tapped under its owner's control.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_enters_tapped", "args": [], "layer": null}, "raw": "this land enters tapped"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {b}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestGrantAbilities_ThatCreatureIsTheSpellTarget(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(grantPronounSpellRows)))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get("Malakir Rebirth // Malakir Mire")
	if !ok {
		t.Fatal("fixture missing Malakir Rebirth")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(712)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	for i := range gs.Seats {
		gs.Seats[i].Life = 40
		gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
	}
	bear := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	mr := &Card{Name: "Malakir Rebirth // Malakir Mire", Owner: 1, AST: a}
	mr.Types, mr.FaceLayout = []string{"instant", "//", "land"}, "modal_dfc"
	mr.Faces = []CardFace{{Name: "Malakir Rebirth", Types: []string{"instant"}, ManaCost: "{B}"}, {Name: "Malakir Mire", Types: []string{"land"}}}
	castNow(t, gs, mr, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 1}})
	if gs.Seats[1].Life != 38 {
		t.Fatalf("you lose 2 life, life=%d", gs.Seats[1].Life)
	}
	DestroyPermanent(gs, bear, nil)
	DrainStack(gs)
	for _, p := range gs.Seats[1].Battlefield {
		if p.Card == bear.Card && p.Tapped {
			return
		}
	}
	t.Fatal("the targeted Bears gained the dies trigger and return to the battlefield tapped")
}
