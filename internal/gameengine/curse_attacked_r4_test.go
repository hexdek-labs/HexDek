package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r4 g301: "Whenever enchanted player is attacked, ..." Curses never
// triggered (Curse of Verbosity, attacked four times). Row is the verbatim
// prod ast_dataset.jsonl entry for Curse of Opulence ("Whenever enchanted
// player is attacked, create a Gold token. Each opponent attacking that
// player does the same.").
const curseOfOpulenceRow = `
{"name": "Curse of Opulence", "oracle_text": "Enchant player\nWhenever enchanted player is attacked, create a Gold token. Each opponent attacking that player does the same. (A Gold token is an artifact with \"Sacrifice this token: Add one mana of any color.\")", "type_line": "Enchantment — Aura Curse", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Opulence", "abilities": [{"__ast_type__": "Keyword", "name": "enchant player", "args": [], "raw": "enchant player"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "enchanted_player_attacked", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "CreateToken", "kind": "create_token", "count": 1, "pt": null, "types": ["gold", "artifact", "token"], "color": [], "keywords": [], "is_copy_of": null, "legendary": false, "tapped": false}, "intervening_if": null, "timing_restriction": null, "raw": "whenever enchanted player is attacked, create a gold token"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["each opp attacking that player does the same"], "layer": null}], "layer": null}, "raw": "each opponent attacking that player does the same"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func golds(gs *GameState, seat int) int {
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p.IsToken() && cardHasType(p.Card, "gold") {
			n++
		}
	}
	return n
}

func curseGame(t *testing.T) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(curseOfOpulenceRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Curse of Opulence")
	if !ok {
		t.Fatal("no AST row")
	}
	gs := NewGameState(3, rand.New(rand.NewSource(16)), nil)
	gs.Turn, gs.Active = 5, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	curse := addCreature(gs, 2, "Curse of Opulence", 0, 0)
	curse.Card.Types = []string{"enchantment", "aura", "curse"}
	curse.Card.AST = ast
	attachAuraToPlayer(gs, curse, 1)
	return gs, curse
}

func TestCurseOfOpulence_EnchantedPlayerAttacked(t *testing.T) {
	gs, _ := curseGame(t)
	atk := addCreature(gs, 0, "Grizzly Bears", 2, 2)
	setAttackerDefender(atk, 1)
	declared := []*Permanent{atk}
	fireClassifiedAttackTriggers(gs, 0, declared, map[*Permanent]struct{}{atk: {}})
	DrainStack(gs)
	if got := golds(gs, 2); got != 1 {
		t.Fatalf("Curse controller has %d Gold tokens after the enchanted player was attacked, want 1", got)
	}
	if got := golds(gs, 0); got != 1 {
		t.Fatalf("the attacking opponent has %d Gold tokens, want 1 (does the same)", got)
	}
}

func TestCurseOfOpulence_OtherPlayerAttackedDoesNothing(t *testing.T) {
	gs, _ := curseGame(t)
	atk := addCreature(gs, 0, "Grizzly Bears", 2, 2)
	setAttackerDefender(atk, 2)
	fireClassifiedAttackTriggers(gs, 0, []*Permanent{atk}, map[*Permanent]struct{}{atk: {}})
	DrainStack(gs)
	if got := golds(gs, 2) + golds(gs, 0); got != 0 {
		t.Fatalf("%d Gold tokens when the enchanted player was not attacked, want 0", got)
	}
}
