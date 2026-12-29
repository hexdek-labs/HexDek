package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Ability-word "instead" riders (instead_rider.go): when the word's
// condition holds at resolution the parsed replacement resolves in place of
// the spell body, and a pronoun target ("that creature") is the target
// announced for the body. Rows exported by the new exporter
// (scripts/extensions/ability_words.py), CastSpell, four seats; each card
// is checked with its condition off and on. Hellbent, delirium,
// threshold, morbid and landfall, through one shared part.
func TestInsteadRider_ConditionSwapsTheEffect(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(insteadRows))
	if err != nil {
		t.Fatal(err)
	}
	get := func(n string) *Card {
		ast, _ := corpus.Get(n)
		return &Card{Name: n, AST: ast}
	}
	filler := func(n int, types ...string) []*Card {
		var out []*Card
		for i := 0; i < n; i++ {
			out = append(out, &Card{Name: "Filler", Owner: 0, Types: types})
		}
		return out
	}
	countNamed := func(gs *GameState, sub string) int {
		n := 0
		for _, p := range gs.Seats[0].Battlefield {
			if strings.Contains(strings.ToLower(p.Card.DisplayName()), sub) {
				n++
			}
		}
		return n
	}
	for _, on := range []bool{false, true} {
		newGS := func() *GameState {
			gs := NewGameState(4, rand.New(rand.NewSource(109)), nil)
			gs.Active, gs.Turn, gs.Phase, gs.Step = 0, 6, "main", "precombat_main"
			for i := 0; i < 10; i++ {
				gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{Name: "Swamp", Owner: 0, Types: []string{"basic", "land", "swamp"}})
			}
			return gs
		}
		cast := func(gs *GameState, c *Card, cost string, colour string, cmc int, targets []Target) {
			c.Owner, c.ManaCostString, c.CMC = 0, cost, cmc
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
			AddMana(gs, gs.Seats[0], colour, cmc, "probe")
			if err := CastSpell(gs, 0, c, targets); err != nil {
				t.Fatalf("%s (condition %v): %v", c.Name, on, err)
			}
			DrainStack(gs)
			StateBasedActions(gs)
		}

		// Hellbent — Tragic Fall: -3/-3, or -13/-13 with no cards in hand.
		gs := newGS()
		wurm := &Permanent{Card: &Card{Name: "Big Wurm", Owner: 1, Types: []string{"creature", "wurm"}, BasePower: 6, BaseToughness: 6},
			Controller: 1, Owner: 1, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, wurm)
		if !on {
			gs.Seats[0].Hand = append(gs.Seats[0].Hand, &Card{Name: "Kept Card", Owner: 0, Types: []string{"sorcery"}})
		}
		tf := get("Tragic Fall")
		tf.Types = []string{"instant"}
		cast(gs, tf, "{1}{B}", "B", 2, []Target{{Kind: TargetKindPermanent, Permanent: wurm, Seat: 1}})
		dead := true
		for _, p := range gs.Seats[1].Battlefield {
			if p == wurm {
				dead = false
			}
		}
		if dead != on {
			t.Errorf("Tragic Fall, hellbent %v: the 6/6 died=%v, want %v", on, dead, on)
		}

		// Delirium — Might Beyond Reason: two counters, or three.
		gs = newGS()
		bear := &Permanent{Card: &Card{Name: "Bear", Owner: 0, Types: []string{"creature", "bear"}, BasePower: 2, BaseToughness: 2},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, bear)
		gs.Seats[0].Graveyard = append(filler(1, "instant"), filler(1, "land")...)
		if on {
			gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, append(filler(1, "creature"), filler(1, "artifact")...)...)
		}
		mbr := get("Might Beyond Reason")
		mbr.Types = []string{"instant"}
		cast(gs, mbr, "{3}{G}", "G", 4, []Target{{Kind: TargetKindPermanent, Permanent: bear, Seat: 0}})
		want := 2
		if on {
			want = 3
		}
		if got := bear.Counters["+1/+1"]; got != want {
			t.Errorf("Might Beyond Reason, delirium %v: %d counters, want %d", on, got, want)
		}

		// Threshold — Grizzly Fate: two Bears, or four.
		gs = newGS()
		if on {
			gs.Seats[0].Graveyard = filler(7, "sorcery")
		}
		gf := get("Grizzly Fate")
		gf.Types = []string{"sorcery"}
		cast(gs, gf, "{3}{G}{G}", "G", 5, nil)
		want = 2
		if on {
			want = 4
		}
		if got := countNamed(gs, "bear"); got != want {
			t.Errorf("Grizzly Fate, threshold %v: %d Bears, want %d", on, got, want)
		}

		// Morbid — Predator's Howl: one Wolf, or three.
		gs = newGS()
		if on {
			gs.TurnDeaths = 1
		}
		ph := get("Predator's Howl")
		ph.Types = []string{"instant"}
		cast(gs, ph, "{3}{G}", "G", 4, nil)
		want = 1
		if on {
			want = 3
		}
		if got := countNamed(gs, "wolf"); got != want {
			t.Errorf("Predator's Howl, morbid %v: %d Wolves, want %d", on, got, want)
		}

		// Landfall — Mysteries of the Deep: draw two, or three.
		gs = newGS()
		if on {
			gs.Seats[0].Turn.LandsEntered = 1
		}
		md := get("Mysteries of the Deep")
		md.Types = []string{"instant"}
		before := len(gs.Seats[0].Hand)
		cast(gs, md, "{4}{U}", "U", 5, nil)
		want = 2
		if on {
			want = 3
		}
		if got := len(gs.Seats[0].Hand) - before; got != want {
			t.Errorf("Mysteries of the Deep, landfall %v: drew %d, want %d", on, got, want)
		}
	}
}

