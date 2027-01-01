package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Printed "whenever <actor> dies" / "... is put into a graveyard from the
// battlefield" observers whose actor wording the fixed list refused now
// fire, read by the actor grammar (graveyard_actor.go). Each case kills a
// permanent that matches and one that doesn't. 4 seats; verbatim rows.

type gyActorCase struct {
	card        string
	match, miss func(gs *GameState) *Permanent
}

func gyVictim(gs *GameState, seat int, types ...string) *Permanent {
	return addBattlefield(gs, seat, "Victim", 2, 2, types...)
}

func gyObserverFired(gs *GameState, name string) bool {
	for _, e := range gs.EventLog {
		if e.Kind == "triggered_ability" && e.Source == name {
			return true
		}
	}
	return false
}

func TestGraveyardActor_ObserversFire(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(gyActorRows)))
	if err != nil {
		t.Fatal(err)
	}
	black := func(seat int) func(gs *GameState) *Permanent {
		return func(gs *GameState) *Permanent {
			v := gyVictim(gs, seat, "creature")
			v.Card.Colors = []string{"B"}
			return v
		}
	}
	plain := func(seat int, types ...string) func(gs *GameState) *Permanent {
		return func(gs *GameState) *Permanent { return gyVictim(gs, seat, types...) }
	}
	cases := []gyActorCase{
		// "another creature you own dies": seat 0 owns it (even under another's control).
		{"Athreos, God of Passage", plain(0, "creature"), plain(2, "creature")},
		{"Prince of Thralls", plain(2, "artifact"), plain(0, "artifact")},
		{"Teysa, Orzhov Scion", black(0), plain(0, "creature")},
		{"Rising Populace", plain(0, "planeswalker"), plain(0, "artifact")},
		{"Soulcatcher", func(gs *GameState) *Permanent {
			v := gyVictim(gs, 2, "creature")
			v.Card.AST = nil
			v.GrantedAbilities = append(v.GrantedAbilities, "flying")
			return v
		}, plain(2, "creature")},
		{"Kheru Bloodsucker", func(gs *GameState) *Permanent {
			return addBattlefield(gs, 0, "Big", 4, 4, "creature")
		}, plain(0, "creature")},
		{"Joel, Resolute Survivor", plain(2, "creature", "token"), plain(2, "creature")},
		{"Kothophed, Soul Hoarder", plain(2, "enchantment"), plain(0, "enchantment")},
		{"Yomiji, Who Bars the Way", plain(2, "legendary", "artifact"), plain(2, "artifact")},
		{"Missy", plain(2, "creature"), plain(2, "artifact", "creature")},
		{"Last Laugh", plain(2, "land"), nil},
	}
	for _, tc := range cases {
		ast, ok := c.Get(tc.card)
		if !ok {
			t.Fatalf("no row for %s", tc.card)
		}
		for i, mk := range []func(gs *GameState) *Permanent{tc.match, tc.miss} {
			if mk == nil {
				continue
			}
			gs := newTestGame(t, 4)
			gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
			obs := addBattlefield(gs, 0, tc.card, 3, 3, "creature", "enchantment")
			obs.Card.AST = ast
			v := mk(gs)
			if tc.card == "Athreos, God of Passage" && i == 0 {
				// owned by seat 0, controlled by seat 2
				gs.Seats[0].Battlefield = removePerm(gs.Seats[0].Battlefield, v)
				v.Controller = 2
				gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, v)
			}
			if tc.card == "Kothophed, Soul Hoarder" || tc.card == "Prince of Thralls" || tc.card == "Joel, Resolute Survivor" || tc.card == "Yomiji, Who Bars the Way" || tc.card == "Last Laugh" || tc.card == "Rising Populace" {
				SacrificePermanent(gs, v, "test")
			} else {
				DestroyPermanent(gs, v, nil)
			}
			if got := gyObserverFired(gs, tc.card); got != (i == 0) {
				t.Errorf("%s: %s victim fired=%v", tc.card, map[int]string{0: "matching", 1: "non-matching"}[i], got)
			}
		}
	}
}

