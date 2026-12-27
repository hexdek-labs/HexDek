package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r19 g1804 #516-#540: Necromancer's Covenant ("exile all creature
// cards from target player's graveyard") exiled the creatures on every
// battlefield, its controller's commander Varina included, and touched no
// graveyard. "exile all <type> cards from <whose> graveyard" lost its
// graveyard in export (astload graveyard_mass_exile.go). Table over
// verbatim prod rows; 4 seats, source on seat 0.
func TestGraveyardMassExileR19(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(graveyardMassExileR19Rows))
	if err != nil {
		t.Fatal(err)
	}
	type board struct {
		gs              *GameState
		ownBF, oppBF    *Permanent
		own, opp1, opp2 *Card // creature cards in seat 0/1/2 graveyards
		opp1b, opp1Inst *Card
	}
	setup := func() board {
		gs := NewGameState(4, rand.New(rand.NewSource(19)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 21, "main", "precombat_main"
		mk := func(seat int, name string, types ...string) *Card {
			c := &Card{Name: name, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2}
			gs.Seats[seat].Graveyard = append(gs.Seats[seat].Graveyard, c)
			return c
		}
		bf := func(seat int, name string) *Permanent {
			p := &Permanent{Card: &Card{Name: name, Owner: seat, Types: []string{"creature"}, BasePower: 3, BaseToughness: 3},
				Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		b := board{gs: gs}
		b.ownBF, b.oppBF = bf(0, "Varina, Lich Queen"), bf(1, "Ragavan, Nimble Pilferer")
		b.own = mk(0, "Gravedigger", "creature")
		b.opp1, b.opp1b, b.opp1Inst = mk(1, "Eternal Witness", "creature"), mk(1, "Hedron Crab", "creature"), mk(1, "Brainstorm", "instant")
		b.opp2 = mk(2, "Stitcher's Supplier", "creature")
		return b
	}
	inGY := func(gs *GameState, c *Card) bool {
		for _, s := range gs.Seats {
			for _, g := range s.Graveyard {
				if g == c {
					return true
				}
			}
		}
		return false
	}
	onBF := func(gs *GameState, p *Permanent) bool {
		for _, s := range gs.Seats {
			for _, q := range s.Battlefield {
				if q == p {
					return true
				}
			}
		}
		return false
	}
	effectOf := func(name string, idx int) gameast.Effect {
		ast, ok := corpus.Get(name)
		if !ok {
			t.Fatalf("no row %q", name)
		}
		switch a := ast.Abilities[idx].(type) {
		case *gameast.Triggered:
			return a.Effect
		case *gameast.Activated:
			return a.Effect
		case *gameast.Static:
			return typedSpellBodyEffect(&Card{Name: name, AST: ast, Types: []string{"sorcery"}})
		}
		t.Fatalf("%s ability %d has no effect", name, idx)
		return nil
	}
	cases := []struct {
		name    string
		idx     int
		exiled  func(b board) []*Card
		remains func(b board) []*Card
	}{
		{"Necromancer's Covenant", 0, // target player's: the opponent with the most
			func(b board) []*Card { return []*Card{b.opp1, b.opp1b} },
			func(b board) []*Card { return []*Card{b.opp1Inst, b.opp2, b.own} }},
		{"Zombie Mob", 1, // your graveyard
			func(b board) []*Card { return []*Card{b.own} },
			func(b board) []*Card { return []*Card{b.opp1, b.opp1b, b.opp2, b.opp1Inst} }},
		{"Honor the Fallen", 0, // all graveyards, creature cards
			func(b board) []*Card { return []*Card{b.own, b.opp1, b.opp1b, b.opp2} },
			func(b board) []*Card { return []*Card{b.opp1Inst} }},
		{"Kaya, Geist Hunter", 3, // all cards from all graveyards
			func(b board) []*Card { return []*Card{b.own, b.opp1, b.opp1b, b.opp2, b.opp1Inst} },
			func(b board) []*Card { return nil }},
	}
	for _, tc := range cases {
		b := setup()
		ast, _ := corpus.Get(tc.name)
		src := &Permanent{Card: &Card{Name: tc.name, AST: ast, Owner: 0, Types: []string{"enchantment"}},
			Controller: 0, Owner: 0, Timestamp: b.gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		b.gs.Seats[0].Battlefield = append(b.gs.Seats[0].Battlefield, src)
		ResolveEffect(b.gs, src, effectOf(tc.name, tc.idx))
		if !onBF(b.gs, b.ownBF) || !onBF(b.gs, b.oppBF) {
			t.Errorf("%s exiled creatures from the battlefield (own on=%v, opponent's on=%v)", tc.name, onBF(b.gs, b.ownBF), onBF(b.gs, b.oppBF))
		}
		for _, c := range tc.exiled(b) {
			if inGY(b.gs, c) {
				t.Errorf("%s: %s is still in a graveyard", tc.name, c.Name)
			}
		}
		for _, c := range tc.remains(b) {
			if !inGY(b.gs, c) {
				t.Errorf("%s: %s left its graveyard", tc.name, c.Name)
			}
		}
	}
}

const graveyardMassExileR19Rows = `{"name": "Haunting Echoes", "oracle_text": "Exile all cards from target player's graveyard other than basic land cards. For each card exiled this way, search that player's library for all cards with the same name as that card and exile them. Then that player shuffles.", "type_line": "Sorcery", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Haunting Echoes", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile all cards from target player's graveyard other than basic land cards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "for_each", "args": ["card exiled this way"]}, "body": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["search that player's library for all cards with the same name as that card"], "layer": null}, "else_body": null}, {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, {"__ast_type__": "Shuffle", "kind": "shuffle", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["that"]}}]}], "layer": null}, "raw": "for each card exiled this way, search that player's library for all cards with the same name as that card and exile them. then that player shuffles"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necromancer's Covenant", "oracle_text": "When this enchantment enters, exile all creature cards from target player's graveyard, then create a 2/2 black Zombie creature token for each card exiled this way.\nZombies you control have lifelink.", "type_line": "Enchantment", "mana_cost": "{3}{W}{B}{B}", "cmc": 6.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Necromancer's Covenant", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, exile all creature cards from target player's graveyard, then create a 2/2 black zombie creature token for each card exiled this way"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["zombies you control have lifelink"], "layer": null}, "raw": "zombies you control have lifelink"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Zombie Mob", "oracle_text": "This creature enters with a +1/+1 counter on it for each creature card in your graveyard.\nWhen this creature enters, exile all creature cards from your graveyard.", "type_line": "Creature — Zombie", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Zombie Mob", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": ["var", "+1/+1", "for_each:creature card in your graveyard"], "layer": null}, "raw": "this creature enters with a +1/+1 counter on it for each creature card in your graveyard"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, exile all creature cards from your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Honor the Fallen", "oracle_text": "Exile all creature cards from all graveyards. You gain 1 life for each card exiled this way.", "type_line": "Instant", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Honor the Fallen", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}], "layer": null}, "raw": "exile all creature cards from all graveyards"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "you gain 1 life for each card exiled this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kaya, Geist Hunter", "oracle_text": "+1: Creatures you control gain deathtouch until end of turn. Put a +1/+1 counter on up to one target creature token you control.\n−2: Until end of turn, if one or more tokens would be created under your control, twice that many of those tokens are created instead.\n−6: Exile all cards from all graveyards, then create a 1/1 white Spirit creature token with flying for each card exiled this way.", "type_line": "Legendary Planeswalker — Kaya", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Kaya, Geist Hunter", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "deathtouch", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "timing_restriction": null, "raw": "+1: creatures you control gain deathtouch until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "up_to_n", "count": 1, "targeted": true, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put a +1/+1 counter on up to one target creature token you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, if one or more tokens would be created under your control, twice that many of those tokens are created instead"], "layer": null}, "timing_restriction": null, "raw": "−2: until end of turn, if one or more tokens would be created under your control, twice that many of those tokens are created instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "card", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "−6: exile all cards from all graveyards, then create a 1/1 white spirit creature token with flying for each card exiled this way"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
