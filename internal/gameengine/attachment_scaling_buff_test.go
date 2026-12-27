package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r21 g2002 #425/#640/#898/#1171: Lyse Hext wearing Thran Power Suit
// ("Equipped creature gets +1/+1 for each Aura and Equipment attached to
// it"), Buster Sword and Swiftfoot Boots dealt 3-4 less than due every
// combat. Scaling attachment buffs exported as a one-shot typed Buff or as
// pt_scale_by_counters, and neither registered: Cranial Plating,
// Lashwrithe, Banshee's Blade, Pennon Blade ... gave nothing. Verbatim prod
// rows, 4 seats; opponents' permanents must not count toward "you control".
func TestAttachmentScalingBuffs(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(attachmentScalingRows))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		types      []string
		counters   map[string]int
		pow, tough int // bonus to the 2/2 bearer
		kws        []string
	}{
		// attached: the Power Suit itself + one Aura.
		{"Thran Power Suit", []string{"artifact", "equipment"}, nil, 2, 2, nil},
		// your artifacts: 2 + the Plating itself.
		{"Cranial Plating", []string{"artifact", "equipment"}, nil, 3, 0, nil},
		{"Lashwrithe", []string{"artifact", "equipment"}, nil, 2, 2, nil}, // 2 Swamps
		{"Banshee's Blade", []string{"artifact", "equipment"}, map[string]int{"charge": 3}, 3, 3, nil},
		{"Glaive of the Guildpact", []string{"artifact", "equipment"}, nil, 1, 0, []string{"vigilance", "menace"}},
		{"Pennon Blade", []string{"artifact", "equipment"}, nil, 2, 2, nil}, // bearer + 1 other creature
		{"Glyph Elemental", []string{"enchantment", "aura"}, map[string]int{"+1/+1": 2}, 2, 2, nil},
	}
	for _, tc := range cases {
		gs := NewGameState(4, rand.New(rand.NewSource(21)), nil)
		mk := func(seat int, n string, types ...string) *Permanent {
			p := &Permanent{Card: &Card{Name: n, Owner: seat, Types: types, BasePower: 2, BaseToughness: 2},
				Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
			gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
			return p
		}
		bearer := mk(0, "Lyse Hext", "legendary", "creature")
		mk(0, "Other Creature", "creature")
		mk(0, "Mox", "artifact")
		mk(0, "Signet", "artifact")
		mk(0, "Swamp", "land", "swamp")
		mk(0, "Swamp", "land", "swamp")
		mk(0, "Gate", "land", "gate")
		aura := mk(0, "Aqueous Form", "enchantment", "aura")
		aura.AttachedTo = bearer
		for s := 1; s < 4; s++ { // opponents' stuff never counts
			mk(s, "Opp Artifact", "artifact")
			mk(s, "Opp Swamp", "land", "swamp")
			mk(s, "Opp Creature", "creature")
		}
		ast, _ := corpus.Get(tc.name)
		att := &Permanent{Card: &Card{Name: tc.name, AST: ast, Owner: 0, Types: tc.types},
			Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
		for k, v := range tc.counters {
			att.Counters[k] = v
		}
		att.AttachedTo = bearer
		gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, att)
		RegisterContinuousEffectsForPermanent(gs, att)
		gs.InvalidateCharacteristicsCache()
		if p, tt := gs.PowerOf(bearer)-2, gs.ToughnessOf(bearer)-2; p != tc.pow || tt != tc.tough {
			t.Errorf("%s: bearer gets +%d/+%d, want +%d/+%d", tc.name, p, tt, tc.pow, tc.tough)
		}
		for _, kw := range tc.kws {
			if !gs.HasKeywordOf(bearer, kw) {
				t.Errorf("%s: bearer lacks %s", tc.name, kw)
			}
		}
	}

	// Necrosquito: "This creature gets +1/+1 for each oil counter on it".
	gs := NewGameState(4, rand.New(rand.NewSource(21)), nil)
	ast, _ := corpus.Get("Necrosquito")
	sq := &Permanent{Card: &Card{Name: "Necrosquito", AST: ast, Owner: 0, Types: []string{"artifact", "creature"}, BasePower: 1, BaseToughness: 1},
		Controller: 0, Owner: 0, Timestamp: gs.NextTimestamp(), Counters: map[string]int{"oil": 3}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, sq)
	RegisterContinuousEffectsForPermanent(gs, sq)
	if p, tt := gs.PowerOf(sq), gs.ToughnessOf(sq); p != 4 || tt != 4 {
		t.Errorf("Necrosquito with 3 oil counters is %d/%d, want 4/4", p, tt)
	}
}