const insteadRows = `{"name": "Tragic Fall", "oracle_text": "Target creature gets -3/-3 until end of turn.\nHellbent \u2014 That creature gets -13/-13 until end of turn instead if you have no cards in hand.", "type_line": "Instant", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Tragic Fall", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": -3, "toughness": -3, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "target creature gets -3/-3 until end of turn"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "hellbent", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["hellbent", "instead", {"__ast_type__": "Buff", "kind": "buff", "power": -13, "toughness": -13, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "hellbent - that creature gets -13/-13 until end of turn instead if you have no cards in hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Might Beyond Reason", "oracle_text": "Put two +1/+1 counters on target creature.\nDelirium \u2014 Put three +1/+1 counters on that creature instead if there are four or more card types among cards in your graveyard.", "type_line": "Instant", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Might Beyond Reason", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 2, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "put two +1/+1 counters on target creature"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "delirium", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["delirium", "instead", {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 3, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "that", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "delirium - put three +1/+1 counters on that creature instead if there are four or more card types among cards in your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grizzly Fate", "oracle_text": "Create two 2/2 green Bear creature tokens.\nThreshold \u2014 Create four 2/2 green Bear creature tokens instead if there are seven or more cards in your graveyard.\nFlashback {5}{G}{G} (You may cast this card from your graveyard for its flashback cost. Then exile it.)", "type_line": "Sorcery", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Grizzly Fate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [2, 2], "types": ["green", "bear"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create two 2/2 green bear creature tokens"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "threshold", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["threshold", "instead", {"__ast_type__": "CreateToken", "kind": "create_token", "count": 4, "pt": [2, 2], "types": ["bear"], "color": ["G"], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "threshold - create four 2/2 green bear creature tokens instead if there are seven or more cards in your graveyard"}, {"__ast_type__": "Keyword", "name": "flashback", "args": ["{5}{g}{g}"], "raw": "flashback {5}{g}{g}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Predator's Howl", "oracle_text": "Create a 2/2 green Wolf creature token.\nMorbid \u2014 Create three 2/2 green Wolf creature tokens instead if a creature died this turn.", "type_line": "Instant", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Predator's Howl", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": [2, 2], "types": ["green", "wolf"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "create a 2/2 green wolf creature token"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "morbid", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["morbid", "instead", {"__ast_type__": "CreateToken", "kind": "create_token", "count": 3, "pt": [2, 2], "types": ["green", "wolf"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}], "layer": null}, "raw": "morbid - create three 2/2 green wolf creature tokens instead if a creature died this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mysteries of the Deep", "oracle_text": "Draw two cards.\nLandfall \u2014 If you had a land enter the battlefield under your control this turn, draw three cards instead.", "type_line": "Instant", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Mysteries of the Deep", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw two cards"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "landfall", "args": []}, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "instead", {"__ast_type__": "Draw", "kind": "draw", "count": 3, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "landfall - if you had a land enter the battlefield under your control this turn, draw three cards instead"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hill Giant", "oracle_text": "", "type_line": "Creature \u2014 Giant", "mana_cost": "{3}{R}", "cmc": 4.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Hill Giant", "abilities": [], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
