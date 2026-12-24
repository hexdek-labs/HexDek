package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1220 — anthems with a "for each ..." or "as long as ..." rider. The rows
// are the prod AST export (data/rules/ast_dataset.jsonl on .206, 2026-12)
// verbatim: layer null, args carry only the per-step P/T and scope, the
// rider lives in raw. Each case checks the anthem is off (or scaled to 0)
// while the rider is unmet and applies at the right size once it is met.
const riderAnthemRows = `
{"name": "Nadaar, Selfless Paladin", "oracle_text": "Vigilance\nWhenever Nadaar enters or attacks, venture into the dungeon. (Enter the first room or advance to the next room.)\nOther creatures you control get +1/+1 as long as you've completed a dungeon.", "type_line": "Legendary Creature — Dragon Knight", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Nadaar, Selfless Paladin", "abilities": [{"__ast_type__": "Keyword", "name": "vigilance", "args": [], "raw": "vigilance"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "venture_dungeon_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever ~ enters or attacks, venture into the dungeon"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1, "other"], "layer": null}, "raw": "other creatures you control get +1/+1 as long as you've completed a dungeon"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Call for Unity", "oracle_text": "Revolt — At the beginning of your end step, if a permanent left the battlefield under your control this turn, put a unity counter on this enchantment.\nCreatures you control get +1/+1 for each unity counter on this enchantment.", "type_line": "Enchantment", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Call for Unity", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["revolt", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["a permanent left the battlefield under your control this turn"]}, "body": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "unity", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if a permanent left the battlefield under your control this turn, put a unity counter on this enchantment"}], "layer": null}, "raw": "revolt - at the beginning of your end step, if a permanent left the battlefield under your control this turn, put a unity counter on this enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 for each unity counter on this enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Angelic Voices", "oracle_text": "Creatures you control get +1/+1 as long as you control no nonartifact, nonwhite creatures.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Angelic Voices", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 as long as you control no nonartifact, nonwhite creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Rikala, Homarid King", "oracle_text": "At the beginning of your upkeep, put a tide counter on Rikala. Then if there are four or more tide counters on Rikala, remove them.\nCreatures you control get +1/+0 for each tide counter on Rikala.\nWhenever you tap an Island for mana, if there are three or more tide counters on Rikala, add an additional {U}.", "type_line": "Legendary Creature — Lobster Noble", "mana_cost": "{1}{G}{U}", "cmc": 3.0, "colors": ["G", "U"], "ast": {"__ast_type__": "CardAST", "name": "Rikala, Homarid King", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "tide", "target": {"__ast_type__": "Filter", "base": "thing", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are four or more tide counters on ~"]}, "body": {"__ast_type__": "Modification", "kind": "remove_effect", "args": ["remove them"], "layer": null}, "else_body": null}]}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, put a tide counter on ~. then if there are four or more tide counters on ~, remove them"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 0], "layer": null}, "raw": "creatures you control get +1/+0 for each tide counter on ~"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "tap_for_mana", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Conditional", "kind": "conditional", "condition": {"__ast_type__": "Condition", "kind": "if", "args": ["there are three or more tide counters on ~"]}, "body": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{U}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "else_body": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you tap an island for mana, if there are three or more tide counters on ~, add an additional {u}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Heavenly Blademaster", "oracle_text": "Flying, double strike\nWhen this creature enters, you may attach any number of Auras and Equipment you control to it.\nOther creatures you control get +1/+1 for each Aura and Equipment attached to this creature.", "type_line": "Creature — Angel", "mana_cost": "{5}{W}", "cmc": 6.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Heavenly Blademaster", "abilities": [{"__ast_type__": "Keyword", "name": "flying", "args": [], "raw": "flying"}, {"__ast_type__": "Keyword", "name": "double strike", "args": [], "raw": "double strike"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "optional_effect", "args": ["you may attach any number of auras and equipment you control to it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may attach any number of auras and equipment you control to it"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1, "other"], "layer": null}, "raw": "other creatures you control get +1/+1 for each aura and equipment attached to this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Boon of the Spirit Realm", "oracle_text": "Constellation — Whenever this enchantment or another enchantment you control enters, put a blessing counter on this enchantment.\nCreatures you control get +1/+1 for each blessing counter on this enchantment.", "type_line": "Enchantment", "mana_cost": "{3}{W}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Boon of the Spirit Realm", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "ability_word", "args": ["constellation", "triggered", {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_or_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CounterMod", "kind": "counter_mod", "op": "put", "count": 1, "counter_kind": "blessing", "target": {"__ast_type__": "Filter", "base": "this", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this enchantment or another enchantment you control enters, put a blessing counter on this enchantment"}], "layer": null}, "raw": "constellation - whenever this enchantment or another enchantment you control enters, put a blessing counter on this enchantment"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 for each blessing counter on this enchantment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Hold the Gates", "oracle_text": "Creatures you control get +0/+1 for each Gate you control and have vigilance.", "type_line": "Enchantment", "mana_cost": "{2}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Hold the Gates", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [0, 1], "layer": null}, "raw": "creatures you control get +0/+1 for each gate you control and have vigilance"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Commander's Insignia", "oracle_text": "Creatures you control get +1/+1 for each time you've cast your commander from the command zone this game.", "type_line": "Enchantment", "mana_cost": "{2}{W}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Commander's Insignia", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 for each time you've cast your commander from the command zone this game"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Intrepid Adversary", "oracle_text": "Lifelink\nWhen this creature enters, you may pay {1}{W} any number of times. When you pay this cost one or more times, put that many valor counters on this creature.\nCreatures you control get +1/+1 for each valor counter on this creature.", "type_line": "Creature — Human Scout", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Intrepid Adversary", "abilities": [{"__ast_type__": "Keyword", "name": "lifelink", "args": [], "raw": "lifelink"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["you may pay {1}{w} any number of times"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you may pay {1}{w} any number of times"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "pay_cost_multiple", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["put that many valor counters on this creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when you pay this cost one or more times, put that many valor counters on this creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 1], "layer": null}, "raw": "creatures you control get +1/+1 for each valor counter on this creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Weapons Trainer", "oracle_text": "Other creatures you control get +1/+0 as long as you control an Equipment.", "type_line": "Creature — Human Soldier Ally", "mana_cost": "{R}{W}", "cmc": 2.0, "colors": ["R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Weapons Trainer", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 0, "other"], "layer": null}, "raw": "other creatures you control get +1/+0 as long as you control an equipment"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Minthara, Merciless Soul", "oracle_text": "Minthara has ward {X}, where X is the number of experience counters you have.\nAt the beginning of your end step, if a permanent you controlled left the battlefield this turn, you get an experience counter.\nCreatures you control get +1/+0 for each experience counter you have.", "type_line": "Legendary Creature — Elf Cleric", "mana_cost": "{2}{W}{B}", "cmc": 4.0, "colors": ["B", "W"], "ast": {"__ast_type__": "CardAST", "name": "Minthara, Merciless Soul", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["~ has ward {x}, where x is the number of experience counters you have"], "layer": null}, "raw": "~ has ward {x}, where x is the number of experience counters you have"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "end_step", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if a permanent you controlled left the battlefield this turn, you get an experience counter"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your end step, if a permanent you controlled left the battlefield this turn, you get an experience counter"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [1, 0], "layer": null}, "raw": "creatures you control get +1/+0 for each experience counter you have"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func riderCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(riderAnthemRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// riderSource finds the cast permanent on seat 0's battlefield.
func riderSource(t *testing.T, gs *GameState, name string) *Permanent {
	t.Helper()
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card != nil && p.Card.Name == name {
			return p
		}
	}
	t.Fatalf("%s not on the battlefield", name)
	return nil
}

func riderPT(gs *GameState, p *Permanent) [2]int {
	gs.InvalidateCharacteristicsCache()
	return [2]int{gs.PowerOf(p), gs.ToughnessOf(p)}
}

func TestRiderAnthem_CounterOnSource(t *testing.T) {
	c := riderCorpus(t)
	for _, tc := range []struct {
		name    string
		types   []string
		counter string
		per     [2]int
	}{
		{"Call for Unity", []string{"enchantment"}, "unity", [2]int{1, 1}},
		{"Boon of the Spirit Realm", []string{"enchantment"}, "blessing", [2]int{1, 1}},
		{"Intrepid Adversary", []string{"creature"}, "valor", [2]int{1, 1}},
		{"Rikala, Homarid King", []string{"creature", "legendary"}, "tide", [2]int{1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gs := newFixtureGame(t)
			bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
			opp := addBattlefield(gs, 1, "Opposing Bear", 2, 2, "creature")
			castPermanentFrom(t, gs, c, tc.name, tc.types)
			src := riderSource(t, gs, tc.name)
			src.Counters = map[string]int{}
			if got := riderPT(gs, bear); got != [2]int{2, 2} {
				t.Fatalf("no %s counters: bear %v, want 2/2", tc.counter, got)
			}
			src.Counters[tc.counter] = 3
			want := [2]int{2 + 3*tc.per[0], 2 + 3*tc.per[1]}
			if got := riderPT(gs, bear); got != want {
				t.Fatalf("three %s counters: bear %v, want %v", tc.counter, got, want)
			}
			if got := riderPT(gs, opp); got != [2]int{2, 2} {
				t.Fatalf("opponent's creature pumped to %v", got)
			}
		})
	}
}

func TestRiderAnthem_Minthara_ExperienceCounters(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, riderCorpus(t), "Minthara, Merciless Soul", []string{"creature", "legendary"})
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("no experience: bear %v", got)
	}
	if gs.Seats[0].Flags == nil {
		gs.Seats[0].Flags = map[string]int{}
	}
	gs.Seats[0].Flags["experience_counters"] = 2
	if got := riderPT(gs, bear); got != [2]int{4, 2} {
		t.Fatalf("two experience counters: bear %v, want 4/2", got)
	}
}

func TestRiderAnthem_CommandersInsignia(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, riderCorpus(t), "Commander's Insignia", []string{"enchantment"})
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("commander never cast: bear %v", got)
	}
	gs.Seats[0].CommanderCastCounts = map[string]int{"Some Commander": 2}
	if got := riderPT(gs, bear); got != [2]int{4, 4} {
		t.Fatalf("commander cast twice: bear %v, want 4/4", got)
	}
}

func TestRiderAnthem_HoldTheGates(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, riderCorpus(t), "Hold the Gates", []string{"enchantment"})
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("no Gates: bear %v", got)
	}
	for i := 0; i < 2; i++ {
		g := addBattlefield(gs, 0, "Some Gate", 0, 0, "land")
		g.Card.Types = append(g.Card.Types, "gate")
	}
	if got := riderPT(gs, bear); got != [2]int{2, 4} {
		t.Fatalf("two Gates: bear %v, want 2/4", got)
	}
	if !gs.HasKeywordOf(bear, "vigilance") {
		t.Fatalf("Hold the Gates did not grant vigilance")
	}
}

func TestRiderAnthem_HeavenlyBlademaster(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, riderCorpus(t), "Heavenly Blademaster", []string{"creature"})
	src := riderSource(t, gs, "Heavenly Blademaster")
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("nothing attached: bear %v", got)
	}
	for _, sub := range []string{"aura", "equipment"} {
		a := addBattlefield(gs, 0, "Attached "+sub, 0, 0, "artifact")
		a.Card.Types = append(a.Card.Types, sub)
		a.AttachedTo = src
	}
	if got := riderPT(gs, bear); got != [2]int{4, 4} {
		t.Fatalf("an Aura and an Equipment attached: bear %v, want 4/4", got)
	}
	if got := riderPT(gs, src); got != [2]int{2, 2} {
		t.Fatalf("\"other creatures\" pumped the Blademaster itself: %v", got)
	}
}

func TestRiderAnthem_WeaponsTrainer_AsLongAsEquipment(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, riderCorpus(t), "Weapons Trainer", []string{"creature"})
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("no Equipment: bear %v", got)
	}
	eq := addBattlefield(gs, 0, "Bonesplitter", 0, 0, "artifact")
	eq.Card.Types = append(eq.Card.Types, "equipment")
	if got := riderPT(gs, bear); got != [2]int{3, 2} {
		t.Fatalf("with an Equipment: bear %v, want 3/2", got)
	}
}

func TestRiderAnthem_Nadaar_CompletedDungeon(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "Grizzly Bears", 2, 2, "creature")
	castPermanentFrom(t, gs, riderCorpus(t), "Nadaar, Selfless Paladin", []string{"creature", "legendary"})
	// Nadaar's own ETB ventures; start from a clean "not completed" state.
	if gs.Seats[0].Flags == nil {
		gs.Seats[0].Flags = map[string]int{}
	}
	gs.Seats[0].Flags["dungeon_completed"] = 0
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("no dungeon completed: bear %v", got)
	}
	gs.Seats[0].Flags["dungeon_completed"] = 1
	if got := riderPT(gs, bear); got != [2]int{3, 3} {
		t.Fatalf("dungeon completed: bear %v, want 3/3", got)
	}
}

func TestRiderAnthem_AngelicVoices(t *testing.T) {
	gs := newFixtureGame(t)
	bear := addBattlefield(gs, 0, "White Knight", 2, 2, "creature")
	bear.Card.Colors = []string{"W"}
	castPermanentFrom(t, gs, riderCorpus(t), "Angelic Voices", []string{"enchantment"})
	if got := riderPT(gs, bear); got != [2]int{3, 3} {
		t.Fatalf("only white creatures: knight %v, want 3/3", got)
	}
	golem := addBattlefield(gs, 0, "Colorless Golem", 2, 2, "artifact", "creature")
	if got := riderPT(gs, golem); got != [2]int{3, 3} {
		t.Fatalf("artifact creature should not break it: golem %v, want 3/3", got)
	}
	addBattlefield(gs, 0, "Green Bear", 2, 2, "creature").Card.Colors = []string{"G"}
	if got := riderPT(gs, bear); got != [2]int{2, 2} {
		t.Fatalf("a nonartifact nonwhite creature is out: knight %v, want 2/2", got)
	}
}
