package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r10 g904: Noxious Ghoul's "all non-Zombie creatures get -1/-1
// until end of turn" resolved as an untyped residual and did nothing; a
// 1/1 Gremlin token survived. Row is the verbatim prod ast_dataset.jsonl
// entry.
const noxiousGhoulRow = `
{"name": "Noxious Ghoul", "oracle_text": "Whenever this creature or another Zombie enters, all non-Zombie creatures get -1/-1 until end of turn.", "type_line": "Creature — Zombie", "mana_cost": "{3}{B}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Noxious Ghoul", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb_or_another", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "untyped_effect", "args": ["all non-zombie creatures get -1/-1 until end of turn"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "whenever this creature or another zombie enters, all non-zombie creatures get -1/-1 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func TestNoxiousGhoul_ShrinksEveryNonZombie(t *testing.T) {
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(noxiousGhoulRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Noxious Ghoul")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	ghoul := addBattlefield(gs, 2, "Noxious Ghoul", 3, 3, "creature", "zombie")
	ghoul.Card.AST = ast
	gremlin := addBattlefield(gs, 1, "Gremlin", 1, 1, "creature", "gremlin")
	zombie := addBattlefield(gs, 0, "Walking Corpse", 2, 2, "creature", "zombie")
	bear := addBattlefield(gs, 3, "Grizzly Bears", 2, 2, "creature", "bear")
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			PushTriggeredAbilityNode(gs, ghoul, tr)
		}
	}
	DrainStack(gs)
	StateBasedActions(gs)
	if permanentOnBattlefield(gs, gremlin) {
		t.Fatal("the 1/1 non-Zombie survived -1/-1")
	}
	if bear.Power() != 1 || bear.Toughness() != 1 {
		t.Fatalf("Grizzly Bears is %d/%d, want 1/1", bear.Power(), bear.Toughness())
	}
	if zombie.Power() != 2 || zombie.Toughness() != 2 {
		t.Fatalf("a Zombie got the -1/-1 (%d/%d)", zombie.Power(), zombie.Toughness())
	}
	if ghoul.Power() != 3 {
		t.Fatalf("Noxious Ghoul (a Zombie) got the -1/-1 (%d)", ghoul.Power())
	}
}
