package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Lane 29 report item 1 (tape r16 #988 was Abrade, #1830): per_card modal
// handlers re-picked their modes when the spell resolved instead of using
// the choice made as it was cast (CR 700.2a). Between the cast and the
// resolution the board changes; each case below changes it so that a
// resolution-time re-pick does something the cast-time choice did not.
// 4 seats; caster seat 0; verbatim prod rows.

type modalCase struct {
	name string
	mana map[string]int
	// before runs before the cast, between runs as it is cast (after its
	// modes were chosen, before it resolves), check runs after resolution.
	before  func(t *testing.T, gs *gameengine.GameState) map[string]interface{}
	between func(gs *gameengine.GameState, st map[string]interface{})
	check   func(t *testing.T, gs *gameengine.GameState, st map[string]interface{})
}

func modalOppSpell(gs *gameengine.GameState, blue bool) *gameengine.StackItem {
	c := &gameengine.Card{Name: "Opposing Sorcery", Owner: 1, Types: []string{"sorcery"}, TypeLine: "Sorcery", CMC: 3}
	if blue {
		c.Colors = []string{"U"}
		c.ManaCostString = "{2}{U}"
	}
	it := &gameengine.StackItem{Kind: "spell", Controller: 1, Card: c}
	gs.Stack = append(gs.Stack, it)
	return it
}

func modalOnBF(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func modalRemove(gs *gameengine.GameState, p *gameengine.Permanent) {
	s := gs.Seats[p.Controller]
	for i, q := range s.Battlefield {
		if q == p {
			s.Battlefield = append(s.Battlefield[:i], s.Battlefield[i+1:]...)
			return
		}
	}
}

func TestModalCastChoicePerCard(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(modalCastChoiceRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []modalCase{
		{name: "Cryptic Command", mana: map[string]int{"U": 4},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				bear := addPerm(gs, 2, "Grizzly Bears", "creature")
				bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
				return map[string]interface{}{"spell": modalOppSpell(gs, false), "bear": bear}
			},
			// The spell it was cast to counter is countered by someone else.
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				st["spell"].(*gameengine.StackItem).Countered = true
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				if modalOnBF(gs, st["bear"].(*gameengine.Permanent)) {
					t.Error("Cryptic Command: the chosen bounce mode didn't return the creature")
				}
				if n := len(gs.Seats[0].Hand); n != 0 {
					t.Errorf("Cryptic Command: the counter mode whose spell was gone drew instead (hand %d, want 0)", n)
				}
			}},
		{name: "Pyroblast", mana: map[string]int{"R": 1},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				blue := addPerm(gs, 1, "Delver of Secrets", "creature")
				blue.Card.Colors = []string{"U"}
				blue.Card.BasePower, blue.Card.BaseToughness = 1, 1
				return map[string]interface{}{"spell": modalOppSpell(gs, true), "blue": blue}
			},
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				st["spell"].(*gameengine.StackItem).Countered = true
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				if !modalOnBF(gs, st["blue"].(*gameengine.Permanent)) {
					t.Error("Pyroblast: cast to counter a blue spell, it destroyed a blue permanent instead")
				}
			}},
		{name: "Rakdos Charm", mana: map[string]int{"B": 1, "R": 1},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				art := addPerm(gs, 1, "Mind Stone", "artifact")
				art.Card.CMC = 2
				gs.Seats[2].Graveyard = append(gs.Seats[2].Graveyard,
					&gameengine.Card{Name: "Gravedigger", Owner: 2, Types: []string{"creature"}},
					&gameengine.Card{Name: "Unearth", Owner: 2, Types: []string{"sorcery"}})
				return map[string]interface{}{"art": art}
			},
			// The artifact it was cast at leaves before it resolves.
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				modalRemove(gs, st["art"].(*gameengine.Permanent))
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				if n := len(gs.Seats[2].Graveyard); n != 2 {
					t.Errorf("Rakdos Charm: cast as 'destroy target artifact', it exiled a graveyard (%d cards left, want 2)", n)
				}
			}},
		{name: "Merciless Eviction", mana: map[string]int{"W": 1, "B": 1, "C": 4},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				a := addPerm(gs, 1, "Grizzly Bears", "creature")
				b := addPerm(gs, 2, "Hill Giant", "creature")
				a.Card.BasePower, a.Card.BaseToughness = 2, 2
				b.Card.BasePower, b.Card.BaseToughness = 3, 3
				return map[string]interface{}{"a": a, "b": b}
			},
			// The creatures leave; artifacts arrive.
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				modalRemove(gs, st["a"].(*gameengine.Permanent))
				modalRemove(gs, st["b"].(*gameengine.Permanent))
				st["rock1"] = addPerm(gs, 1, "Mind Stone", "artifact")
				st["rock2"] = addPerm(gs, 2, "Arcane Signet", "artifact")
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				if !modalOnBF(gs, st["rock1"].(*gameengine.Permanent)) || !modalOnBF(gs, st["rock2"].(*gameengine.Permanent)) {
					t.Error("Merciless Eviction: cast as 'exile all creatures', it exiled the artifacts")
				}
			}},
		{name: "Mystic Confluence", mana: map[string]int{"U": 5},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				bear := addPerm(gs, 2, "Grizzly Bears", "creature")
				bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
				return map[string]interface{}{"spell": modalOppSpell(gs, false), "bear": bear}
			},
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				st["spell"].(*gameengine.StackItem).Countered = true
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				// Chosen at cast: counter, bounce, draw. The counter's
				// spell is gone: one bounce and one draw.
				if modalOnBF(gs, st["bear"].(*gameengine.Permanent)) {
					t.Error("Mystic Confluence: the bounce mode didn't return the creature")
				}
				if n := len(gs.Seats[0].Hand); n != 1 {
					t.Errorf("Mystic Confluence: hand %d after counter(gone)+bounce+draw, want 1", n)
				}
			}},
		{name: "Jeska's Will", mana: map[string]int{"R": 1, "C": 2},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				cmdr := addPerm(gs, 0, "Jeska, Thrice Reborn", "creature", "legendary")
				cmdr.Card.BasePower, cmdr.Card.BaseToughness = 0, 5
				gs.Seats[0].CommanderNames = []string{"Jeska, Thrice Reborn"}
				gs.Seats[1].Hand = []*gameengine.Card{{Name: "X", Owner: 1}, {Name: "Y", Owner: 1}}
				return map[string]interface{}{"cmdr": cmdr}
			},
			// "If you control a commander AS YOU CAST this spell": the
			// commander leaves before it resolves.
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				modalRemove(gs, st["cmdr"].(*gameengine.Permanent))
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				if n := len(gs.Seats[0].Exile); n != 3 {
					t.Errorf("Jeska's Will: cast with a commander (both modes), it exiled %d cards, want 3", n)
				}
			}},
		{name: "Will of the Jeskai", mana: map[string]int{"R": 1, "C": 3},
			before: func(t *testing.T, gs *gameengine.GameState) map[string]interface{} {
				cmdr := addPerm(gs, 0, "Jeska, Thrice Reborn", "creature", "legendary")
				cmdr.Card.BasePower, cmdr.Card.BaseToughness = 0, 5
				gs.Seats[0].CommanderNames = []string{"Jeska, Thrice Reborn"}
				return map[string]interface{}{"cmdr": cmdr}
			},
			between: func(gs *gameengine.GameState, st map[string]interface{}) {
				modalRemove(gs, st["cmdr"].(*gameengine.Permanent))
			},
			check: func(t *testing.T, gs *gameengine.GameState, st map[string]interface{}) {
				if n := len(gs.Seats[0].Hand); n != 5 {
					t.Errorf("Will of the Jeskai: cast with a commander (both modes), hand %d after resolving, want 5 (discard and draw five)", n)
				}
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ast, ok := corpus.Get(tc.name)
			if !ok {
				t.Fatalf("no row %q", tc.name)
			}
			gs := newGame(t, 4)
			gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
			for i, s := range gs.Seats {
				for j := 0; j < 10; j++ {
					s.Library = append(s.Library, &gameengine.Card{Name: "Library Card", Owner: i, Types: []string{"sorcery"}})
				}
			}
			st := tc.before(t, gs)
			types := []string{"sorcery"}
			if tc.name == "Cryptic Command" || tc.name == "Pyroblast" || tc.name == "Rakdos Charm" || tc.name == "Mystic Confluence" {
				types = []string{"instant"}
			}
			card := &gameengine.Card{Name: tc.name, Owner: 0, Types: types, TypeLine: types[0], AST: ast, Colors: []string{"U"}}
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
			for c, n := range tc.mana {
				gameengine.AddMana(gs, gs.Seats[0], c, n, "probe")
			}
			// CastSpell resolves the stack itself; the board change goes in
			// right after the spell's own cast handler has chosen its
			// modes, as an OnCast handler registered after it (removed
			// again by Reset).
			t.Cleanup(Reset)
			Global().OnCast(tc.name, func(gs *gameengine.GameState, item *gameengine.StackItem) {
				if item != nil && item.Card == card {
					tc.between(gs, st)
				}
			})
			if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
				t.Fatal(err)
			}
			gameengine.DrainStack(gs)
			tc.check(t, gs, st)
		})
	}
}

