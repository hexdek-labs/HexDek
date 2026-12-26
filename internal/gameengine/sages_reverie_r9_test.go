package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r9 g802: Sage's Reverie ("When this Aura enters, draw a card for
// each Aura you control that's attached to a creature") drew 3 with only
// itself attached: the count read the controller's creatures. Row is the
// verbatim prod ast_dataset.jsonl entry.
const sagesReverieRow = `
{"name": "Sage's Reverie", "oracle_text": "Enchant creature\nWhen this Aura enters, draw a card for each Aura you control that's attached to a creature.\nEnchanted creature gets +1/+1 for each Aura you control that's attached to a creature.", "type_line": "Enchantment — Aura", "mana_cost": "{3}{W}", "cmc": 4.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Sage's Reverie", "abilities": [{"__ast_type__": "Keyword", "name": "enchant creature", "args": [], "raw": "enchant creature"}, {"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "etb", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "draw_per", "args": ["aura you control that's attached to a creature"], "layer": null}, "intervening_if": null, "timing_restriction": null, "raw": "when this aura enters, draw a card for each aura you control that's attached to a creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "aura_buff", "args": [1, 1], "layer": null}, "raw": "enchanted creature gets +1/+1 for each aura you control that's attached to a creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func sagesReverieDraws(t *testing.T, extraAuras int) int {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(sagesReverieRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Sage's Reverie")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	for i := 0; i < 10; i++ {
		addLibrary(gs, 2, "Island")
	}
	bear := addBattlefield(gs, 2, "Grizzly Bears", 2, 2, "creature")
	addBattlefield(gs, 2, "Runeclaw Bear", 2, 2, "creature")
	addBattlefield(gs, 2, "Wolf", 2, 2, "creature")
	for i := 0; i < extraAuras; i++ {
		a := addBattlefield(gs, 2, "Rancor", 0, 0, "enchantment", "aura")
		a.AttachedTo = bear
	}
	// An Aura attached to an opponent's creature isn't "you control".
	opp := addBattlefield(gs, 1, "Llanowar Elves", 1, 1, "creature")
	oa := addBattlefield(gs, 1, "Pacifism", 0, 0, "enchantment", "aura")
	oa.AttachedTo = opp
	sr := addBattlefield(gs, 2, "Sage's Reverie", 0, 0, "enchantment", "aura")
	sr.Card.AST = ast
	sr.AttachedTo = bear
	before := len(gs.Seats[2].Hand)
	for _, ab := range ast.Abilities {
		if tr, ok := ab.(*gameast.Triggered); ok {
			PushTriggeredAbilityNode(gs, sr, tr)
		}
	}
	DrainStack(gs)
	return len(gs.Seats[2].Hand) - before
}

func TestSagesReverie_DrawsPerAttachedAuraNotPerCreature(t *testing.T) {
	if n := sagesReverieDraws(t, 0); n != 1 {
		t.Fatalf("drew %d with one Aura attached, want 1", n)
	}
	if n := sagesReverieDraws(t, 1); n != 2 {
		t.Fatalf("drew %d with two Auras attached, want 2", n)
	}
}
