package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1123 — the chosen-creature-type primitive, pinned against REAL parser
// output. The rows below are verbatim ast_dataset.jsonl entries (prod
// dataset, export 2026-10-16) loaded through the production astload path,
// so a drift between the parser's chosen-type node shapes and the
// engine's readers fails here.
const chosenTypeRealRows = `
{"name": "Patchwork Banner", "oracle_text": "As this artifact enters, choose a creature type.\nCreatures you control of the chosen type get +1/+1.\n{T}: Add one mana of any color.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Patchwork Banner", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [1, 1], "layer": null}, "raw": "creatures you control of the chosen type get +1/+1"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [], "any_color_count": 1}, "timing_restriction": null, "raw": "{t}: add one mana of any color"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Urza's Incubator", "oracle_text": "As this artifact enters, choose a creature type.\nCreature spells of the chosen type cost {2} less to cast.", "type_line": "Artifact", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Urza's Incubator", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduction_chosen", "args": [2], "layer": null}, "raw": "creature spells of the chosen type cost {2} less to cast"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Adaptive Automaton", "oracle_text": "As this creature enters, choose a creature type.\nThis creature is the chosen type in addition to its other types.\nOther creatures you control of the chosen type get +1/+1.", "type_line": "Artifact Creature — Construct", "mana_cost": "{3}", "cmc": 3.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Adaptive Automaton", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chosen_type_added", "args": [], "layer": "4"}, "raw": "this creature is the chosen type in addition to its other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "tribal_anthem_chosen", "args": [1, 1], "layer": null}, "raw": "other creatures you control of the chosen type get +1/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chronicle of Victory", "oracle_text": "As Chronicle of Victory enters, choose a creature type.\nCreatures you control of the chosen type get +2/+2 and have first strike and trample.\nWhenever you cast a spell of the chosen type, draw a card.", "type_line": "Legendary Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Chronicle of Victory", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as ~ enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [2, 2], "layer": null}, "raw": "creatures you control of the chosen type get +2/+2 and have first strike and trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell of the chosen type, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell of the chosen type, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Door of Destinies", "oracle_text": "As this artifact enters, choose a creature type.\nWhenever you cast a spell of the chosen type, put a charge counter on this artifact.\nCreatures you control of the chosen type get +1/+1 for each charge counter on this artifact.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Door of Destinies", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell of the chosen type, put a charge counter on this artifact"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell of the chosen type, put a charge counter on this artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [1, 1], "layer": null}, "raw": "creatures you control of the chosen type get +1/+1 for each charge counter on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Gathering Stone", "oracle_text": "As this artifact enters, choose a creature type.\nSpells you cast of the chosen type cost {1} less to cast.\nWhen this artifact enters and at the beginning of your upkeep, look at the top card of your library. If it's a card of the chosen type, you may reveal it and put it into your hand. If you don't put the card into your hand, you may put it into your graveyard.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Gathering Stone", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "cost_reduction_chosen", "args": [1], "layer": null}, "raw": "spells you cast of the chosen type cost {1} less to cast"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "orphaned_conjunction", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this artifact enters and"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "upkeep", "controller": null, "condition": null}, "effect": {"__ast_type__": "LookAt", "kind": "look_at", "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "zone": "library_top_n", "count": 1}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of your upkeep, look at the top card of your library"}, {"__ast_type__": "Static", "condition": {"__ast_type__": "Condition", "kind": "conditional", "args": ["if it's a card of the chosen type, you may reveal it and put it into your hand. if you don't put the card into your hand, you may put it into your graveyard"]}, "modification": {"__ast_type__": "Modification", "kind": "conditional_static", "args": ["if it's a card of the chosen type, you may reveal it and put it into your hand. if you don't put the card into your hand, you may put it into your graveyard"], "layer": null}, "raw": "if it's a card of the chosen type, you may reveal it and put it into your hand. if you don't put the card into your hand, you may put it into your graveyard"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Cover of Darkness", "oracle_text": "As this enchantment enters, choose a creature type.\nCreatures of the chosen type have fear. (They can't be blocked except by artifact creatures and/or black creatures.)", "type_line": "Enchantment", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Cover of Darkness", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures of the chosen type have fear"], "layer": null}, "raw": "creatures of the chosen type have fear"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Arcane Adaptation", "oracle_text": "As this enchantment enters, choose a creature type.\nCreatures you control are the chosen type in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the battlefield.", "type_line": "Enchantment", "mana_cost": "{2}{U}", "cmc": 3.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Arcane Adaptation", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["creatures you control are the chosen type in addition to their other types"], "layer": null}, "raw": "creatures you control are the chosen type in addition to their other types"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "same_rule_applies_to", "args": [], "layer": null}, "raw": "the same is true for creature spells you control and creature cards you own that aren't on the battlefield"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Selfless Safewright", "oracle_text": "Flash\nConvoke (Your creatures can help cast this spell. Each creature you tap while casting this spell pays for {1} or one mana of that creature's color.)\nWhen this creature enters, choose a creature type. Other permanents you control of that type gain hexproof and indestructible until end of turn.", "type_line": "Creature — Elf Warrior", "mana_cost": "{3}{G}{G}", "cmc": 5.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Selfless Safewright", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Keyword", "name": "convoke", "args": [], "raw": "convoke"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["other permanents you control of that type gain hexproof and indestructible until end of turn"], "layer": null}, "raw": "other permanents you control of that type gain hexproof and indestructible until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func chosenTypeCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(chosenTypeRealRows)))
	if err != nil {
		t.Fatalf("LoadReader: %v", err)
	}
	return corpus
}

func chosenTypeCard(t *testing.T, corpus *astload.Corpus, name, typeLine string, types ...string) *Card {
	t.Helper()
	ast, ok := corpus.Get(name)
	if !ok || ast == nil {
		t.Fatalf("fixture corpus missing %q", name)
	}
	return &Card{Name: name, AST: ast, TypeLine: typeLine, Types: types, Owner: 0}
}

// chosenTypeGame builds a 2-seat game where seat 0's deck is elf-heavy so
// the chooser names "elf".
func chosenTypeGame(t *testing.T) *GameState {
	t.Helper()
	gs := newFixtureGame(t)
	for i := 0; i < 6; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{
			Name: "Elvish Mystic", Owner: 0, Types: []string{"creature", "elf", "druid"},
			TypeLine: "Creature — Elf Druid",
		})
	}
	gs.Seats[0].Library = append(gs.Seats[0].Library, &Card{
		Name: "Goblin Guide", Owner: 0, Types: []string{"creature", "goblin"},
		TypeLine: "Creature — Goblin Scout",
	})
	return gs
}

func typedCreature(gs *GameState, seat int, name, typeLine string, pow, tough int, subtypes ...string) *Permanent {
	p := addBattlefield(gs, seat, name, pow, tough, append([]string{"creature"}, subtypes...)...)
	p.Card.TypeLine = typeLine
	return p
}

func castChosenTypePermanent(t *testing.T, gs *GameState, card *Card) *Permanent {
	t.Helper()
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 20
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("CastSpell %s: %v", card.Name, err)
	}
	DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card == card {
			return p
		}
	}
	t.Fatalf("%s not on battlefield after cast", card.Name)
	return nil
}

func TestChosenType_PatchworkBanner_AnthemsChosenTypeOnly(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	elf := typedCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	gob := typedCreature(gs, 0, "Goblin Guide", "Creature — Goblin Scout", 2, 2, "goblin", "scout")
	oppElf := typedCreature(gs, 1, "Fyndhorn Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")

	banner := castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Patchwork Banner", "Artifact", "artifact"))

	if banner.ChosenCreatureType != "elf" {
		t.Fatalf("Patchwork Banner chose %q, want elf (deck is elf-heavy)", banner.ChosenCreatureType)
	}
	if n := banner.Flags["parser_gap"]; n != 0 {
		t.Errorf("Patchwork Banner parser_gap flag = %d, want 0 (choose_creature_type_typed must resolve)", n)
	}
	if p, tt := gs.PowerOf(elf), gs.ToughnessOf(elf); p != 2 || tt != 2 {
		t.Errorf("own elf = %d/%d, want 2/2 (Creatures you control of the chosen type get +1/+1)", p, tt)
	}
	if p := gs.PowerOf(gob); p != 2 {
		t.Errorf("own goblin power = %d, want 2 (not the chosen type)", p)
	}
	if p := gs.PowerOf(oppElf); p != 1 {
		t.Errorf("opponent's elf power = %d, want 1 (\"you control\")", p)
	}
}

// Non-cast entry (reanimate / blink / token) goes through
// FirePermanentETBTriggers; the as-enters choice must happen there too.
func TestChosenType_NonCastEntry_ChoosesAsItEnters(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	elf := typedCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	card := chosenTypeCard(t, corpus, "Patchwork Banner", "Artifact", "artifact")
	perm := &Permanent{Card: card, Controller: 0, Timestamp: gs.NextTimestamp(),
		Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[0].Battlefield = append(gs.Seats[0].Battlefield, perm)
	FirePermanentETBTriggers(gs, perm)
	if perm.ChosenCreatureType != "elf" {
		t.Fatalf("chosen type = %q immediately after entering, want elf", perm.ChosenCreatureType)
	}
	if p := gs.PowerOf(elf); p != 2 {
		t.Errorf("elf power = %d before the etb_as trigger resolved, want 2", p)
	}
	DrainStack(gs)
	if perm.ChosenCreatureType != "elf" {
		t.Errorf("the queued etb_as choose trigger re-chose: %q", perm.ChosenCreatureType)
	}
}

func TestChosenType_AdaptiveAutomaton_IsChosenTypeAndLordsOthers(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	elf := typedCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	card := chosenTypeCard(t, corpus, "Adaptive Automaton", "Artifact Creature — Construct", "artifact", "creature", "construct")
	card.BasePower, card.BaseToughness = 2, 2
	auto := castChosenTypePermanent(t, gs, card)

	if p := gs.PowerOf(elf); p != 2 {
		t.Errorf("elf power = %d, want 2 (Other creatures you control of the chosen type get +1/+1)", p)
	}
	if p := gs.PowerOf(auto); p != 2 {
		t.Errorf("Automaton power = %d, want 2 (\"other\" — it does not pump itself)", p)
	}
	chars := GetEffectiveCharacteristics(gs, auto)
	if !charsHaveSubtype(chars, "elf") {
		t.Errorf("Automaton subtypes = %v, want elf added (is the chosen type in addition to its other types)", chars.Subtypes)
	}
}

func TestChosenType_ChronicleOfVictory_PumpAndKeywords(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	elf := typedCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Chronicle of Victory", "Legendary Artifact", "legendary", "artifact"))
	if p, tt := gs.PowerOf(elf), gs.ToughnessOf(elf); p != 3 || tt != 3 {
		t.Errorf("elf = %d/%d, want 3/3", p, tt)
	}
	if !gs.HasKeywordOf(elf, "first strike") || !gs.HasKeywordOf(elf, "trample") {
		t.Errorf("elf should have first strike and trample from Chronicle of Victory")
	}
}

func TestChosenType_DoorOfDestinies_ScalesWithChargeCounters(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	elf := typedCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	door := castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Door of Destinies", "Artifact", "artifact"))
	if p := gs.PowerOf(elf); p != 1 {
		t.Errorf("elf power with 0 charge counters = %d, want 1", p)
	}
	door.Counters["charge"] = 3
	gs.InvalidateCharacteristicsCache()
	if p, tt := gs.PowerOf(elf), gs.ToughnessOf(elf); p != 4 || tt != 4 {
		t.Errorf("elf with 3 charge counters = %d/%d, want 4/4", p, tt)
	}
}

func TestChosenType_CoverOfDarkness_GrantsFearToEveryCreatureOfType(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	elf := typedCreature(gs, 0, "Llanowar Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	oppElf := typedCreature(gs, 1, "Fyndhorn Elves", "Creature — Elf Druid", 1, 1, "elf", "druid")
	gob := typedCreature(gs, 0, "Goblin Guide", "Creature — Goblin Scout", 2, 2, "goblin", "scout")
	castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Cover of Darkness", "Enchantment", "enchantment"))
	if !gs.HasKeywordOf(elf, "fear") || !gs.HasKeywordOf(oppElf, "fear") {
		t.Errorf("both elves should have fear (Creatures of the chosen type have fear)")
	}
	if gs.HasKeywordOf(gob, "fear") {
		t.Errorf("goblin should not have fear")
	}
}

func TestChosenType_ArcaneAdaptation_MakesYourCreaturesTheType(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	gob := typedCreature(gs, 0, "Goblin Guide", "Creature — Goblin Scout", 2, 2, "goblin", "scout")
	oppGob := typedCreature(gs, 1, "Mogg Fanatic", "Creature — Goblin", 1, 1, "goblin")
	castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Arcane Adaptation", "Enchantment", "enchantment"))
	if !charsHaveSubtype(GetEffectiveCharacteristics(gs, gob), "elf") {
		t.Errorf("own goblin should also be an elf")
	}
	if charsHaveSubtype(GetEffectiveCharacteristics(gs, oppGob), "elf") {
		t.Errorf("opponent's goblin should not become an elf")
	}
}

func TestChosenType_UrzasIncubator_ReducesEveryonesChosenTypeCreatureSpells(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Urza's Incubator", "Artifact", "artifact"))
	elfSpell := &Card{Name: "Elvish Archdruid", CMC: 3, Types: []string{"creature", "elf", "druid"}, TypeLine: "Creature — Elf Druid"}
	gobSpell := &Card{Name: "Goblin Matron", CMC: 3, Types: []string{"creature", "goblin"}, TypeLine: "Creature — Goblin"}
	if got := CalculateTotalCost(gs, elfSpell, 0); got != 1 {
		t.Errorf("elf creature spell cost for controller = %d, want 1 (3 - 2)", got)
	}
	if got := CalculateTotalCost(gs, elfSpell, 1); got != 1 {
		t.Errorf("elf creature spell cost for opponent = %d, want 1 (Incubator is symmetric)", got)
	}
	if got := CalculateTotalCost(gs, gobSpell, 0); got != 3 {
		t.Errorf("goblin spell cost = %d, want 3 (not the chosen type)", got)
	}
}

func TestChosenType_GatheringStone_ReducesOnlyControllersSpells(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	castChosenTypePermanent(t, gs, chosenTypeCard(t, corpus, "Gathering Stone", "Artifact", "artifact"))
	elfSpell := &Card{Name: "Elvish Archdruid", CMC: 3, Types: []string{"creature", "elf", "druid"}, TypeLine: "Creature — Elf Druid"}
	if got := CalculateTotalCost(gs, elfSpell, 0); got != 2 {
		t.Errorf("controller's elf spell cost = %d, want 2", got)
	}
	if got := CalculateTotalCost(gs, elfSpell, 1); got != 3 {
		t.Errorf("opponent's elf spell cost = %d, want 3 (\"spells you cast\")", got)
	}
}

// "When this creature enters, choose a creature type" is a real trigger:
// the choice happens on resolution, not as it enters.
func TestChosenType_WhenEntersChoice_ResolvesOnTrigger(t *testing.T) {
	corpus := chosenTypeCorpus(t)
	gs := chosenTypeGame(t)
	card := chosenTypeCard(t, corpus, "Selfless Safewright", "Creature — Elf Warrior", "creature", "elf", "warrior")
	card.BasePower, card.BaseToughness = 4, 2
	perm := castChosenTypePermanent(t, gs, card)
	if perm.ChosenCreatureType == "" {
		t.Errorf("Selfless Safewright's ETB choose trigger stored no type")
	}
	if n := perm.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
}

func TestChooseCreatureTypeForSeat_DeterministicTieBreak(t *testing.T) {
	gs := newFixtureGame(t)
	gs.Seats[0].Library = []*Card{
		{Name: "a", Types: []string{"creature", "goblin"}, TypeLine: "Creature — Goblin"},
		{Name: "b", Types: []string{"creature", "elf"}, TypeLine: "Creature — Elf"},
	}
	for i := 0; i < 50; i++ {
		if got := ChooseCreatureTypeForSeat(gs, 0); got != "goblin" {
			t.Fatalf("run %d: tie should break on first appearance (goblin), got %q", i, got)
		}
	}
	if got := ChooseCreatureTypeForSeat(gs, 1); got != "human" {
		t.Errorf("empty seat fallback = %q, want human", got)
	}
	// Battlefield weight outranks library count.
	typedCreature(gs, 0, "Elf Lord", "Creature — Elf", 1, 1, "elf")
	if got := ChooseCreatureTypeForSeat(gs, 0); got != "elf" {
		t.Errorf("with an elf in play, got %q, want elf", got)
	}
}

func TestCardCreatureSubtypes_TypeLineAndChangeling(t *testing.T) {
	c := &Card{TypeLine: "Legendary Creature — Elf Warrior // Legendary Planeswalker — Nissa"}
	got := cardCreatureSubtypes(c)
	if len(got) != 2 || got[0] != "elf" || got[1] != "warrior" {
		t.Errorf("subtypes = %v, want [elf warrior]", got)
	}
	if cardCreatureSubtypes(&Card{TypeLine: "Artifact — Equipment"}) != nil {
		t.Errorf("non-creature card must yield no creature subtypes")
	}
}
