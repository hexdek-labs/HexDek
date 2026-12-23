package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// #1123 — "of the chosen type" triggers, against verbatim prod
// ast_dataset.jsonl rows (export 2026-10-16) loaded through astload.
const chosenTypeTriggerRows = `
{"name": "Kindred Discovery", "oracle_text": "As this enchantment enters, choose a creature type.\nWhenever a creature you control of the chosen type enters or attacks, draw a card.", "type_line": "Enchantment", "mana_cost": "{3}{U}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Kindred Discovery", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Draw", "kind": "draw", "count": 1, "target": {"__ast_type__": "Filter", "base": "self", "quantifier": "one", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, "intervening_if": null, "timing_restriction": null, "raw": "whenever a creature you control of the chosen type enters or attacks, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chronicle of Victory", "oracle_text": "As Chronicle of Victory enters, choose a creature type.\nCreatures you control of the chosen type get +2/+2 and have first strike and trample.\nWhenever you cast a spell of the chosen type, draw a card.", "type_line": "Legendary Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Chronicle of Victory", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as ~ enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [2, 2], "layer": null}, "raw": "creatures you control of the chosen type get +2/+2 and have first strike and trample"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell of the chosen type, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell of the chosen type, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Vanquisher's Banner", "oracle_text": "As this artifact enters, choose a creature type.\nCreatures you control of the chosen type get +1/+1.\nWhenever you cast a creature spell of the chosen type, draw a card.", "type_line": "Artifact", "mana_cost": "{5}", "cmc": 5.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Vanquisher's Banner", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [1, 1], "layer": null}, "raw": "creatures you control of the chosen type get +1/+1"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_filtered", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["of the chosen type, draw a card"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a creature spell of the chosen type, draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Reflections of Littjara", "oracle_text": "As this enchantment enters, choose a creature type.\nWhenever you cast a spell of the chosen type, copy that spell. (A copy of a permanent spell becomes a token.)", "type_line": "Enchantment", "mana_cost": "{4}{U}", "cmc": 5.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Reflections of Littjara", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this enchantment enters, choose a creature type"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell of the chosen type, copy that spell"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell of the chosen type, copy that spell"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Door of Destinies", "oracle_text": "As this artifact enters, choose a creature type.\nWhenever you cast a spell of the chosen type, put a charge counter on this artifact.\nCreatures you control of the chosen type get +1/+1 for each charge counter on this artifact.", "type_line": "Artifact", "mana_cost": "{4}", "cmc": 4.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Door of Destinies", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_creature_type_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a creature type"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "cast_any", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "cast_trigger_tail", "args": ["a spell of the chosen type, put a charge counter on this artifact"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever you cast a spell of the chosen type, put a charge counter on this artifact"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem_chosen", "args": [1, 1], "layer": null}, "raw": "creatures you control of the chosen type get +1/+1 for each charge counter on this artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func chosenTrigCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(chosenTypeTriggerRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func elfCard(name string) *gameengine.Card {
	return &gameengine.Card{Name: name, Owner: 0, Types: []string{"creature", "elf"}, TypeLine: "Creature — Elf Druid", BasePower: 1, BaseToughness: 1}
}
func gobCard(name string) *gameengine.Card {
	return &gameengine.Card{Name: name, Owner: 0, Types: []string{"creature", "goblin"}, TypeLine: "Creature — Goblin", BasePower: 1, BaseToughness: 1}
}

func setupChosen(t *testing.T, name string, types ...string) (*gameengine.GameState, *gameengine.Permanent) {
	corpus := chosenTrigCorpus(t)
	gs := newGame(t, 2)
	for i := 0; i < 20; i++ {
		gs.Seats[0].Library = append(gs.Seats[0].Library, elfCard("Elvish Mystic"))
	}
	ast, _ := corpus.Get(name)
	card := &gameengine.Card{Name: name, AST: ast, Types: types, Owner: 0}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	gs.Seats[0].ManaPool = 10
	if err := gameengine.CastSpell(gs, 0, card, nil); err != nil {
		t.Fatal(err)
	}
	gameengine.DrainStack(gs)
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == card {
			return gs, p
		}
	}
	t.Fatal("not on bf")
	return nil, nil
}

// castFromHand casts c for seat 0 and drains the stack; returns the change
// in hand size not counting the cast card itself (i.e. cards drawn).
func castFromHand(t *testing.T, gs *gameengine.GameState, c *gameengine.Card) int {
	t.Helper()
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	before := len(gs.Seats[0].Hand) - 1
	gs.Seats[0].ManaPool = 10
	if err := gameengine.CastSpell(gs, 0, c, nil); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	gameengine.DrainStack(gs)
	return len(gs.Seats[0].Hand) - before
}

func countOnBattlefield(gs *gameengine.GameState, name string) (total, tokens int) {
	for _, p := range gs.Seats[0].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == name {
			total++
			if p.IsToken() {
				tokens++
			}
		}
	}
	return
}

func TestChosenTypeTrigger_ChronicleOfVictory_DrawsOnChosenTypeSpell(t *testing.T) {
	gs, p := setupChosen(t, "Chronicle of Victory", "legendary", "artifact")
	if p.ChosenCreatureType != "elf" {
		t.Fatalf("chosen type = %q, want elf", p.ChosenCreatureType)
	}
	if d := castFromHand(t, gs, elfCard("Elvish Archdruid")); d != 1 {
		t.Errorf("elf spell drew %d, want 1", d)
	}
	if d := castFromHand(t, gs, gobCard("Goblin Matron")); d != 0 {
		t.Errorf("goblin spell drew %d, want 0", d)
	}
}

func TestChosenTypeTrigger_VanquishersBanner_CreatureSpellsOnly(t *testing.T) {
	gs, _ := setupChosen(t, "Vanquisher's Banner", "artifact")
	if d := castFromHand(t, gs, elfCard("Elvish Archdruid")); d != 1 {
		t.Errorf("elf creature spell drew %d, want 1", d)
	}
	if d := castFromHand(t, gs, gobCard("Goblin Matron")); d != 0 {
		t.Errorf("goblin spell drew %d, want 0", d)
	}
	kindredInstant := &gameengine.Card{Name: "Elvish Promenade", Owner: 0,
		Types: []string{"kindred", "sorcery", "elf"}, TypeLine: "Kindred Sorcery — Elf"}
	if d := castFromHand(t, gs, kindredInstant); d != 0 {
		t.Errorf("non-creature elf spell drew %d, want 0 (creature spells only)", d)
	}
}

func TestChosenTypeTrigger_ReflectionsOfLittjara_CopiesChosenTypeCreature(t *testing.T) {
	gs, _ := setupChosen(t, "Reflections of Littjara", "enchantment")
	castFromHand(t, gs, elfCard("Elvish Archdruid"))
	if total, tokens := countOnBattlefield(gs, "Elvish Archdruid"); total != 2 || tokens != 1 {
		t.Errorf("Elvish Archdruid on battlefield = %d (%d tokens), want 2 (1 token copy)", total, tokens)
	}
	castFromHand(t, gs, gobCard("Goblin Matron"))
	if total, _ := countOnBattlefield(gs, "Goblin Matron"); total != 1 {
		t.Errorf("Goblin Matron copies = %d, want 1 (not the chosen type)", total)
	}
}

func TestChosenTypeTrigger_DoorOfDestinies_ChargesOnlyOnChosenType(t *testing.T) {
	gs, door := setupChosen(t, "Door of Destinies", "artifact")
	castFromHand(t, gs, elfCard("Elvish Archdruid"))
	castFromHand(t, gs, gobCard("Goblin Matron"))
	if n := door.Counters["charge"]; n != 1 {
		t.Errorf("charge counters = %d, want 1 (the goblin spell must not charge it)", n)
	}
	var elf *gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card.Name == "Elvish Archdruid" {
			elf = p
		}
	}
	if got := gs.PowerOf(elf); got != 2 {
		t.Errorf("elf power with 1 charge counter = %d, want 2", got)
	}
}

func TestChosenTypeTrigger_KindredDiscovery_EntersAndAttacks(t *testing.T) {
	gs, _ := setupChosen(t, "Kindred Discovery", "enchantment")
	if d := castFromHand(t, gs, elfCard("Elvish Archdruid")); d != 1 {
		t.Errorf("elf entering drew %d, want 1", d)
	}
	if d := castFromHand(t, gs, gobCard("Goblin Matron")); d != 0 {
		t.Errorf("goblin entering drew %d, want 0", d)
	}
	var elf, gob *gameengine.Permanent
	for _, p := range gs.Seats[0].Battlefield {
		switch p.Card.Name {
		case "Elvish Archdruid":
			elf = p
		case "Goblin Matron":
			gob = p
		}
	}
	h := len(gs.Seats[0].Hand)
	for _, atk := range []*gameengine.Permanent{elf, gob} {
		gameengine.FireCardTrigger(gs, "creature_attacks", map[string]interface{}{
			"attacker_perm": atk, "attacker_seat": 0, "attacker_card": atk.Card,
		})
	}
	gameengine.DrainStack(gs)
	if d := len(gs.Seats[0].Hand) - h; d != 1 {
		t.Errorf("elf + goblin attacking drew %d, want 1", d)
	}
}
