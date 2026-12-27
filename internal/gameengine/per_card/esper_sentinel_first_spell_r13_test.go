package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Verbatim prod rows.
const esperSentinelR13Rows = `{"name": "Baral and Kari Zev", "oracle_text": "First strike, menace\nWhenever you cast your first instant or sorcery spell each turn, you may cast a spell with lesser mana value that shares a card type with it from your hand without paying its mana cost. If you don't, create First Mate Ragavan, a legendary 2/1 red Monkey Pirate creature token. It gains haste until end of turn.", "type_line": "Legendary Creature — Human", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Baral and Kari Zev", "abilities": [{"__ast_type__": "Keyword", "name": "first strike", "args": [], "raw": "first strike"}, {"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your first instant or sorcery spell each turn, you may cast a spell with lesser mana value that shares a card type with it from your hand without paying its mana cost. if you don't, create first mate ragavan, a legendary 2/1 red monkey pirate creature token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast your first instant or sorcery spell each turn, you may cast a spell with lesser mana value that shares a card type with it from your hand without paying its mana cost. if you don't, create first mate ragavan, a legendary 2/1 red monkey pirate creature token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["haste"], "layer": null}, "raw": "it gains haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Esper Sentinel", "oracle_text": "Whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {X}, where X is this creature's power.", "type_line": "Artifact Creature — Human Soldier", "mana_cost": "{W}", "cmc": 1.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Esper Sentinel", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, draw a card unless that player pays {x}, where x is this creature's power"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their first noncreature spell each turn, draw a card unless that player pays {x}, where x is this creature's power"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kraum, Ludevic's Opus", "oracle_text": "Flying, haste\nWhenever an opponent casts their second spell each turn, draw a card.\nPartner (You can have two commanders if both have partner.)", "type_line": "Legendary Creature — Zombie Horror", "mana_cost": "{3}{U}{R}", "cmc": 5.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Kraum, Ludevic's Opus", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "haste", "args": [], "raw": "haste"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their second spell each turn, draw a card"}, {"__ast_type__": "Keyword", "name": "partner", "args": [], "raw": "partner"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Opt", "oracle_text": "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.", "type_line": "Instant", "mana_cost": "{U}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Opt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Scry", "kind": "scry", "count": 1}], "layer": null}, "raw": "scry 1"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Stella Lee, Wild Card", "oracle_text": "Whenever you cast your second spell each turn, exile the top card of your library. Until the end of your next turn, you may play that card.\n{T}: Copy target instant or sorcery spell you control. You may choose new targets for the copy. Activate only if you've cast three or more spells this turn.", "type_line": "Legendary Creature — Human Rogue", "mana_cost": "{1}{U}{R}", "cmc": 3.0, "colors": ["R", "U"], "ast": {"__ast_type__": "CardAST", "name": "Stella Lee, Wild Card", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "ordinal_trigger_tail", "args": ["your second spell each turn, exile the top card of your library"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast your second spell each turn, exile the top card of your library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "until_next_turn", "args": ["until the end of your next turn, you may play that card"], "layer": null}, "raw": "until the end of your next turn, you may play that card"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "CopySpell", "kind": "copy_spell", "target": {"__ast_type__": "Filter", "base": "instant_or_sorcery_spell", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "may_choose_new_targets": true}, "timing_restriction": null, "raw": "{t}: copy target instant or sorcery spell you control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "copy_retarget", "args": [], "layer": null}, "raw": "you may choose new targets for the copy"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "activation_restriction", "args": ["activate only if you've cast three or more spells this turn"], "layer": null}, "raw": "activate only if you've cast three or more spells this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Monologue Tax", "oracle_text": "Whenever an opponent casts their second spell each turn, you create a Treasure token.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Monologue Tax", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, you create a treasure token"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their second spell each turn, you create a treasure token"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mangara, the Diplomat", "oracle_text": "Lifelink\nWhenever an opponent attacks with creatures, if two or more of those creatures are attacking you and/or planeswalkers you control, draw a card.\nWhenever an opponent casts their second spell each turn, draw a card.", "type_line": "Legendary Creature — Human Cleric", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Mangara, the Diplomat", "abilities": [{"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "with_modifier", "args": ["with creatures, if two or more of those creatures are attacking you and/or planeswalkers you control, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent attacks with creatures, if two or more of those creatures are attacking you and/or planeswalkers you control, draw a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their second spell each turn, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mind's Dilation", "oracle_text": "Whenever an opponent casts their first spell each turn, that player exiles the top card of their library. If it's a nonland card, you may cast it without paying its mana cost.", "type_line": "Enchantment", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mind's Dilation", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "opp_cast", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["each turn, that player exiles the top card of their library"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever an opponent casts their first spell each turn, that player exiles the top card of their library"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "card_type_check", "args": ["nonland card"], "layer": null}, "you may cast it without paying its mana cost"], "layer": null}, "raw": "if it's a nonland card, you may cast it without paying its mana cost"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

// Tape r13 g1202 T29: Esper Sentinel ("Whenever an opponent casts their
// first noncreature spell each turn, draw a card unless that player pays
// {X}") triggered correctly for S2's first noncreature spell, then went on
// the stack again for S2's second and third noncreature spells (Battlemage's
// Bracers, Swords to Plowshares) and resolved doing nothing. The
// first-spell check ran only at resolution.
func TestEsperSentinelR13_OnlyFirstNoncreatureSpellTriggers(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(esperSentinelR13Rows))
	if err != nil {
		t.Fatal(err)
	}
	sentinelAST, _ := corpus.Get("Esper Sentinel")
	optAST, _ := corpus.Get("Opt")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 29, 2, "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
	}
	sentinel := addPerm(gs, 0, "Esper Sentinel", "artifact", "creature", "human", "soldier")
	sentinel.Card.AST = sentinelAST
	sentinel.Card.BasePower, sentinel.Card.BaseToughness = 1, 1

	sentinelTriggers := func() int {
		n := 0
		for _, ev := range gs.EventLog {
			if ev.Kind == "triggered_ability" && ev.Source == "Esper Sentinel" {
				n++
			}
		}
		return n
	}
	for i := 0; i < 3; i++ {
		opt := &gameengine.Card{Name: "Opt", Owner: 2, Types: []string{"instant"}, TypeLine: "instant", AST: optAST, CMC: 1, ManaCostString: "{U}"}
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, opt)
		gameengine.AddMana(gs, gs.Seats[2], "U", 1, "probe")
		if err := gameengine.CastSpell(gs, 2, opt, nil); err != nil {
			t.Fatalf("cast %d: %v", i, err)
		}
		gameengine.DrainStack(gs)
		if got := sentinelTriggers(); got != 1 {
			t.Fatalf("after noncreature spell %d, Esper Sentinel triggered %d times; want exactly 1 (first noncreature spell each turn only)", i+1, got)
		}
	}
}

// The same resolution-time gate made the "second spell each turn" cards
// put a do-nothing trigger on the stack for every other spell: Kraum,
// Ludevic's Opus (an opponent's second spell) and Stella Lee, Wild Card
// (your second spell) stand for the family (Kraum, Violent Cacophony and
// Saruman of Many Colors share the condition).
func TestSecondSpellEachTurnR13_TriggersOnlyOnTheSecondSpell(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(esperSentinelR13Rows))
	if err != nil {
		t.Fatal(err)
	}
	optAST, _ := corpus.Get("Opt")
	for _, tc := range []struct {
		name   string
		caster int
		want   []int
	}{
		{"Kraum, Ludevic's Opus", 2, []int{0, 1, 1}},
		{"Stella Lee, Wild Card", 0, []int{0, 1, 1}},
		{"Mangara, the Diplomat", 3, []int{0, 1, 1}},
		{"Monologue Tax", 1, []int{0, 1, 1}},
		{"Mind's Dilation", 2, []int{1, 1, 1}},
		{"Baral and Kari Zev", 0, []int{1, 1, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ast, _ := corpus.Get(tc.name)
			gs := newGame(t, 4)
			gs.Turn, gs.Active, gs.Phase, gs.Step = 12, tc.caster, "main", "precombat_main"
			for i := range gs.Seats {
				for j := 0; j < 10; j++ {
					gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Filler", Owner: i, Types: []string{"land"}})
				}
			}
			src := addPerm(gs, 0, tc.name, "legendary", "creature")
			src.Card.AST = ast
			src.Card.BasePower, src.Card.BaseToughness = 2, 2
			count := func() int {
				n := 0
				for _, ev := range gs.EventLog {
					if ev.Kind == "triggered_ability" && ev.Source == tc.name {
						n++
					}
				}
				return n
			}
			want := tc.want
			for i := 0; i < 3; i++ {
				opt := &gameengine.Card{Name: "Opt", Owner: tc.caster, Types: []string{"instant"}, TypeLine: "instant", AST: optAST, CMC: 1, ManaCostString: "{U}"}
				gs.Seats[tc.caster].Hand = append(gs.Seats[tc.caster].Hand, opt)
				gameengine.AddMana(gs, gs.Seats[tc.caster], "U", 1, "probe")
				if err := gameengine.CastSpell(gs, tc.caster, opt, nil); err != nil {
					t.Fatalf("cast %d: %v", i, err)
				}
				gameengine.DrainStack(gs)
				if got := count(); got != want[i] {
					t.Fatalf("after spell %d, %s triggered %d times; want %d", i+1, tc.name, got, want[i])
				}
			}
		})
	}
}

// Monologue Tax counted only the spells cast while it was on the
// battlefield (its own trigger resolutions), so an opponent's second spell
// made no Treasure when their first came before Monologue Tax entered.
func TestMonologueTaxR13_CountsSpellsCastBeforeItEntered(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(esperSentinelR13Rows))
	if err != nil {
		t.Fatal(err)
	}
	optAST, _ := corpus.Get("Opt")
	taxAST, _ := corpus.Get("Monologue Tax")
	gs := newGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 12, 2, "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 10; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &gameengine.Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
	}
	cast := func() {
		opt := &gameengine.Card{Name: "Opt", Owner: 2, Types: []string{"instant"}, TypeLine: "instant", AST: optAST, CMC: 1, ManaCostString: "{U}"}
		gs.Seats[2].Hand = append(gs.Seats[2].Hand, opt)
		gameengine.AddMana(gs, gs.Seats[2], "U", 1, "probe")
		if err := gameengine.CastSpell(gs, 2, opt, nil); err != nil {
			t.Fatalf("cast: %v", err)
		}
		gameengine.DrainStack(gs)
	}
	cast()
	tax := addPerm(gs, 0, "Monologue Tax", "enchantment")
	tax.Card.AST = taxAST
	cast()
	treasures := 0
	for _, p := range gs.Seats[0].Battlefield {
		if p.IsToken() && p.Card != nil && strings.Contains(strings.ToLower(p.Card.Name), "treasure") {
			treasures++
		}
	}
	if treasures != 1 {
		t.Fatalf("seat 0 has %d Treasures after S2's second spell this turn, want 1", treasures)
	}
}
