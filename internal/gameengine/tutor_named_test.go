package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Search your library [and/or graveyard] for a card named X" tutors lost
// the name in export: the query was a bare "card", so the resolver fetched
// the highest mana value card in the library. "and/or graveyard" and "put
// it onto the battlefield" were dropped too. astload's tutor_named pass
// reads them back. Verbatim prod rows, 4 seats; the named card sits beside
// a bigger card the old resolver would have taken.
func TestNamedCardTutors(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(namedTutorRows))
	if err != nil {
		t.Fatal(err)
	}
	type where int
	const (
		inLibrary where = iota
		inGraveyard
	)
	cases := []struct {
		card   string
		raw    string // the ability whose effect is resolved
		target string // the named card
		from   where
		dest   string // "hand" or "battlefield"
	}{
		{"Nissa Revane", "+1: search your library for a card named nissa's chosen", "Nissa's Chosen", inLibrary, "battlefield"},
		{"Elspeth, Undaunted Hero", "−2: search your library and/or graveyard", "Sunlit Hoplite", inGraveyard, "battlefield"},
		{"Elspeth, Undaunted Hero", "−2: search your library and/or graveyard", "Sunlit Hoplite", inLibrary, "battlefield"},
		{"Sorin's Guide", "when this creature enters", "Sorin, Vampire Lord", inLibrary, "hand"},
		{"Sorin's Guide", "when this creature enters", "Sorin, Vampire Lord", inGraveyard, "hand"},
		{"Vraska's Scorn", "you may search your library and/or graveyard", "Vraska, Scheming Gorgon", inGraveyard, "hand"},
	}
	for _, tc := range cases {
		ast, ok := corpus.Get(tc.card)
		if !ok {
			t.Fatalf("no row for %s", tc.card)
		}
		var eff gameast.Effect
		for _, ab := range ast.Abilities {
			switch a := ab.(type) {
			case *gameast.Activated:
				if strings.HasPrefix(a.Raw, tc.raw) {
					eff = a.Effect
				}
			case *gameast.Triggered:
				if strings.HasPrefix(a.Raw, tc.raw) {
					eff = a.Effect
				}
			case *gameast.Static:
				if strings.HasPrefix(a.Raw, tc.raw) && a.Modification != nil && len(a.Modification.Args) > 0 {
					eff, _ = a.Modification.Args[0].(gameast.Effect)
				}
			}
		}
		if eff == nil {
			t.Fatalf("%s: no ability %q", tc.card, tc.raw)
		}
		gs := NewGameState(4, rand.New(rand.NewSource(3)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 9, "main", "precombat_main"
		seat := gs.Seats[2]
		big := &Card{Name: "Emrakul, the Aeons Torn", Owner: 2, Types: []string{"legendary", "creature"}, CMC: 15, BasePower: 15, BaseToughness: 15}
		named := &Card{Name: tc.target, Owner: 2, Types: []string{"creature"}, CMC: 2, BasePower: 2, BaseToughness: 2}
		if strings.Contains(tc.target, ",") {
			named.Types = []string{"legendary", "planeswalker"}
		}
		seat.Library = []*Card{big, {Name: "Forest", Owner: 2, Types: []string{"land", "basic", "forest"}}}
		if tc.from == inGraveyard {
			seat.Graveyard = []*Card{named}
		} else {
			seat.Library = append(seat.Library, named)
		}
		src := &Permanent{Card: &Card{Name: tc.card, AST: ast, Owner: 2, Types: []string{"creature"}}, Controller: 2, Owner: 2,
			Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		seat.Battlefield = append(seat.Battlefield, src)
		ResolveEffect(gs, src, eff)

		inHand, onField := false, false
		for _, c := range seat.Hand {
			if c == named {
				inHand = true
			}
			if c == big {
				t.Errorf("%s: fetched %s instead of %s", tc.card, big.Name, tc.target)
			}
		}
		for _, p := range seat.Battlefield {
			if p.Card == named {
				onField = true
			}
			if p.Card == big {
				t.Errorf("%s: put %s onto the battlefield instead of %s", tc.card, big.Name, tc.target)
			}
		}
		got := map[bool]string{true: "hand"}[inHand]
		if onField {
			got = "battlefield"
		}
		if got != tc.dest {
			t.Errorf("%s (named card in %v): %s ended in %q, want %q", tc.card, map[where]string{inLibrary: "library", inGraveyard: "graveyard"}[tc.from], tc.target, got, tc.dest)
		}
	}
}

const namedTutorRows = `{"name": "Nissa Revane", "oracle_text": "+1: Search your library for a card named Nissa's Chosen, put it onto the battlefield, then shuffle.\n+1: You gain 2 life for each Elf you control.\n−7: Search your library for any number of Elf creature cards, put them onto the battlefield, then shuffle.", "type_line": "Legendary Planeswalker — Nissa", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Nissa Revane", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "+1: search your library for a card named nissa's chosen, put it onto the battlefield, then shuffle"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "GainLife", "kind": "gain_life", "amount": "var", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+1: you gain 2 life for each elf you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−7"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["search your library for any number of elf creature cards, put them onto the battlefield, then shuffle"], "layer": null}, "timing_restriction": null, "raw": "−7: search your library for any number of elf creature cards, put them onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Elspeth, Undaunted Hero", "oracle_text": "+2: Put a +1/+1 counter on each of up to two target creatures.\n−2: Search your library and/or graveyard for a card named Sunlit Hoplite and put it onto the battlefield. If you search your library this way, shuffle.\n−8: Until end of turn, creatures you control gain flying and get +X/+X, where X is your devotion to white.", "type_line": "Legendary Planeswalker — Elspeth", "mana_cost": "{2}{W}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Elspeth, Undaunted Hero", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+2"]}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "of", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "+2: put a +1/+1 counter on each of up to two target creatures"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−2"]}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "−2: search your library and/or graveyard for a card named sunlit hoplite and put it onto the battlefield"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "shuffle_clause", "args": [], "layer": null}, "raw": "if you search your library this way, shuffle"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−8"]}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["until end of turn, creatures you control gain flying and get +x/+x, where x is your devotion to white"], "layer": null}, "timing_restriction": null, "raw": "−8: until end of turn, creatures you control gain flying and get +x/+x, where x is your devotion to white"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sorin's Guide", "oracle_text": "When this creature enters, you may search your library and/or graveyard for a card named Sorin, Vampire Lord, reveal it, and put it into your hand. If you search your library this way, shuffle.", "type_line": "Creature — Vampire", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sorin's Guide", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may search your library and/or graveyard for a card named sorin, vampire lord, reveal it, and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "shuffle_clause", "args": [], "layer": null}, "raw": "if you search your library this way, shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vraska's Scorn", "oracle_text": "Target opponent loses 4 life. You may search your library and/or graveyard for a card named Vraska, Scheming Gorgon, reveal it, and put it into your hand. If you search your library this way, shuffle.", "type_line": "Sorcery", "mana_cost": "{2}{B}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Vraska's Scorn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 4, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "target opponent loses 4 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}}], "layer": null}, "raw": "you may search your library and/or graveyard for a card named vraska, scheming gorgon, reveal it, and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "shuffle_clause", "args": [], "layer": null}, "raw": "if you search your library this way, shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Captain Kirk, Boldly Going", "oracle_text": "Vigilance\nSpacecraft creatures you control get +3/+3.\nWhenever Captain Kirk enters or attacks, search your library and/or graveyard for a basic land card or a card named Starship Enterprise, reveal it, and put it into your hand. If you search your library this way, shuffle.", "type_line": "Legendary Creature — Human Officer", "mana_cost": "{1}{G}{W}{U}", "cmc": 4.0, "colors": ["G", "U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Captain Kirk, Boldly Going", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribal_anthem_get", "args": ["spacecraft creature", 3, 3], "layer": null}, "raw": "spacecraft creatures you control get +3/+3"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "hand", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ kirk enters or attacks, search your library and/or graveyard for a basic land card or a card named starship enterprise, reveal it, and put it into your hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "shuffle_clause", "args": [], "layer": null}, "raw": "if you search your library this way, shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
