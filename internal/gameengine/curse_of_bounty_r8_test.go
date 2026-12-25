package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r8 g701 #96-#102: Curse of Bounty was cast with player_targets=[],
// entered unattached and was put into the graveyard by the SBA
// (aura_illegal_attach). Its AST is a single "<long-tail:curse_of_bounty>"
// node with no Enchant player keyword, so it wasn't recognised as a player
// Aura. Row is the verbatim prod ast_dataset.jsonl entry.
const curseOfBountyRow = `{"name": "Curse of Bounty", "oracle_text": "Enchant player\nWhenever enchanted player is attacked, untap all nonland permanents you control. Each opponent attacking that player untaps all nonland permanents they control.", "type_line": "Enchantment — Aura Curse", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Curse of Bounty", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["curse_of_bounty"], "layer": null}, "raw": "<long-tail:curse_of_bounty>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func TestCurseOfBounty_EntersAttachedToAPlayer(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(curseOfBountyRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Curse of Bounty")
	gs := newTestGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	c := &Card{Name: "Curse of Bounty", Owner: 0, AST: ast, Types: []string{"enchantment", "aura", "curse"},
		TypeLine: "Enchantment — Aura Curse", CMC: 2, Colors: []string{"G"}, ManaCostString: "{1}{G}"}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, c)
	AddMana(gs, gs.Seats[0], "G", 2, "probe")
	if err := CastSpell(gs, 0, c, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	DrainStack(gs)
	StateBasedActions(gs)
	var aura *Permanent
	for _, p := range gs.Seats[0].Battlefield {
		if p.Card == c {
			aura = p
		}
	}
	if aura == nil {
		t.Fatal("Curse of Bounty is not on the battlefield")
	}
	if _, ok := EnchantedPlayer(gs, aura); !ok {
		t.Fatal("Curse of Bounty entered attached to no player")
	}
}