const attachmentScalingRows = `{"name": "Lashwrithe", "oracle_text": "Living weapon (When this Equipment enters, create a 0/0 black Phyrexian Germ creature token, then attach this to it.)\nEquipped creature gets +1/+1 for each Swamp you control.\nEquip {B/P}{B/P} ({B/P} can be paid with either {B} or 2 life.)", "type_line": "Artifact — Equipment", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Lashwrithe", "abilities": [{"__ast_type__": "Keyword", "name": "living weapon", "args": [], "raw": "living weapon"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "equipped creature gets +1/+1 for each swamp you control"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{b/p}{b/p}"], "raw": "equip {b/p}{b/p}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glaive of the Guildpact", "oracle_text": "Equipped creature gets +1/+0 for each Gate you control and has vigilance and menace. (A creature with menace can't be blocked except by two or more creatures.)\nEquip {3} ({3}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Glaive of the Guildpact", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}, {"__ast_type__": "GrantAbility", "kind": "grant_ability", "ability_name": "vigilance and menace", "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}]}], "layer": null}, "raw": "equipped creature gets +1/+0 for each gate you control and has vigilance and menace"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{3}"], "raw": "equip {3}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Glyph Elemental", "oracle_text": "Bestow {1}{W} (If you cast this card for its bestow cost, it's an Aura spell with enchant creature. It becomes a creature again if it's not attached.)\nLandfall — Whenever a land you control enters, put a +1/+1 counter on this permanent.\nEnchanted creature gets +1/+1 for each +1/+1 counter on this Aura.", "type_line": "Enchantment Creature — Elemental", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Glyph Elemental", "abilities": [{"__ast_type__": "Keyword", "name": "bestow", "args": ["{1}{w}"], "raw": "bestow {1}{w}"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["landfall", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tribe_you_control_etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "+1/+1", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a land you control enters, put a +1/+1 counter on this permanent"}], "layer": null}, "raw": "landfall - whenever a land you control enters, put a +1/+1 counter on this permanent"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pt_scale_by_counters", "args": [1, 1, "+1/+1", "this aura"], "layer": null}, "raw": "enchanted creature gets +1/+1 for each +1/+1 counter on this aura"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thran Power Suit", "oracle_text": "Equipped creature gets +1/+1 for each Aura and Equipment attached to it and has ward {2}. (Whenever equipped creature becomes the target of a spell or ability an opponent controls, counter it unless that player pays {2}.)\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Thran Power Suit", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "equipped creature gets +1/+1 for each aura and equipment attached to it and has ward {2}"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necrosquito", "oracle_text": "Flying\nThis creature enters with two oil counters on it.\nThis creature gets +1/+1 for each oil counter on it.\nWhenever another creature or artifact you control is put into a graveyard from the battlefield, put an oil counter on this creature.", "type_line": "Creature — Phyrexian Insect", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necrosquito", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "etb_with_counters", "args": [2, "oil"], "layer": null}, "raw": "this creature enters with two oil counters on it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pt_scale_by_counters", "args": [1, 1, "oil", "it"], "layer": null}, "raw": "this creature gets +1/+1 for each oil counter on it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "another_creature_or_artifact_event", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "oil", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever another creature or artifact you control is put into a graveyard from the battlefield, put an oil counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cranial Plating", "oracle_text": "Equipped creature gets +1/+0 for each artifact you control.\n{B}{B}: Attach this Equipment to target creature you control.\nEquip {1}", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Cranial Plating", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 0, "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "equipped creature gets +1/+0 for each artifact you control"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{b}", "generic": 0, "color": ["B"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": false, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "attach", "args": ["creature you control"], "layer": null}, "timing_restriction": null, "raw": "{b}{b}: attach this equipment to target creature you control"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{1}"], "raw": "equip {1}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Banshee's Blade", "oracle_text": "Equipped creature gets +1/+1 for each charge counter on this Equipment.\nWhenever equipped creature deals combat damage, put a charge counter on this Equipment.\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Banshee's Blade", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pt_scale_by_counters", "args": [1, 1, "charge", "this equipment"], "layer": null}, "raw": "equipped creature gets +1/+1 for each charge counter on this equipment"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "combat_damage", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "charge", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever equipped creature deals combat damage, put a charge counter on this equipment"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{2}"], "raw": "equip {2}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pennon Blade", "oracle_text": "Equipped creature gets +1/+1 for each creature you control.\nEquip {4} ({4}: Attach to target creature you control. Equip only as a sorcery.)", "type_line": "Artifact — Equipment", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Pennon Blade", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Buff", "kind": "buff", "power": 1, "toughness": 1, "target": {"__ast_type__": "Filter", "base": "equipped", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "duration": "until_end_of_turn"}], "layer": null}, "raw": "equipped creature gets +1/+1 for each creature you control"}, {"__ast_type__": "Keyword", "name": "equip", "args": ["{4}"], "raw": "equip {4}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`
