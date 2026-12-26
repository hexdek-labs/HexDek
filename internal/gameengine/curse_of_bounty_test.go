package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Curse of Bounty ("Whenever enchanted player is attacked, untap all
// nonland permanents you control. Each opponent attacking that player
// untaps all nonland permanents they control.") exported as a bare
// <long-tail:curse_of_bounty> placeholder with no handler, so its untap
// trigger never happened (astload curse_attacked_untap.go). Row is the
// verbatim prod entry.
const curseOfBountyUntapRow = `{"name": "Curse of Bounty", "oracle_text": "Enchant player\nWhenever enchanted player is attacked, untap all nonland permanents you control. Each opponent attacking that player untaps all nonland permanents they control.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Bounty", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["curse_of_bounty"], "layer": null}, "raw": "<long-tail:curse_of_bounty>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCurseOfBounty_UntapsCurseControllerAndAttacker(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(curseOfBountyUntapRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Curse of Bounty")
	if !ok {
		t.Fatal("no Curse of Bounty row")
	}
	gs := NewGameState(4, rand.New(rand.NewSource(16)), nil)
	gs.Turn, gs.Active = 9, 0
	gs.Phase, gs.Step = "combat", "declare_attackers"
	curse := addCreature(gs, 2, "Curse of Bounty", 0, 0)
	curse.Card.Types = []string{"enchantment", "aura", "curse"}
	curse.Card.AST = ast
	attachAuraToPlayer(gs, curse, 1)

	mineRock := addBattlefield(gs, 2, "Mind Stone", 0, 0, "artifact")
	mineBear := addBattlefield(gs, 2, "Elk", 3, 3, "creature")
	mineLand := addBasicLand(gs, 2, "forest", "Forest")
	atkRock := addBattlefield(gs, 0, "Arcane Signet", 0, 0, "artifact")
	atkLand := addBasicLand(gs, 0, "mountain", "Mountain")
	other := addBattlefield(gs, 3, "Bystander", 2, 2, "creature")
	for _, p := range []*Permanent{mineRock, mineBear, mineLand, atkRock, atkLand, other} {
		p.Tapped = true
	}
	atk := addCreature(gs, 0, "Grizzly Bears", 2, 2)
	atk.Tapped = true
	setAttackerDefender(atk, 1)
	fireClassifiedAttackTriggers(gs, 0, []*Permanent{atk}, map[*Permanent]struct{}{atk: {}})
	DrainStack(gs)

	for _, p := range []*Permanent{mineRock, mineBear} {
		if p.Tapped {
			t.Errorf("the Curse controller's %s stayed tapped", p.Card.Name)
		}
	}
	if atkRock.Tapped {
		t.Error("the attacking opponent's Arcane Signet stayed tapped (each attacking opponent untaps too)")
	}
	if !mineLand.Tapped || !atkLand.Tapped {
		t.Error("a land was untapped (the Curse untaps nonland permanents only)")
	}
	if !other.Tapped {
		t.Error("a player who did not attack the enchanted player untapped")
	}
}
