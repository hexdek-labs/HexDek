package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// #1468: five "can't be blocked by <X>" wordings the self-restriction
// parser (#1460) didn't read, so the creature could be blocked by anything:
// Kor Castigator (Eldrazi Scions), Azure Fleet Admiral (creatures the
// monarch controls), Pompous Gadabout (creatures that don't have a name),
// Temple Thief (enchanted creatures or enchantment creatures) and Arctic
// Foxes (power 2 or greater, as long as defending player controls a snow
// land). Rows are verbatim prod ast_dataset.jsonl entries.
const blockByRows = `
{"name": "Arctic Foxes", "oracle_text": "This creature can't be blocked by creatures with power 2 or greater as long as defending player controls a snow land.", "type_line": "Creature — Fox", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Arctic Foxes", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by creatures with power 2 or greater as long as defending player controls a snow land"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Azure Fleet Admiral", "oracle_text": "When this creature enters, you become the monarch.\nThis creature can't be blocked by creatures the monarch controls.", "type_line": "Creature — Human Pirate", "mana_cost": "{3}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Azure Fleet Admiral", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "become_monarch_typed", "args": [], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature enters, you become the monarch"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by creatures the monarch controls"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Kor Castigator", "oracle_text": "This creature can't be blocked by Eldrazi Scions.", "type_line": "Creature — Kor Wizard Ally", "mana_cost": "{1}{W}", "cmc": 2.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Kor Castigator", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by eldrazi scions"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Pompous Gadabout", "oracle_text": "During your turn, this creature has hexproof.\nThis creature can't be blocked by creatures that don't have a name.", "type_line": "Creature — Human Citizen", "mana_cost": "{2}{G}", "cmc": 3.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Pompous Gadabout", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "during_your_turn_rider", "args": [], "layer": null}, "raw": "during your turn, this creature has hexproof"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by creatures that don't have a name"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Temple Thief", "oracle_text": "This creature can't be blocked by enchanted creatures or enchantment creatures.", "type_line": "Creature — Human Rogue", "mana_cost": "{1}{B}", "cmc": 2.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Temple Thief", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["unblockable"], "layer": null}, "raw": "this creature can't be blocked by enchanted creatures or enchantment creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func blockByGame(t *testing.T, name string, pow, tough int) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(blockByRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	gs := NewGameState(2, rand.New(rand.NewSource(31)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_blockers"
	atk := addBattlefieldWithAST(gs, 0, name, pow, tough, ast, "creature")
	setPermFlag(atk, flagAttacking, true)
	setAttackerDefender(atk, 1)
	return gs, atk
}

func blockByCheck(t *testing.T, gs *GameState, atk, b *Permanent, want bool) {
	t.Helper()
	gs.InvalidateCharacteristicsCache()
	if got := canBlockGS(gs, atk, b); got != want {
		t.Errorf("%s blocked by %s: legal=%v, want %v", atk.Card.Name, b.Card.Name, got, want)
	}
}

func TestBlockedBy_KorCastigatorScions(t *testing.T) {
	gs, atk := blockByGame(t, "Kor Castigator", 3, 1)
	blockByCheck(t, gs, atk, addBattlefield(gs, 1, "Eldrazi Scion Token", 1, 1, "creature", "token", "eldrazi", "scion"), false)
	blockByCheck(t, gs, atk, addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear"), true)
}

func TestBlockedBy_AzureFleetAdmiralMonarch(t *testing.T) {
	gs, atk := blockByGame(t, "Azure Fleet Admiral", 3, 1)
	b := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	blockByCheck(t, gs, atk, b, true)
	BecomeMonarch(gs, 1)
	blockByCheck(t, gs, atk, b, false)
}

func TestBlockedBy_PompousGadaboutNameless(t *testing.T) {
	gs, atk := blockByGame(t, "Pompous Gadabout", 2, 2)
	named := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	blockByCheck(t, gs, atk, named, true)
	nameless := addBattlefield(gs, 1, "", 2, 2, "creature")
	blockByCheck(t, gs, atk, nameless, false)
}

func TestBlockedBy_TempleThiefEnchanted(t *testing.T) {
	gs, atk := blockByGame(t, "Temple Thief", 2, 2)
	b := addBattlefield(gs, 1, "Grizzly Bears", 2, 2, "creature", "bear")
	blockByCheck(t, gs, atk, b, true)
	aura := addBattlefield(gs, 1, "Rancor", 0, 0, "enchantment", "aura")
	aura.AttachedTo = b
	blockByCheck(t, gs, atk, b, false)
	blockByCheck(t, gs, atk, addBattlefield(gs, 1, "Nyx Bear", 2, 2, "enchantment", "creature", "bear"), false)
}

func TestBlockedBy_ArcticFoxesSnowLand(t *testing.T) {
	gs, atk := blockByGame(t, "Arctic Foxes", 1, 1)
	big := addBattlefield(gs, 1, "Hill Giant", 3, 3, "creature", "giant")
	small := addBattlefield(gs, 1, "Llanowar Elves", 1, 1, "creature", "elf")
	blockByCheck(t, gs, atk, big, true)
	addBattlefield(gs, 1, "Snow-Covered Forest", 0, 0, "snow", "land", "forest")
	blockByCheck(t, gs, atk, big, false)
	blockByCheck(t, gs, atk, small, true)
}