const modalCastChoiceRows = `{"name": "Jeska's Will", "oracle_text": "Choose one. If you control a commander as you cast this spell, you may choose both instead.\n• Add {R} for each card in target opponent's hand.\n• Exile the top three cards of your library. You may play them this turn.", "type_line": "Sorcery", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Jeska's Will", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander as you cast this spell, you may choose both instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "add_mana_per", "args": ["{R}", "card in target opponent's hand"], "layer": null}], "layer": null}, "raw": "• add {r} for each card in target opponent's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "• exile the top three cards of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "impulse_play", "args": ["you may play them this turn"], "layer": null}], "layer": null}, "raw": "you may play them this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Will of the Jeskai", "oracle_text": "Choose one. If you control a commander as you cast this spell, you may choose both instead.\n• Each player may discard their hand and draw five cards.\n• Each instant and sorcery card in your graveyard gains flashback until end of turn. The flashback cost is equal to its mana cost.", "type_line": "Sorcery", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Will of the Jeskai", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose one"], "layer": null}, "raw": "choose one"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if you control a commander"], "layer": null}, "raw": "if you control a commander as you cast this spell, you may choose both instead"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["modal-option: each player may discard their hand"], "layer": null}, {"__ast_type__": "Draw", "kind": "draw", "count": 5, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "• each player may discard their hand and draw five cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["each instant and sorcery card in your graveyard gains flashback until end of turn"], "layer": null}], "layer": null}, "raw": "• each instant and sorcery card in your graveyard gains flashback until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "named_cost_eq_mc", "args": ["flashback", "its"], "layer": null}, "raw": "the flashback cost is equal to its mana cost"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Merciless Eviction", "oracle_text": "Choose one —\n• Exile all artifacts.\n• Exile all creatures.\n• Exile all enchantments.\n• Exile all planeswalkers.", "type_line": "Sorcery", "mana_cost": "{4}{W}{B}", "cmc": 6.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Merciless Eviction", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • exile all artifacts. ; • exile all creatures. ; • exile all enchantments. ; • exile all planeswalkers"], "layer": null}, "raw": "choose one — • exile all artifacts. ; • exile all creatures. ; • exile all enchantments. ; • exile all planeswalkers"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rakdos Charm", "oracle_text": "Choose one —\n• Exile target player's graveyard.\n• Destroy target artifact.\n• Each creature deals 1 damage to its controller.", "type_line": "Instant", "mana_cost": "{B}{R}", "cmc": 2.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Rakdos Charm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • exile target player's graveyard. ; • destroy target artifact. ; • each creature deals 1 damage to its controller"], "layer": null}, "raw": "choose one — • exile target player's graveyard. ; • destroy target artifact. ; • each creature deals 1 damage to its controller"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cryptic Command", "oracle_text": "Choose two —\n• Counter target spell.\n• Return target permanent to its owner's hand.\n• Tap all creatures your opponents control.\n• Draw a card.", "type_line": "Instant", "mana_cost": "{1}{U}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cryptic Command", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose two — • counter target spell. ; • return target permanent to its owner's hand. ; • tap all creatures your opponents control. ; • draw a card"], "layer": null}, "raw": "choose two — • counter target spell. ; • return target permanent to its owner's hand. ; • tap all creatures your opponents control. ; • draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mystic Confluence", "oracle_text": "Choose three. You may choose the same mode more than once.\n• Counter target spell unless its controller pays {3}.\n• Return target creature to its owner's hand.\n• Draw a card.", "type_line": "Instant", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mystic Confluence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modal_header_orphan", "args": ["choose three"], "layer": null}, "raw": "choose three"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "modes_repeatable", "args": [], "layer": null}, "raw": "you may choose the same mode more than once"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterSpell", "kind": "counter_spell", "target": {"__ast_type__": "Filter", "base": "spell", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "unless": null}], "layer": null}, "raw": "• counter target spell unless its controller pays {3}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Bounce", "kind": "bounce", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "to": "owners_hand"}], "layer": null}, "raw": "• return target creature to its owner's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "• draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pyroblast", "oracle_text": "Choose one —\n• Counter target spell if it's blue.\n• Destroy target permanent if it's blue.", "type_line": "Instant", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Pyroblast", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose one — • counter target spell if it's blue. ; • destroy target permanent if it's blue"], "layer": null}, "raw": "choose one — • counter target spell if it's blue. ; • destroy target permanent if it's blue"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