// End to end: Athreos's "return it to your hand unless target opponent
// pays 3 life" and Prince of Thralls's "put that card onto the battlefield
// under your control unless that opponent pays 3 life".
func TestGraveyardActor_AthreosPrinceUnless(t *testing.T) {
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(gyActorRows)))
	if err != nil {
		t.Fatal(err)
	}
	for _, card := range []string{"Athreos, God of Passage", "Prince of Thralls"} {
		for _, pay := range []bool{true, false} {
			gs := newTestGame(t, 4)
			gs.Turn, gs.Active, gs.Phase, gs.Step = 3, 0, "main", "precombat_main"
			h := &unlessHat{pay: pay}
			gs.Seats[1].Hat, gs.Seats[2].Hat, gs.Seats[3].Hat = h, h, h
			ast, _ := c.Get(card)
			obs := addBattlefield(gs, 0, card, 5, 4, "creature")
			obs.Card.AST = ast
			seat := 0
			if card == "Prince of Thralls" {
				seat = 2
			}
			v := addBattlefield(gs, seat, "Bear", 2, 2, "creature")
			DestroyPermanent(gs, v, nil)
			DrainStack(gs)
			if len(h.offers) != 1 || h.offers[0].Life != 3 {
				t.Fatalf("%s pay=%v: offers %+v", card, pay, h.offers)
			}
			inHand, mine := false, false
			for _, x := range gs.Seats[0].Hand {
				if x == v.Card {
					inHand = true
				}
			}
			for _, x := range gs.Seats[0].Battlefield {
				if x.Card == v.Card {
					mine = true
				}
			}
			got := inHand || mine
			if got == pay {
				t.Errorf("%s pay=%v: returned/stolen = %v", card, pay, got)
			}
		}
	}
}

