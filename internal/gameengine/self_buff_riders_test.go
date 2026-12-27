package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1702 #976 / r19 g1802 #1927: Kor Spiritdancer ("gets +2/+2 for
// each Aura attached to it") dealt 2 combat damage wearing no Aura and only
// +2 wearing two. self_buff nodes keep the per-step P/T in args and the
// rider only in raw text, so every "for each ..." / "as long as ..." self
// buff applied flat and always on. Table over verbatim prod rows, 4 seats,
// source on seat 0: each card's bonus is checked with its rider unmet and
// met.
func TestSelfBuffRiders(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(selfBuffRiderRows))
	if err != nil {
		t.Fatal(err)
	}
	newPerm := func(gs *GameState, seat int, name string, types []string, colors ...string) *Permanent {
		c := &Card{Name: name, Owner: seat, Types: types, Colors: colors, BasePower: 1, BaseToughness: 1}
		if ast, ok := corpus.Get(name); ok {
			c.AST = ast
		}
		p := &Permanent{Card: c, Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(),
			Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
		RegisterContinuousEffectsForPermanent(gs, p)
		return p
	}
	cr := []string{"creature"}
	gyCard := func(gs *GameState, seat int, types ...string) {
		gs.Seats[seat].Graveyard = append(gs.Seats[seat].Graveyard, &Card{Name: "gy", Owner: seat, Types: types})
	}
	cases := []struct {
		name   string
		types  []string
		colors []string
		met    func(gs *GameState, src *Permanent)
		unmetP int
		unmetT int
		metP   int
		metT   int
	}{
		{"Kor Spiritdancer", []string{"creature", "kor", "wizard"}, []string{"W"}, func(gs *GameState, src *Permanent) {
			for i := 0; i < 2; i++ {
				a := newPerm(gs, 0, "Aqueous Form", []string{"enchantment", "aura"})
				a.AttachedTo = src
			}
		}, 0, 0, 4, 4},
		{"Knight of the Reliquary", cr, nil, func(gs *GameState, _ *Permanent) {
			gyCard(gs, 0, "land")
			gyCard(gs, 0, "land")
			gyCard(gs, 0, "land")
			gyCard(gs, 1, "land") // an opponent's graveyard does not count
		}, 0, 0, 3, 3},
		{"Unchained Berserker", cr, nil, func(_ *GameState, src *Permanent) { src.Flags["attacking"] = 1 }, 0, 0, 2, 0},
		{"Giant Tortoise", cr, nil, nil, 0, 3, 0, 3}, // untapped: met from the start
		{"Mire Kavu", cr, []string{"R"}, func(gs *GameState, _ *Permanent) {
			newPerm(gs, 0, "Swamp", []string{"land", "swamp"})
		}, 0, 0, 1, 1},
		{"Crabapple Cohort", cr, []string{"G"}, func(gs *GameState, _ *Permanent) {
			newPerm(gs, 0, "Llanowar Elves", cr, "G")
		}, 0, 0, 1, 1},
		{"Scourge of Geier Reach", cr, nil, func(gs *GameState, _ *Permanent) {
			newPerm(gs, 1, "Bear A", cr)
			newPerm(gs, 2, "Bear B", cr)
			newPerm(gs, 3, "Bear C", cr)
			newPerm(gs, 0, "Own Bear", cr) // your own creatures do not count
		}, 0, 0, 3, 3},
		{"Relentless Rats", cr, nil, func(gs *GameState, _ *Permanent) {
			newPerm(gs, 0, "Relentless Rats", cr)
			newPerm(gs, 2, "Relentless Rats", cr)
		}, 0, 0, 2, 2},
		{"Yavimaya Enchantress", cr, nil, func(gs *GameState, _ *Permanent) {
			newPerm(gs, 0, "Ench A", []string{"enchantment"})
			newPerm(gs, 3, "Ench B", []string{"enchantment"})
		}, 0, 0, 2, 2},
		{"Murasa Behemoth", cr, nil, func(gs *GameState, _ *Permanent) { gyCard(gs, 0, "land") }, 0, 0, 3, 3},
		{"Thresher Lizard", cr, nil, func(gs *GameState, _ *Permanent) { gs.Seats[0].Hand = gs.Seats[0].Hand[:1] }, 0, 0, 1, 2},
		{"Divinity of Pride", cr, nil, func(gs *GameState, _ *Permanent) { gs.Seats[0].Life = 25 }, 0, 0, 4, 4},
		{"Gearsmith Guardian", []string{"artifact", "creature"}, nil, func(gs *GameState, _ *Permanent) {
			newPerm(gs, 0, "Blue Bear", cr, "U")
		}, 0, 0, 2, 0},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(33)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 9, "main", "precombat_main"
		for s := range gs.Seats {
			gs.Seats[s].Life = 20
			for i := 0; i < 30; i++ {
				gs.Seats[s].Library = append(gs.Seats[s].Library, &Card{Name: "lib", Owner: s})
			}
			for i := 0; i < 4; i++ {
				gs.Seats[s].Hand = append(gs.Seats[s].Hand, &Card{Name: "hand", Owner: s})
			}
		}
		if tc.name == "Giant Tortoise" {
			src := newPerm(gs, 0, tc.name, tc.types, tc.colors...)
			if p, tt := gs.PowerOf(src)-1, gs.ToughnessOf(src)-1; p != 0 || tt != 3 {
				t.Errorf("Giant Tortoise untapped: got +%d/+%d, want +0/+3", p, tt)
			}
			src.Tapped = true
			gs.InvalidateCharacteristicsCache()
			if p, tt := gs.PowerOf(src)-1, gs.ToughnessOf(src)-1; p != 0 || tt != 0 {
				t.Errorf("Giant Tortoise tapped: got +%d/+%d, want +0/+0", p, tt)
			}
			continue
		}
		src := newPerm(gs, 0, tc.name, tc.types, tc.colors...)
		if p, tt := gs.PowerOf(src)-1, gs.ToughnessOf(src)-1; p != tc.unmetP || tt != tc.unmetT {
			t.Errorf("%s rider unmet: got +%d/+%d, want +%d/+%d", tc.name, p, tt, tc.unmetP, tc.unmetT)
		}
		tc.met(gs, src)
		gs.InvalidateCharacteristicsCache()
		if p, tt := gs.PowerOf(src)-1, gs.ToughnessOf(src)-1; p != tc.metP || tt != tc.metT {
			t.Errorf("%s rider met: got +%d/+%d, want +%d/+%d", tc.name, p, tt, tc.metP, tc.metT)
		}
	}
}

