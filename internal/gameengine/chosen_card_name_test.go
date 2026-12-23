package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "As this enters, choose a card name" + the readers (Pithing Needle,
// Phyrexian Revoker, Meddling Mage, Disruptor Flute). Rows are verbatim
// prod ast_dataset.jsonl entries (export 2026-10-16).
const chosenNameRows = `
{"name": "Pithing Needle", "oracle_text": "As this artifact enters, choose a card name.\nActivated abilities of sources with the chosen name can't be activated unless they're mana abilities.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Pithing Needle", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_card_name_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a card name"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pithing_needle_chosen", "args": [], "layer": null}, "raw": "activated abilities of sources with the chosen name can't be activated unless they're mana abilities"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Phyrexian Revoker", "oracle_text": "As this creature enters, choose a nonland card name.\nActivated abilities of sources with the chosen name can't be activated.", "type_line": "Artifact Creature — Phyrexian Horror", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Phyrexian Revoker", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_card_name_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a nonland card name"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pithing_needle_chosen", "args": [], "layer": null}, "raw": "activated abilities of sources with the chosen name can't be activated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Meddling Mage", "oracle_text": "As this creature enters, choose a nonland card name.\nSpells with the chosen name can't be cast.", "type_line": "Creature — Human Wizard", "mana_cost": "{W}{U}", "cmc": 2.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Meddling Mage", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_card_name_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this creature enters, choose a nonland card name"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "chosen_name_uncastable", "args": [], "layer": null}, "raw": "spells with the chosen name can't be cast"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Disruptor Flute", "oracle_text": "Flash\nAs this artifact enters, choose a card name.\nSpells with the chosen name cost {3} more to cast.\nActivated abilities of sources with the chosen name can't be activated unless they're mana abilities.", "type_line": "Artifact", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Disruptor Flute", "abilities": [{"__ast_type__": "Keyword", "name": "flash", "args": [], "raw": "flash"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_as", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "choose_card_name_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "as this artifact enters, choose a card name"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "additional_cost", "args": ["spells with the chosen name cost {3} more"], "layer": null}, "raw": "spells with the chosen name cost {3} more to cast"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "pithing_needle_chosen", "args": [], "layer": null}, "raw": "activated abilities of sources with the chosen name can't be activated unless they're mana abilities"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Sol Ring", "oracle_text": "{T}: Add {C}{C}.", "type_line": "Artifact", "mana_cost": "{1}", "cmc": 1.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Sol Ring", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": null, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "AddMana", "kind": "add_mana", "pool": [{"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{c}", "generic": 0, "color": ["C"], "is_x": false, "is_phyrexian": false, "is_snow": false}], "any_color_count": 0}, "timing_restriction": null, "raw": "{t}: add {c}{c}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grim Lavamancer", "oracle_text": "{R}, {T}, Exile two cards from your graveyard: This creature deals 2 damage to any target.", "type_line": "Creature — Human Wizard", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Grim Lavamancer", "abilities": [{"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{r}", "generic": 0, "color": ["R"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": ["exile two cards from your graveyard"]}, "effect": {"__ast_type__": "Damage", "kind": "damage", "amount": 2, "target": {"__ast_type__": "Filter", "base": "target", "quantifier": "any", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}, "timing_restriction": null, "raw": "{r}, {t}, exile two cards from your graveyard: this creature deals 2 damage to any target"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func chosenNameCorpus(t *testing.T) *astload.Corpus {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(chosenNameRows)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func enterWithAST(t *testing.T, gs *GameState, corpus *astload.Corpus, seat int, name string, types ...string) *Permanent {
	t.Helper()
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	p := &Permanent{Card: &Card{Name: name, AST: ast, Types: types, Owner: seat, BasePower: 1, BaseToughness: 1},
		Controller: seat, Owner: seat, Timestamp: gs.NextTimestamp(), Counters: map[string]int{}, Flags: map[string]int{}}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	FirePermanentETBTriggers(gs, p)
	DrainStack(gs)
	return p
}

func TestChosenName_PithingNeedleLocksNonManaAbilities(t *testing.T) {
	corpus := chosenNameCorpus(t)
	gs := newFixtureGame(t)
	lava := enterWithAST(t, gs, corpus, 1, "Grim Lavamancer", "creature", "human", "wizard")
	ring := enterWithAST(t, gs, corpus, 1, "Sol Ring", "artifact")
	needle := enterWithAST(t, gs, corpus, 0, "Pithing Needle", "artifact")
	if needle.ChosenName != "Grim Lavamancer" {
		t.Fatalf("Pithing Needle named %q, want Grim Lavamancer (the opponent's only non-mana activated ability)", needle.ChosenName)
	}
	if n := needle.Flags["parser_gap"]; n != 0 {
		t.Errorf("parser_gap flag = %d, want 0", n)
	}
	if s := StaxCheck(gs, 1, lava, 0); !s.Suppressed || s.Reason != "chosen_name" {
		t.Errorf("Grim Lavamancer's ability should be locked by Pithing Needle, got %+v", s)
	}
	if s := StaxCheck(gs, 1, ring, 0); s.Suppressed {
		t.Errorf("an unnamed card must not be locked, got %+v", s)
	}
	needle.ChosenName = "Sol Ring"
	if s := StaxCheck(gs, 1, ring, 0); s.Suppressed {
		t.Errorf("Pithing Needle exempts mana abilities; Sol Ring was locked: %+v", s)
	}
}

func TestChosenName_PhyrexianRevokerLocksManaAbilitiesToo(t *testing.T) {
	corpus := chosenNameCorpus(t)
	gs := newFixtureGame(t)
	ring := enterWithAST(t, gs, corpus, 1, "Sol Ring", "artifact")
	revoker := enterWithAST(t, gs, corpus, 0, "Phyrexian Revoker", "artifact", "creature")
	revoker.ChosenName = "Sol Ring"
	if s := StaxCheck(gs, 1, ring, 0); !s.Suppressed {
		t.Errorf("Phyrexian Revoker has no mana exemption; Sol Ring should be locked")
	}
}

func TestChosenName_MeddlingMageNamesOpposingCommander(t *testing.T) {
	corpus := chosenNameCorpus(t)
	gs := newFixtureGame(t)
	cmdr := &Card{Name: "Opposing Commander", Owner: 1, Types: []string{"legendary", "creature"}, CMC: 5}
	gs.Seats[1].CommandZone = append(gs.Seats[1].CommandZone, cmdr)
	mage := enterWithAST(t, gs, corpus, 0, "Meddling Mage", "creature", "human", "wizard")
	if mage.ChosenName != "Opposing Commander" {
		t.Fatalf("Meddling Mage named %q, want the opposing commander", mage.ChosenName)
	}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, cmdr)
	gs.Seats[1].ManaPool = 10
	gs.Active = 1
	gs.Phase, gs.Step = "main", "precombat_main"
	err := CastSpell(gs, 1, cmdr, nil)
	if ce, ok := err.(*CastError); !ok || ce.Reason != "chosen_name" {
		t.Errorf("casting the named spell should fail with chosen_name, got %v", err)
	}
}

func TestChosenName_DisruptorFluteTaxesTheName(t *testing.T) {
	corpus := chosenNameCorpus(t)
	gs := newFixtureGame(t)
	flute := enterWithAST(t, gs, corpus, 0, "Disruptor Flute", "artifact")
	flute.ChosenName = "Lightning Bolt"
	bolt := &Card{Name: "Lightning Bolt", Owner: 1, Types: []string{"instant"}, CMC: 1, ManaCostString: "{R}"}
	if got := CalculateTotalCost(gs, bolt, 1); got != 4 {
		t.Errorf("Lightning Bolt cost under Disruptor Flute = %d, want 4", got)
	}
}
