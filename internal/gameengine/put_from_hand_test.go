package gameengine

import (
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "You may put a <land | creature | artifact> card from your hand onto
// the battlefield [tapped]." The exporter writes a Reanimate whose filter
// carries Extra "from_hand"; resolveReanimate read only the graveyard, so
// these effects put a card from the GRAVEYARD onto the battlefield (or did
// nothing): Growth Spiral, Through the Breach, Elvish Piper, Quicksilver
// Amulet, Sakura-Tribe Scout, Burgeoning, Uro and ~40 more. 4 seats;
// verbatim prod ast_dataset.jsonl rows.

func putFromHandAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(putFromHandRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(name)
	if ast == nil {
		t.Fatalf("no AST for %s", name)
	}
	return ast
}

func TestPutFromHand_TakesTheCardFromTheHand(t *testing.T) {
	cases := []struct {
		name   string
		spell  bool
		types  []string
		mana   int
		kind   string // card type put onto the battlefield
		tapped bool
		leaves bool // sacrificed at the next end step (Through the Breach)
	}{
		{"Growth Spiral", true, []string{"instant"}, 2, "land", false, false},
		{"Lessons from Life", true, []string{"sorcery"}, 4, "land", true, false},
		{"Through the Breach", true, []string{"instant", "arcane"}, 5, "creature", false, true},
		{"Elvish Piper", false, []string{"creature"}, 1, "creature", false, false},
		{"Quicksilver Amulet", false, []string{"artifact"}, 4, "creature", false, false},
		{"Sakura-Tribe Scout", false, []string{"creature"}, 0, "land", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast := putFromHandAST(t, tc.name)
			gs := NewGameState(4, rand.New(rand.NewSource(59)), nil)
			gs.Turn, gs.Active = 5, 0
			gs.Phase, gs.Step = "main", "precombat_main"
			for i := range gs.Seats {
				gs.Seats[i].Library = []*Card{{Name: "Library Card", Owner: i}, {Name: "Library Card 2", Owner: i}, {Name: "Library Card 3", Owner: i}}
			}
			mk := func(name, kind string) *Card {
				c := &Card{Name: name, Owner: 0, Types: []string{kind}, CMC: 6}
				if kind == "creature" {
					c.BasePower, c.BaseToughness = 6, 6
				}
				return c
			}
			inHand := mk("Hand "+tc.kind, tc.kind)
			other := mk("Hand Other", map[string]string{"land": "creature", "creature": "land"}[tc.kind])
			inGrave := mk("Graveyard "+tc.kind, tc.kind)
			gs.Seats[0].Hand = []*Card{other, inHand}
			gs.Seats[0].Graveyard = []*Card{inGrave}
			done := make(chan struct{})
			go func() {
				defer close(done)
				if tc.spell {
					card := &Card{Name: tc.name, AST: ast, Owner: 0, Types: tc.types, CMC: 2}
					gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
					AddMana(gs, gs.Seats[0], "any", tc.mana, "test")
					if err := CastSpell(gs, 0, card, nil); err != nil {
						t.Errorf("cast: %v", err)
						return
					}
				} else {
					src := addBattlefieldWithAST(gs, 0, tc.name, 1, 1, ast, tc.types...)
					src.SummoningSick = false
					gs.Seats[0].ManaPool = tc.mana
					idx := -1
					for i, ab := range ast.Abilities {
						if _, ok := ab.(*gameast.Activated); ok {
							idx = i
							break
						}
					}
					if err := ActivateAbility(gs, 0, src, idx, nil); err != nil {
						t.Errorf("activate: %v", err)
						return
					}
				}
				DrainStack(gs)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("did not finish in 10s")
			}
			var got *Permanent
			for _, p := range gs.Seats[0].Battlefield {
				if p.Card == inGrave {
					t.Fatalf("%s put the GRAVEYARD card onto the battlefield", tc.name)
				}
				if p.Card == other {
					t.Fatalf("%s put a card of the wrong type onto the battlefield", tc.name)
				}
				if p.Card == inHand {
					got = p
				}
			}
			if got == nil {
				t.Fatalf("%s did not put the %s card from the hand onto the battlefield", tc.name, tc.kind)
			}
			if cardIn(gs.Seats[0].Hand, inHand) {
				t.Errorf("the card is still in the hand too")
			}
			if got.Tapped != tc.tapped {
				t.Errorf("tapped = %v, want %v", got.Tapped, tc.tapped)
			}
			if tc.leaves {
				if !gs.HasKeywordOf(got, "haste") {
					t.Errorf("Through the Breach: no haste")
				}
				FireDelayedTriggers(gs, "ending", "end")
				DrainStack(gs)
				if permOnBattlefield(gs, got) {
					t.Errorf("Through the Breach: the creature was not sacrificed at the end step")
				}
			}
		})
	}
}

const putFromHandRows = `
{"name": "Growth Spiral", "oracle_text": "Draw a card. You may put a land card from your hand onto the battlefield.", "type_line": "Instant", "mana_cost": "{G}{U}", "cmc": 2.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Growth Spiral", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}], "layer": null}, "raw": "you may put a land card from your hand onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Lessons from Life", "oracle_text": "Draw three cards. You may put a land card from your hand onto the battlefield tapped.", "type_line": "Sorcery", "mana_cost": "{2}{G}{U}", "cmc": 4.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Lessons from Life", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw three cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}], "layer": null}, "raw": "you may put a land card from your hand onto the battlefield tapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Through the Breach", "oracle_text": "You may put a creature card from your hand onto the battlefield. That creature gains haste. Sacrifice that creature at the beginning of the next end step.\nSplice onto Arcane {2}{R}{R} (As you cast an Arcane spell, you may reveal this card from your hand and pay its splice cost. If you do, add this card's effects to that spell.)", "type_line": "Instant — Arcane", "mana_cost": "{4}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Through the Breach", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}], "layer": null}, "raw": "you may put a creature card from your hand onto the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "haste", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "that creature gains haste"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sacrifice", "kind": "sacrifice", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "actor": "controller"}], "layer": null}, "raw": "sacrifice that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "delayed_trigger", "args": ["at the beginning of the next end step"], "layer": null}, "raw": "at the beginning of the next end step"}, {"__ast_type__": "Keyword", "name": "splice onto arcane", "args": ["{2}{r}{r}"], "raw": "splice onto arcane {2}{r}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elvish Piper", "oracle_text": "{G}, {T}: You may put a creature card from your hand onto the battlefield.", "type_line": "Creature — Elf Shaman", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Elvish Piper", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{g}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}, "timing_restriction": null, "raw": "{g}, {t}: you may put a creature card from your hand onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Quicksilver Amulet", "oracle_text": "{4}, {T}: You may put a creature card from your hand onto the battlefield.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Quicksilver Amulet", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}, "timing_restriction": null, "raw": "{4}, {t}: you may put a creature card from your hand onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sakura-Tribe Scout", "oracle_text": "{T}: You may put a land card from your hand onto the battlefield.", "type_line": "Creature — Snake Shaman Scout", "mana_cost": "{G}", "cmc": 1.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Sakura-Tribe Scout", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["from_hand"]}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}}, "timing_restriction": null, "raw": "{t}: you may put a land card from your hand onto the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