const selfBuffRiderRows = `{"name": "Crabapple Cohort", "oracle_text": "This creature gets +1/+1 as long as you control another green creature.", "type_line": "Creature — Treefolk Warrior", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Crabapple Cohort", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 1], "layer": null}, "raw": "this creature gets +1/+1 as long as you control another green creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Divinity of Pride", "oracle_text": "Flying, lifelink\nThis creature gets +4/+4 as long as you have 25 or more life.", "type_line": "Creature — Spirit Avatar", "mana_cost": "{W/B}{W/B}{W/B}{W/B}{W/B}", "cmc": 5.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Divinity of Pride", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [4, 4], "layer": null}, "raw": "this creature gets +4/+4 as long as you have 25 or more life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gearsmith Guardian", "oracle_text": "This creature gets +2/+0 as long as you control a blue creature.", "type_line": "Artifact Creature — Construct", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Gearsmith Guardian", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [2, 0], "layer": null}, "raw": "this creature gets +2/+0 as long as you control a blue creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Giant Tortoise", "oracle_text": "This creature gets +0/+3 as long as it's untapped.", "type_line": "Creature — Turtle", "mana_cost": "{1}{U}", "cmc": 2.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Giant Tortoise", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [0, 3], "layer": null}, "raw": "this creature gets +0/+3 as long as it's untapped"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Isleback Spawn", "oracle_text": "Shroud (This creature can't be the target of spells or abilities.)\nThis creature gets +4/+8 as long as a library has twenty or fewer cards in it.", "type_line": "Creature — Kraken", "mana_cost": "{5}{U}{U}", "cmc": 7.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Isleback Spawn", "abilities": [{"__ast_type__": "Keyword", "name": "shroud", "args": [], "raw": "shroud"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [4, 8], "layer": null}, "raw": "this creature gets +4/+8 as long as a library has twenty or fewer cards in it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Knight of the Reliquary", "oracle_text": "This creature gets +1/+1 for each land card in your graveyard.\n{T}, Sacrifice a Forest or Plains: Search your library for a land card, put it onto the battlefield, then shuffle.", "type_line": "Creature — Human Knight", "mana_cost": "{1}{G}{W}", "cmc": 3.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Knight of the Reliquary", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 1], "layer": null}, "raw": "this creature gets +1/+1 for each land card in your graveyard"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "forest", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "land_card", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": null, "raw": "{t}, sacrifice a forest or plains: search your library for a land card, put it onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kor Spiritdancer", "oracle_text": "This creature gets +2/+2 for each Aura attached to it.\nWhenever you cast an Aura spell, you may draw a card.", "type_line": "Creature — Kor Wizard", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Kor Spiritdancer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [2, 2], "layer": null}, "raw": "this creature gets +2/+2 for each aura attached to it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Optional_", "kind": "optional", "body": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast an aura spell, you may draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mire Kavu", "oracle_text": "This creature gets +1/+1 as long as you control a Swamp.", "type_line": "Creature — Kavu", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Mire Kavu", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 1], "layer": null}, "raw": "this creature gets +1/+1 as long as you control a swamp"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Murasa Behemoth", "oracle_text": "Trample\nThis creature gets +3/+3 as long as there is a land card in your graveyard.", "type_line": "Creature — Beast", "mana_cost": "{4}{G}{G}", "cmc": 6.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Murasa Behemoth", "abilities": [{"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [3, 3], "layer": null}, "raw": "this creature gets +3/+3 as long as there is a land card in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Relentless Rats", "oracle_text": "This creature gets +1/+1 for each other creature on the battlefield named Relentless Rats.\nA deck can have any number of cards named Relentless Rats.", "type_line": "Creature — Rat", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Relentless Rats", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 1], "layer": null}, "raw": "this creature gets +1/+1 for each other creature on the battlefield named ~"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "deck_any_number", "args": [], "layer": null}, "raw": "a deck can have any number of cards named ~"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Scourge of Geier Reach", "oracle_text": "This creature gets +1/+1 for each creature your opponents control.", "type_line": "Creature — Elemental", "mana_cost": "{3}{R}{R}", "cmc": 5.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Scourge of Geier Reach", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 1], "layer": null}, "raw": "this creature gets +1/+1 for each creature your opponents control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thresher Lizard", "oracle_text": "This creature gets +1/+2 as long as you have one or fewer cards in hand.", "type_line": "Creature — Lizard", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Thresher Lizard", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 2], "layer": null}, "raw": "this creature gets +1/+2 as long as you have one or fewer cards in hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Unchained Berserker", "oracle_text": "Protection from white (This creature can't be blocked, targeted, dealt damage, enchanted, or equipped by anything white.)\nThis creature gets +2/+0 as long as it's attacking.", "type_line": "Creature — Human Berserker", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Unchained Berserker", "abilities": [{"__ast_type__": "Keyword", "name": "protection", "args": [], "raw": "protection from white"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [2, 0], "layer": null}, "raw": "this creature gets +2/+0 as long as it's attacking"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Yavimaya Enchantress", "oracle_text": "This creature gets +1/+1 for each enchantment on the battlefield.", "type_line": "Creature — Human Druid", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Yavimaya Enchantress", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_buff", "args": [1, 1], "layer": null}, "raw": "this creature gets +1/+1 for each enchantment on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
