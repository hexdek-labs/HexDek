package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1907 fixed Phyrexian pips in activation costs; a spell's printed cost
// still counted each Phyrexian pip as a soft pip any mana could pay, so
// Birthing Pod's {G/P} was paid with red mana and no life. Each Phyrexian
// pip is paid with mana of its colour or 2 life (CR 107.4f). Verbatim prod
// rows, 4 seats, cast through CastSpell.
func TestPhyrexianSpellCost(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(phyrexianSpellRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		card     string
		cost     string
		cmc      int
		types    []string
		pool     map[string]int
		life     int
		wantOK   bool
		wantLife int
		wantLeft map[string]int
	}{
		// No green: {G/P} costs 2 life, {3} from the red.
		{"Birthing Pod", "{3}{G/P}", 4, []string{"artifact"}, map[string]int{"R": 4}, 40, true, 38, map[string]int{"R": 1}},
		// Green available: paid with it, no life.
		{"Birthing Pod", "{3}{G/P}", 4, []string{"artifact"}, map[string]int{"R": 3, "G": 1}, 40, true, 40, map[string]int{}},
		// One W: one pip with it, the other with 2 life.
		{"Norn's Annex", "{3}{W/P}{W/P}", 5, []string{"artifact"}, map[string]int{"W": 1, "B": 4}, 40, true, 38, map[string]int{"B": 1}},
		// No W and 4 life: 4 life can't be paid.
		{"Norn's Annex", "{3}{W/P}{W/P}", 5, []string{"artifact"}, map[string]int{"B": 5}, 4, false, 4, map[string]int{"B": 5}},
		// Hybrid Phyrexian {G/W/P}: either colour pays it.
		{"Ajani, Sleeper Agent", "{1}{G}{G/W/P}{W}", 4, []string{"legendary", "planeswalker"}, map[string]int{"G": 1, "W": 2, "R": 1}, 40, true, 40, map[string]int{}},
		// Colourless Phyrexian {C/P}: paid with {C}, never with coloured mana.
		{"Kozilek, Compleated", "{8}{C/P}{C/P}", 10, []string{"legendary", "creature"}, map[string]int{"C": 1, "U": 9}, 40, true, 38, map[string]int{"U": 1}},
		{"Gitaxian Probe", "{U/P}", 1, []string{"sorcery"}, map[string]int{"B": 1}, 40, true, 38, map[string]int{"B": 1}},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(7)), nil)
		gs.Active, gs.Turn, gs.Phase, gs.Step = 2, 9, "main", "precombat_main"
		seat := gs.Seats[2]
		seat.Life = tc.life
		for i := 0; i < 4; i++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Filler", Owner: i, Types: []string{"land"}})
		}
		ast, ok := corpus.Get(tc.card)
		if !ok {
			t.Fatalf("no row for %s", tc.card)
		}
		card := &Card{Name: tc.card, AST: ast, Owner: 2, Types: tc.types, ManaCostString: tc.cost, CMC: tc.cmc, BasePower: 12, BaseToughness: 12}
		seat.Hand = append(seat.Hand, card)
		for c, n := range tc.pool {
			AddMana(gs, seat, c, n, "probe")
		}
		err := CastSpell(gs, 2, card, nil)
		if (err == nil) != tc.wantOK {
			t.Errorf("%s %v: cast ok=%v (%v), want %v", tc.card, tc.pool, err == nil, err, tc.wantOK)
			continue
		}
		if seat.Life != tc.wantLife {
			t.Errorf("%s %v: life %d, want %d", tc.card, tc.pool, seat.Life, tc.wantLife)
		}
		p := EnsureTypedPool(seat)
		left := map[string]int{"W": p.W, "U": p.U, "B": p.B, "R": p.R, "G": p.G, "C": p.C}
		for c, n := range left {
			if n != tc.wantLeft[c] {
				t.Errorf("%s %v: %d %s left in the pool, want %d", tc.card, tc.pool, n, c, tc.wantLeft[c])
			}
		}
	}
}