const gyActorRows = `
{"name": "Soulcatcher", "oracle_text": "Flying\nWhenever a creature with flying dies, put a +1/+1 counter on this creature.", "type_line": "Creature — Bird Soldier", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Soulcatcher", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature with flying dies, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rising Populace", "oracle_text": "Whenever another creature or planeswalker you control dies, put a +1/+1 counter on this creature.", "type_line": "Creature — Human", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Rising Populace", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature or planeswalker you control dies, put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yomiji, Who Bars the Way", "oracle_text": "Whenever a legendary permanent other than Yomiji is put into a graveyard from the battlefield, return that card to its owner's hand.", "type_line": "Legendary Creature — Spirit", "mana_cost": "{5}{W}{W}", "cmc": 7.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Yomiji, Who Bars the Way", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["from the battlefield, return that card to its owner's hand"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a legendary permanent other than ~ is put into a graveyard from the battlefield, return that card to its owner's hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kheru Bloodsucker", "oracle_text": "Whenever a creature you control with toughness 4 or greater dies, each opponent loses 2 life and you gain 2 life.\n{2}{B}, Sacrifice another creature: Put a +1/+1 counter on this creature.", "type_line": "Creature — Vampire", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Kheru Bloodsucker", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control with toughness 4 or greater dies, each opponent loses 2 life and you gain 2 life"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "another", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{2}{b}, sacrifice another creature: put a +1/+1 counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Last Laugh", "oracle_text": "Whenever a permanent other than this enchantment is put into a graveyard from the battlefield, this enchantment deals 1 damage to each creature and each player.\nWhen no creatures are on the battlefield, sacrifice this enchantment.", "type_line": "Enchantment", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Last Laugh", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["from the battlefield, this enchantment deals 1 damage to each creature and each player"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a permanent other than this enchantment is put into a graveyard from the battlefield, this enchantment deals 1 damage to each creature and each player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "conditional_sacrifice", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["creatures are on the battlefield, sacrifice this enchantment"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when no creatures are on the battlefield, sacrifice this enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Joel, Resolute Survivor", "oracle_text": "Menace\nWhenever a creature token dies, put a +1/+1 counter on Joel and draw a card. This ability triggers only once each turn.\nPartner—Survivors (You can have two commanders if both have this ability.)", "type_line": "Legendary Creature — Human Survivor", "mana_cost": "{3}{B}{G}", "cmc": 5.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Joel, Resolute Survivor", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": "once_per_turn", "raw": "whenever a creature token dies, put a +1/+1 counter on ~ and draw a card"}, {"__ast_type__": "Keyword", "name": "partner-survivors", "args": [], "raw": "partner-survivors"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Edea, Possessed Sorceress", "oracle_text": "Ward {2}\nAt the beginning of combat on your turn, gain control of target creature an opponent controls until end of turn. Untap that creature. It gains haste until end of turn.\nWhenever a creature you control but don't own dies, return it to the battlefield under its owner's control and you draw a card.", "type_line": "Legendary Creature — Human Warlock", "mana_cost": "{2}{U}{B}{R}", "cmc": 5.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Edea, Possessed Sorceress", "abilities": [{"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "GainControl", "kind": "gain_control", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, gain control of target creature an opponent controls until end of turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "that_creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "untap that creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "that_thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "exile", "destination": "battlefield", "controller": "owner", "with_modifications": []}, {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control but don't own dies, return it to the battlefield under its owner's control and you draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Teysa, Orzhov Scion", "oracle_text": "Sacrifice three white creatures: Exile target creature.\nWhenever another black creature you control dies, create a 1/1 white Spirit creature token with flying.", "type_line": "Legendary Creature — Human Advisor", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Teysa, Orzhov Scion", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "white", "quantifier": "one", "count": 3, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Exile", "kind": "exile", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "until": null, "face_down": false}, "timing_restriction": null, "raw": "sacrifice three white creatures: exile target creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [1, 1], "types": ["spirit"], "color": ["W"], "keywords": ["flying"], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another black creature you control dies, create a 1/1 white spirit creature token with flying"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kothophed, Soul Hoarder", "oracle_text": "Flying\nWhenever a permanent owned by another player is put into a graveyard from the battlefield, you draw a card and you lose 1 life.", "type_line": "Legendary Creature — Demon", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Kothophed, Soul Hoarder", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["from the battlefield, you draw a card and you lose 1 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a permanent owned by another player is put into a graveyard from the battlefield, you draw a card and you lose 1 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Missy", "oracle_text": "Whenever another nonartifact creature dies, return it to the battlefield under your control face down and tapped. It's a 2/2 Cyberman artifact creature.\nAt the beginning of your end step, each opponent faces a villainous choice — Each artifact creature you control deals 1 damage to that opponent, or you draw a card and chaos ensues.", "type_line": "Legendary Creature — Time Lord Rogue", "mana_cost": "{3}{U}{B}{R}", "cmc": 6.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Missy", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return it to the battlefield under your control face down and tapped"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another nonartifact creature dies, return it to the battlefield under your control face down and tapped"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["it's a 2/2 cyberman artifact creature"], "layer": null}], "layer": null}, "raw": "it's a 2/2 cyberman artifact creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "villainous_choice", "args": ["each_opponent", {"__ast_type__": "Choice", "kind": "choice", "options": [{"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each artifact creature you control deals 1 damage to that opponent"], "layer": null}, {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["you draw a card and chaos ensues"], "layer": null}], "pick": 1, "or_more": false}], "layer": null}, "raw": "each opponent faces a villainous choice - each artifact creature you control deals 1 damage to that opponent, or you draw a card and chaos ensues"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, each opponent faces a villainous choice - each artifact creature you control deals 1 damage to that opponent, or you draw a card and chaos ensues"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["missy"], "layer": null}, "raw": "<yield:long-tail:missy>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Athreos, God of Passage", "oracle_text": "Indestructible\nAs long as your devotion to white and black is less than seven, Athreos isn't a creature.\nWhenever another creature you own dies, return it to your hand unless target opponent pays 3 life.", "type_line": "Legendary Enchantment Creature — God", "mana_cost": "{1}{W}{B}", "cmc": 3.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Athreos, God of Passage", "abilities": [{"__ast_type__": "Keyword", "name": "indestructible", "args": [], "raw": "indestructible"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "devotion_gated_not_creature", "args": [["white", "black"], "seven"], "layer": null}, "raw": "as long as your devotion to white and black is less than seven, ~ isn't a creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_typed_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["return it to your hand unless target opponent pays 3 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature you own dies, return it to your hand unless target opponent pays 3 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Prince of Thralls", "oracle_text": "Whenever a permanent an opponent controls is put into a graveyard, put that card onto the battlefield under your control unless that opponent pays 3 life.", "type_line": "Creature — Demon", "mana_cost": "{4}{U}{B}{B}{R}", "cmc": 8.0, "colors": ["B", "R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Prince of Thralls", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "to_graveyard", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put that card onto the battlefield under your control unless that opponent pays 3 life"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a permanent an opponent controls is put into a graveyard, put that card onto the battlefield under your control unless that opponent pays 3 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
