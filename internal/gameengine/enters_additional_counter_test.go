package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Each other Warrior creature you control enters with an additional
// +1/+1 counter on it" and the rest of the family: no engine path read
// these replacement effects, so the creature entered with no counter (lane
// 30 probe). 4 seats; verbatim prod rows; the source sits with seat 0.

type addCtrCase struct {
	name     string
	srcTypes []string
	chosen   string
	hit      []string // types of a creature that gets the counter
	miss     []string // types of one of yours that doesn't
}

var addCtrCases = []addCtrCase{
	{"Metallic Mimic", []string{"artifact", "creature", "shapeshifter"}, "elf", []string{"creature", "elf"}, []string{"creature", "goblin"}},
	{"Slinza, the Spiked Stampede", []string{"legendary", "creature", "beast"}, "", []string{"creature", "beast"}, []string{"creature", "goblin"}},
	{"Oona's Blackguard", []string{"creature", "faerie", "rogue"}, "", []string{"creature", "rogue"}, []string{"creature", "goblin"}},
	{"Bramblewood Paragon", []string{"creature", "elf", "warrior"}, "", []string{"creature", "warrior"}, []string{"creature", "goblin"}},
	{"Sage of Fables", []string{"creature", "merfolk", "wizard"}, "", []string{"creature", "wizard"}, []string{"creature", "goblin"}},
	{"Dragonstorm Globe", []string{"artifact"}, "", []string{"creature", "dragon"}, []string{"creature", "goblin"}},
	{"Grumgully, the Generous", []string{"legendary", "creature", "goblin", "shaman"}, "", []string{"creature", "goblin"}, []string{"creature", "human"}},
	{"Tromell, Seymour's Butler", []string{"legendary", "creature", "human", "advisor"}, "", []string{"creature", "goblin"}, []string{"token", "creature", "goblin"}},
	{"Renata, Called to the Hunt", []string{"legendary", "enchantment", "creature", "demigod"}, "", []string{"creature", "goblin"}, []string{"artifact"}},
}