const phyrexianSpellRows = `{"name": "Birthing Pod", "oracle_text": "({G/P} can be paid with either {G} or 2 life.)\n{1}{G/P}, {T}, Sacrifice a creature: Search your library for a creature card with mana value equal to 1 plus the sacrificed creature's mana value, put that card onto the battlefield, then shuffle. Activate only as a sorcery.", "type_line": "Artifact", "mana_cost": "{3}{G/P}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Birthing Pod", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{g/p}", "generic": 0, "color": ["G"], "is_x": false, "is_phyrexian": true, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": 1, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Tutor", "kind": "tutor", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "destination": "battlefield", "count": 1, "optional": false, "shuffle_after": true, "reveal": false, "rest": null}, "timing_restriction": "sorcery", "raw": "{1}{g/p}, {t}, sacrifice a creature: search your library for a creature card with mana value equal to 1 plus the sacrificed creature's mana value, put that card onto the battlefield, then shuffle"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Norn's Annex", "oracle_text": "({W/P} can be paid with either {W} or 2 life.)\nCreatures can't attack you or planeswalkers you control unless their controller pays {W/P} for each of those creatures.", "type_line": "Artifact", "mana_cost": "{3}{W/P}{W/P}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Norn's Annex", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures can't attack you or planeswalkers you control unless their controller pays {w/p} for each of those creatures"], "layer": null}, "raw": "creatures can't attack you or planeswalkers you control unless their controller pays {w/p} for each of those creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Ajani, Sleeper Agent", "oracle_text": "Compleated ({G/W/P} can be paid with {G}, {W}, or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)\n+1: Reveal the top card of your library. If it's a creature or planeswalker card, put it into your hand. Otherwise, you may put it on the bottom of your library.\n−3: Distribute three +1/+1 counters among up to three target creatures. They gain vigilance until end of turn.\n−6: You get an emblem with \"Whenever you cast a creature or planeswalker spell, target opponent gets two poison counters.\"", "type_line": "Legendary Planeswalker — Ajani", "mana_cost": "{1}{G}{G/W/P}{W}", "cmc": 4.0, "colors": ["G", "W"], "ast": {"__ast_type__": "CardAST", "name": "Ajani, Sleeper Agent", "abilities": [{"__ast_type__": "Keyword", "name": "compleated", "args": [], "raw": "compleated"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["+1"]}, "effect": {"__ast_type__": "Reveal", "kind": "reveal", "source": "library_top", "count": 1, "actor": "controller"}, "timing_restriction": null, "raw": "+1: reveal the top card of your library"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["if it's a creature or planeswalker card, put it into your hand. otherwise, you may put it on the bottom of your library"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if it's a creature or planeswalker card, put it into your hand. otherwise, you may put it on the bottom of your library"], "layer": null}, "raw": "if it's a creature or planeswalker card, put it into your hand. otherwise, you may put it on the bottom of your library"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−3"]}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "distribute", "count": 3, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "up to three target creatures", "quantifier": "any", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "−3: distribute three +1/+1 counters among up to three target creatures"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pronoun_grant_multi", "args": ["vigilance"], "layer": null}, "raw": "they gain vigilance until end of turn"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["−6"]}, "effect": {"__ast_type__": "Modification", "kind": "emblem_typed", "args": ["whenever you cast a creature or planeswalker spell, target opponent gets two poison counters."], "layer": null}, "timing_restriction": null, "raw": "−6: you get an emblem with \"whenever you cast a creature or planeswalker spell, target opponent gets two poison counters.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kozilek, Compleated", "oracle_text": "({C/P} can be paid with either {C} or 2 life.)\nWhen you cast this spell, each opponent gets two poison counters, then each opponent with more than two cards in hand discards cards equal to the difference.\nAnnihinfect (Whenever this creature attacks, defending player sacrifices a permanent for each poison counter they have.)", "type_line": "Legendary Creature — Phyrexian Eldrazi", "mana_cost": "{8}{C/P}{C/P}", "cmc": 10.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Kozilek, Compleated", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_spell", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["his spell, each opponent gets two poison counters, then each opponent with more than two cards in hand discards cards equal to the difference"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you cast this spell, each opponent gets two poison counters, then each opponent with more than two cards in hand discards cards equal to the difference"}, {"__ast_type__": "Keyword", "name": "annihinfect", "args": [], "raw": "annihinfect"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gitaxian Probe", "oracle_text": "({U/P} can be paid with either {U} or 2 life.)\nLook at target player's hand.\nDraw a card.", "type_line": "Sorcery", "mana_cost": "{U/P}", "cmc": 1.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Gitaxian Probe", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "player", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "hand", "count": 1}], "layer": null}, "raw": "look at target player's hand"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
