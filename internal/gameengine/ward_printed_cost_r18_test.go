package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r18 g1702 (ward_printed_cost.go): Chaos Warp targeted Sunset
// Saboteur (Ward—Discard a card); the log said ward_paid and nobody
// discarded. The ward check read only Flags-stamped costs, so every other
// warded permanent charged {1} whatever its printed ward said. Table over
// verbatim prod rows, one per cost shape; 4 seats, caster seat 0, warded
// permanent on seat 2.
func TestWardPrintedCostR18(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(wardPrintedR18Rows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		check func(t *testing.T, gs *GameState, item *StackItem, poolBefore, lifeBefore, handBefore, bfBefore int)
	}{
		{"Cactusfolk Sureshot", func(t *testing.T, gs *GameState, item *StackItem, pool, _, _, _ int) { // Ward {2}
			if item.Countered || gs.Seats[0].ManaPool != pool-2 {
				t.Fatalf("Ward {2}: countered=%v, pool %d -> %d (want -2)", item.Countered, pool, gs.Seats[0].ManaPool)
			}
		}},
		{"Koma, World-Eater", func(t *testing.T, gs *GameState, item *StackItem, pool, _, _, _ int) { // Ward {4}
			if item.Countered || gs.Seats[0].ManaPool != pool-4 {
				t.Fatalf("Ward {4}: countered=%v, pool %d -> %d (want -4)", item.Countered, pool, gs.Seats[0].ManaPool)
			}
		}},
		{"Sedgemoor Witch", func(t *testing.T, gs *GameState, item *StackItem, pool, life, _, _ int) { // Ward—Pay 3 life
			if item.Countered || gs.Seats[0].Life != life-3 || gs.Seats[0].ManaPool != pool {
				t.Fatalf("Ward—Pay 3 life: countered=%v, life %d -> %d, pool %d -> %d", item.Countered, life, gs.Seats[0].Life, pool, gs.Seats[0].ManaPool)
			}
		}},
		{"Sunset Saboteur", func(t *testing.T, gs *GameState, item *StackItem, pool, _, hand, _ int) { // Ward—Discard a card
			if item.Countered || len(gs.Seats[0].Hand) != hand-1 || gs.Seats[0].ManaPool != pool {
				t.Fatalf("Ward—Discard a card: countered=%v, hand %d -> %d, pool %d -> %d", item.Countered, hand, len(gs.Seats[0].Hand), pool, gs.Seats[0].ManaPool)
			}
		}},
		{"Vein Ripper", func(t *testing.T, gs *GameState, item *StackItem, pool, _, _, bf int) { // Ward—Sacrifice a creature
			if item.Countered || len(gs.Seats[0].Battlefield) != bf-1 || gs.Seats[0].ManaPool != pool {
				t.Fatalf("Ward—Sacrifice a creature: countered=%v, battlefield %d -> %d, pool %d -> %d", item.Countered, bf, len(gs.Seats[0].Battlefield), pool, gs.Seats[0].ManaPool)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gs := NewGameState(4, rand.New(rand.NewSource(18)), nil)
			for _, s := range gs.Seats {
				s.Life = 40
			}
			ast, ok := corpus.Get(tc.name)
			if !ok {
				t.Fatalf("no row %q", tc.name)
			}
			warded := &Permanent{Card: &Card{Name: tc.name, AST: ast, Owner: 2, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
				Controller: 2, Owner: 2, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[2].Battlefield = append(gs.Seats[2].Battlefield, warded)
			caster := gs.Seats[0]
			caster.Hand = []*Card{{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, CMC: 2}}
			bear := &Permanent{Card: &Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}, BasePower: 2, BaseToughness: 2},
				Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			caster.Battlefield = append(caster.Battlefield, bear)
			AddMana(gs, caster, "C", 6, "probe")
			item := &StackItem{Kind: "spell", Controller: 0,
				Card:    &Card{Name: "Murder", Owner: 0, Types: []string{"instant"}},
				Targets: []Target{{Kind: TargetKindPermanent, Permanent: warded}}}
			pool, life, hand, bf := caster.ManaPool, caster.Life, len(caster.Hand), len(caster.Battlefield)
			CheckWardOnTargeting(gs, item)
			tc.check(t, gs, item, pool, life, hand, bf)
		})
	}
}

// parseWardCostText reads every cost shape it claims and leaves the rest.
func TestWardPrintedCostR18_Parse(t *testing.T) {
	for text, want := range map[string]WardCost{
		"{2}":                  {Type: WardCostMana, Amount: 2},
		"{3}":                  {Type: WardCostMana, Amount: 3},
		"pay 2 life":           {Type: WardCostLife, Amount: 2},
		"discard a card":       {Type: WardCostDiscard, Amount: 1, Filter: wardFilterAnyCard},
		"sacrifice a creature": {Type: WardCostSacrifice, Amount: 1, Filter: "creature"},
	} {
		if got, ok := parseWardCostText(text); !ok || got != want {
			t.Errorf("%q: got %+v ok=%v, want %+v", text, got, ok, want)
		}
	}
	for _, text := range []string{"{2}, pay 2 life", "collect evidence 4", "sacrifice two permanents", "discard a card at random", "waterbend {4}"} {
		if _, ok := parseWardCostText(text); ok {
			t.Errorf("%q should not parse", text)
		}
	}
}

const wardPrintedR18Rows = `{"name": "Cactusfolk Sureshot", "oracle_text": "Reach\nWard {2} (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)\nAt the beginning of combat on your turn, other creatures you control with power 4 or greater gain trample and haste until end of turn.", "type_line": "Creature — Plant Mercenary", "mana_cost": "{2}{R}{G}", "cmc": 4.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Cactusfolk Sureshot", "abilities": [{"__ast_type__": "Keyword", "name": "reach", "args": [], "raw": "reach"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["{2}"], "raw": "ward {2}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "combat_start_yours", "controller": null, "condition": null}, "effect": {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "trample and haste", "target": {"__ast_type__": "Filter", "base": "other", "quantifier": "one", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of combat on your turn, other creatures you control with power 4 or greater gain trample and haste until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Koma, World-Eater", "oracle_text": "This spell can't be countered.\nTrample, ward {4}\nWhenever Koma deals combat damage to a player, create four 3/3 blue Serpent creature tokens named Koma's Coil.", "type_line": "Legendary Creature — Serpent", "mana_cost": "{3}{G}{G}{U}{U}", "cmc": 7.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Koma, World-Eater", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["uncounterable"], "layer": null}, "raw": "this spell can't be countered"}, {"__ast_type__": "Keyword", "name": "trample", "args": [], "raw": "trample"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["{4}"], "raw": "ward {4}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create four 3/3 blue serpent creature tokens named ~'s coil"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ deals combat damage to a player, create four 3/3 blue serpent creature tokens named ~'s coil"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sedgemoor Witch", "oracle_text": "Menace\nWard—Pay 3 life. (Whenever this creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays 3 life.)\nMagecraft — Whenever you cast or copy an instant or sorcery spell, create a 1/1 black and green Pest creature token with \"When this token dies, you gain 1 life.\"", "type_line": "Creature — Human Warlock", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sedgemoor Witch", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["pay 3 life"], "raw": "ward-pay 3 life"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["magecraft", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["or copy an instant or sorcery spell, create a 1/1 black and green pest creature token with \"when this token dies, you gain 1 life.\""], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast or copy an instant or sorcery spell, create a 1/1 black and green pest creature token with \"when this token dies, you gain 1 life.\""}], "layer": null}, "raw": "magecraft - whenever you cast or copy an instant or sorcery spell, create a 1/1 black and green pest creature token with \"when this token dies, you gain 1 life.\""}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sunset Saboteur", "oracle_text": "Menace\nWard—Discard a card.\nWhenever this creature attacks, put a +1/+1 counter on target creature an opponent controls.", "type_line": "Creature — Human Rogue", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sunset Saboteur", "abilities": [{"__ast_type__": "Keyword", "name": "menace", "args": [], "raw": "menace"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["discard a card"], "raw": "ward-discard a card"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": true, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature attacks, put a +1/+1 counter on target creature an opponent controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vein Ripper", "oracle_text": "Flying\nWard—Sacrifice a creature.\nWhenever a creature dies, target opponent loses 2 life and you gain 2 life.", "type_line": "Creature — Vampire Assassin", "mana_cost": "{3}{B}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Vein Ripper", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "ward", "args": ["sacrifice a creature"], "raw": "ward-sacrifice a creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_dies", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "LoseLife", "kind": "lose_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "opponent", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "GainLife", "kind": "gain_life", "amount": 2, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature dies, target opponent loses 2 life and you gain 2 life"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
