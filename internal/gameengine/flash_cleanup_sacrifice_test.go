package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "You may cast this spell as though it had flash. If you cast it any time
// a sorcery couldn't have been cast, the controller of the permanent it
// becomes sacrifices it at the beginning of the next cleanup step." The
// flash permission was never read (casting Necromancy in combat failed
// sorcery_speed_timing) and the cleanup sacrifice did not exist. Rows are
// verbatim export entries.
const flashCleanupRows = `
{"name": "Parapet", "oracle_text": "You may cast this spell as though it had flash. If you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it at the beginning of the next cleanup step.\nCreatures you control get +0/+1.", "type_line": "Enchantment", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Parapet", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_flash_self", "args": [], "layer": null}, "raw": "you may cast this spell as though it had flash"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_timing_window", "args": ["sorcery_speed"], "layer": null}, "the controller of the permanent it becomes sacrifices it"], "layer": null}, "raw": "if you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "next_cleanup", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_fragment_step", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the next cleanup step"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "anthem", "args": [0, 1], "layer": null}, "raw": "creatures you control get +0/+1"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Necromancy", "oracle_text": "You may cast this spell as though it had flash. If you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it at the beginning of the next cleanup step.\nWhen this enchantment enters, if it's on the battlefield, it becomes an Aura with \"enchant creature put onto the battlefield with Necromancy.\" Put target creature card from a graveyard onto the battlefield under your control and attach this enchantment to it. When this enchantment leaves the battlefield, that creature's controller sacrifices it.", "type_line": "Enchantment", "mana_cost": "{2}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Necromancy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "grant_flash_self", "args": [], "layer": null}, "raw": "you may cast this spell as though it had flash"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "cast_timing_window", "args": ["sorcery_speed"], "layer": null}, "the controller of the permanent it becomes sacrifices it"], "layer": null}, "raw": "if you cast it any time a sorcery couldn't have been cast, the controller of the permanent it becomes sacrifices it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "phase", "actor": null, "target_filter": null, "phase": "next_cleanup", "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "trigger_fragment_step", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "at the beginning of the next cleanup step"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "conditional_effect", "args": ["if it's on the battlefield, it becomes an aura with \"enchant creature put onto the battlefield with ~.\""], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment enters, if it's on the battlefield, it becomes an aura with \"enchant creature put onto the battlefield with ~.\""}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Reanimate", "kind": "reanimate", "query": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "any_graveyard", "destination": "battlefield", "controller": "you", "with_modifications": []}], "layer": null}, "raw": "put target creature card from a graveyard onto the battlefield under your control and attach this enchantment to it"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "type_leaves_battlefield", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["that creature's controller sacrifices it"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this enchantment leaves the battlefield, that creature's controller sacrifices it"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Grave Titan", "oracle_text": "Deathtouch\nWhenever this creature enters or attacks, create two 2/2 black Zombie creature tokens.", "type_line": "Creature — Giant", "mana_cost": "{4}{B}{B}", "cmc": 6.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Grave Titan", "abilities": [{"__ast_type__": "Keyword", "name": "deathtouch", "args": [], "raw": "deathtouch"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enter_or_attack", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 2, "pt": [2, 2], "types": ["black", "zombie"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature enters or attacks, create two 2/2 black zombie creature tokens"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func flashCleanupGame(t *testing.T) (*GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(flashCleanupRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(61)), nil)
	gs.Active = 0
	return gs, c
}

func flashCleanupCard(t *testing.T, c *astload.Corpus, name string, owner int, types ...string) *Card {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return &Card{Name: name, Owner: owner, Types: types, AST: ast}
}

func flashCleanupCast(t *testing.T, gs *GameState, card *Card) {
	t.Helper()
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, card)
	if err := CastSpell(gs, 0, card, nil); err != nil {
		t.Fatalf("cast %s: %v", card.Name, err)
	}
	DrainStack(gs)
}

func flashCleanupStep(gs *GameState) {
	gs.Phase, gs.Step = "ending", "cleanup"
	ScanExpiredDurations(gs, gs.Phase, gs.Step)
	StateBasedActions(gs)
	DrainStack(gs)
	StateBasedActions(gs)
}

func onBattlefieldNamed(gs *GameState, seat int, name string) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.Card.Name == name {
			return true
		}
	}
	return false
}

func TestFlashCleanupSacrifice_NecromancyInCombat(t *testing.T) {
	gs, c := flashCleanupGame(t)
	gs.Seats[1].Graveyard = append(gs.Seats[1].Graveyard, flashCleanupCard(t, c, "Grave Titan", 1, "creature", "giant"))
	gs.Phase, gs.Step = "combat", "begin_of_combat"
	flashCleanupCast(t, gs, flashCleanupCard(t, c, "Necromancy", 0, "enchantment"))
	if !onBattlefieldNamed(gs, 0, "Necromancy") {
		t.Fatal("Necromancy can be cast in combat (as though it had flash)")
	}
	flashCleanupStep(gs)
	if onBattlefieldNamed(gs, 0, "Necromancy") {
		t.Fatal("cast when a sorcery couldn't have been: Necromancy is sacrificed at cleanup")
	}
}

// Sibling (not on the benchmark): Parapet cast in combat is sacrificed at
// cleanup; cast in its controller's main phase it stays.
func TestFlashCleanupSacrifice_Parapet(t *testing.T) {
	gs, c := flashCleanupGame(t)
	gs.Phase, gs.Step = "combat", "begin_of_combat"
	flashCleanupCast(t, gs, flashCleanupCard(t, c, "Parapet", 0, "enchantment"))
	if !onBattlefieldNamed(gs, 0, "Parapet") {
		t.Fatal("Parapet can be cast in combat")
	}
	flashCleanupStep(gs)
	if onBattlefieldNamed(gs, 0, "Parapet") {
		t.Fatal("Parapet cast in combat stays past cleanup")
	}

	gs, c = flashCleanupGame(t)
	gs.Phase, gs.Step = "main", "precombat_main"
	flashCleanupCast(t, gs, flashCleanupCard(t, c, "Parapet", 0, "enchantment"))
	flashCleanupStep(gs)
	if !onBattlefieldNamed(gs, 0, "Parapet") {
		t.Fatal("Parapet cast at sorcery timing must not be sacrificed")
	}
}