func addCtrGame(t *testing.T, tc addCtrCase) *GameState {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(entersAdditionalCounterRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := c.Get(tc.name)
	if ast == nil {
		t.Fatalf("no AST for %s", tc.name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(13)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	src := addBattlefieldWithAST(gs, 0, tc.name, 2, 2, ast, tc.srcTypes...)
	src.ChosenCreatureType = tc.chosen
	return gs
}

// addCtrCast casts a vanilla 2/2 with the given types for seat and returns
// its permanent.
func addCtrCast(t *testing.T, gs *GameState, seat int, types []string) *Permanent {
	t.Helper()
	gs.Active = seat
	card := &Card{Name: "Entering Thing", Owner: seat, Types: append([]string{}, types...), BasePower: 2, BaseToughness: 2, CMC: 2}
	gs.Seats[seat].Hand = append(gs.Seats[seat].Hand, card)
	AddMana(gs, gs.Seats[seat], "any", 2, "test")
	if err := CastSpell(gs, seat, card, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == card {
			return p
		}
	}
	t.Fatalf("the cast creature is not on the battlefield")
	return nil
}

func TestEntersAdditionalCounter_Family(t *testing.T) {
	for _, tc := range addCtrCases {
		t.Run(tc.name, func(t *testing.T) {
			gs := addCtrGame(t, tc)
			if p := addCtrCast(t, gs, 0, tc.hit); p.Counters["+1/+1"] != 1 {
				t.Errorf("%s: a matching creature entered with %d +1/+1 counters, want 1", tc.name, p.Counters["+1/+1"])
			}
			var miss *Permanent
			if tc.miss[0] == "token" {
				miss = CreateCreatureToken(gs, 0, "Goblin Token", []string{"creature", "goblin"}, 1, 1)
			} else {
				miss = addCtrCast(t, gs, 0, tc.miss)
			}
			if n := miss.Counters["+1/+1"]; n != 0 {
				t.Errorf("%s: a non-matching permanent entered with %d +1/+1 counters, want 0", tc.name, n)
			}
			if p := addCtrCast(t, gs, 2, tc.hit); p.Counters["+1/+1"] != 0 {
				t.Errorf("%s: an opponent's creature got the counter", tc.name)
			}
		})
	}
}

// The non-cast entry path (put onto the battlefield, blink, reanimate)
// gets the counter too.
func TestEntersAdditionalCounter_PutOntoTheBattlefield(t *testing.T) {
	gs := addCtrGame(t, addCtrCases[3]) // Bramblewood Paragon
	p := addBattlefield(gs, 0, "Reanimated Warrior", 2, 2, "creature", "warrior")
	FirePermanentETBTriggers(gs, p)
	if p.Counters["+1/+1"] != 1 {
		t.Errorf("a Warrior put onto the battlefield got %d counters, want 1", p.Counters["+1/+1"])
	}
}

// Two sources stack: Bramblewood Paragon and Renata each add one.
func TestEntersAdditionalCounter_TwoSourcesStack(t *testing.T) {
	gs := addCtrGame(t, addCtrCases[3])
	c, _ := astload.LoadReader(strings.NewReader(strings.TrimSpace(entersAdditionalCounterRows)))
	renata, _ := c.Get("Renata, Called to the Hunt")
	addBattlefieldWithAST(gs, 0, "Renata, Called to the Hunt", 0, 4, renata, "legendary", "enchantment", "creature", "demigod")
	if p := addCtrCast(t, gs, 0, []string{"creature", "warrior"}); p.Counters["+1/+1"] != 2 {
		t.Errorf("Warrior with Paragon + Renata got %d counters, want 2", p.Counters["+1/+1"])
	}
}

const entersAdditionalCounterRows = `
{"name": "Metallic Mimic", "oracle_text": "As this creature enters, choose a creature type.\nThis creature is the chosen type in addition to its other types.\nEach other creature you control of the chosen type enters with an additional +1/+1 counter on it.", "type_line": "Artifact Creature — Shapeshifter", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Metallic Mimic", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chosen_type_added", "args": [], "layer": "4"}, "raw": "this creature is the chosen type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "each_other_qualified_rider", "args": [], "layer": null}, "raw": "each other creature you control of the chosen type enters with an additional +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Slinza, the Spiked Stampede", "oracle_text": "Beast spells you cast cost {2} less to cast.\nEach other Beast creature you control enters with an additional +1/+1 counter on it.\nWhenever Slinza or another creature with power 4 or greater enters, you may pay {1}{R/G}. When you do, Slinza fights target creature you don't control.", "type_line": "Legendary Creature — Beast", "mana_cost": "{4}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Slinza, the Spiked Stampede", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["beast", "{2}"], "layer": null}, "raw": "beast spells you cast cost {2} less to cast"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["beast creature"], "layer": null}, "raw": "each other beast creature you control enters with an additional +1/+1 counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "self_and", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["another creature with power 4 or greater enters, you may pay {1}{r/g}"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ or another creature with power 4 or greater enters, you may pay {1}{r/g}"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "when_you_do", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["~ fights target creature you don't control"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you do, ~ fights target creature you don't control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Oona's Blackguard", "oracle_text": "Flying\nEach other Rogue creature you control enters with an additional +1/+1 counter on it.\nWhenever a creature you control with a +1/+1 counter on it deals combat damage to a player, that player discards a card.", "type_line": "Creature — Faerie Rogue", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Oona's Blackguard", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["rogue creature"], "layer": null}, "raw": "each other rogue creature you control enters with an additional +1/+1 counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage_player", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Discard", "kind": "discard", "count": 1, "target": {"__ast_type__": "Filter", "base": "that_player", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "chosen_by": "discarder"}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control with a +1/+1 counter on it deals combat damage to a player, that player discards a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bramblewood Paragon", "oracle_text": "Each other Warrior creature you control enters with an additional +1/+1 counter on it.\nEach creature you control with a +1/+1 counter on it has trample.", "type_line": "Creature — Elf Warrior", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Bramblewood Paragon", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["warrior creature"], "layer": null}, "raw": "each other warrior creature you control enters with an additional +1/+1 counter on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_by_counter_presence", "args": ["+1/+1", "trample"], "layer": null}, "raw": "each creature you control with a +1/+1 counter on it has trample"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sage of Fables", "oracle_text": "Each other Wizard creature you control enters with an additional +1/+1 counter on it.\n{2}, Remove a +1/+1 counter from a creature you control: Draw a card.", "type_line": "Creature — Merfolk Wizard", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Sage of Fables", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["wizard creature"], "layer": null}, "raw": "each other wizard creature you control enters with an additional +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{2}", "generic": 2, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["remove a +1/+1 counter from a creature you control"]}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "timing_restriction": null, "raw": "{2}, remove a +1/+1 counter from a creature you control: draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Dragonstorm Globe", "oracle_text": "Each Dragon you control enters with an additional +1/+1 counter on it.\n{T}: Add one mana of any color.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Dragonstorm Globe", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["dragon"], "layer": null}, "raw": "each dragon you control enters with an additional +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grumgully, the Generous", "oracle_text": "Each other non-Human creature you control enters with an additional +1/+1 counter on it.", "type_line": "Legendary Creature — Goblin Shaman", "mana_cost": "{1}{R}{G}", "cmc": 3.0, "colors": ["G", "R"], "ast": {"__ast_type__": "CardAST", "name": "Grumgully, the Generous", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["non-human creature"], "layer": null}, "raw": "each other non-human creature you control enters with an additional +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tromell, Seymour's Butler", "oracle_text": "Each other nontoken creature you control enters with an additional +1/+1 counter on it.\n{1}, {T}: Proliferate X times, where X is the number of nontoken creatures you control that entered this turn. (To proliferate, choose any number of permanents and/or players, then give each another counter of each kind already there.)", "type_line": "Legendary Creature — Elf Advisor", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Tromell, Seymour's Butler", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "enters_additional_counter", "args": ["nontoken creature"], "layer": null}, "raw": "each other nontoken creature you control enters with an additional +1/+1 counter on it"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{1}", "generic": 1, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["proliferate x times, where x is the number of nontoken creatures you control that entered this turn"], "layer": null}, "timing_restriction": null, "raw": "{1}, {t}: proliferate x times, where x is the number of nontoken creatures you control that entered this turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Renata, Called to the Hunt", "oracle_text": "Renata's power is equal to your devotion to green. (Each {G} in the mana costs of permanents you control counts toward your devotion to green.)\nEach other creature you control enters with an additional +1/+1 counter on it.", "type_line": "Legendary Enchantment Creature — Demigod", "mana_cost": "{2}{G}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Renata, Called to the Hunt", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "self_calculated_pt", "args": ["~'s power is equal to your devotion to green"], "layer": null}, "raw": "~'s power is equal to your devotion to green"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["each other creature you control enters with an additional +1/+1 counter on it"], "layer": null}, "raw": "each other creature you control enters with an additional +1/+1 counter on it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`
