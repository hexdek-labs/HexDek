package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g905: Unlicensed Disintegration ("Destroy target creature. If
// you control an artifact, Unlicensed Disintegration deals 3 damage to
// that creature's controller.") destroyed the creature while its caster
// controlled Arcane Signet, and the 3 damage never happened: the
// "if you control an artifact" sentence was dropped from the spell body.
// Row is the verbatim prod ast_dataset.jsonl entry.
const unlicensedDisintegrationRow = `
{"name": "Unlicensed Disintegration", "oracle_text": "Destroy target creature. If you control an artifact, Unlicensed Disintegration deals 3 damage to that creature's controller.", "type_line": "Instant", "mana_cost": "{1}{B}{R}", "cmc": 3.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Unlicensed Disintegration", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": [{"__ast_type__": "Modification", "kind": "controls_permanent_type", "args": ["artifact"], "layer": null}, "~ deals 3 damage to that creature's controller"], "layer": null}, "raw": "if you control an artifact, ~ deals 3 damage to that creature's controller"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func unlicensedDisintegration(t *testing.T, withArtifact bool) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(unlicensedDisintegrationRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Unlicensed Disintegration")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	for _, s := range gs.Seats {
		s.Life = 40
	}
	if withArtifact {
		addBattlefield(gs, 2, "Arcane Signet", 0, 0, "artifact")
	}
	victim := addBattlefield(gs, 1, "Tireless Provisioner", 3, 2, "creature", "elf", "scout")
	card := &Card{Name: "Unlicensed Disintegration", Owner: 2, Types: []string{"instant"}, CMC: 3, AST: ast}
	gs.Stack = append(gs.Stack, &StackItem{
		ID: 1, Controller: 2, Card: card, Effect: collectSpellEffect(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 1}},
	})
	ResolveStackTop(gs)
	return gs, victim
}

func TestUnlicensedDisintegration_DamagesTheDestroyedCreaturesController(t *testing.T) {
	gs, victim := unlicensedDisintegration(t, true)
	if permanentOnBattlefield(gs, victim) {
		t.Fatal("the target creature was not destroyed")
	}
	for i, s := range gs.Seats {
		want := 40
		if i == 1 {
			want = 37
		}
		if s.Life != want {
			t.Fatalf("seat %d at %d life, want %d", i, s.Life, want)
		}
	}
}

func TestUnlicensedDisintegration_NoArtifactNoDamage(t *testing.T) {
	gs, victim := unlicensedDisintegration(t, false)
	if permanentOnBattlefield(gs, victim) {
		t.Fatal("the target creature was not destroyed")
	}
	for i, s := range gs.Seats {
		if s.Life != 40 {
			t.Fatalf("seat %d at %d life with no artifact, want 40", i, s.Life)
		}
	}
}
