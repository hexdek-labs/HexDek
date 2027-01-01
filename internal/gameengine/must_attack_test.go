package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Attack requirements nothing read: "target creature attacks this turn if
// able" (Into the Fray, exported must_attack) and "this creature attacks
// each combat if able" (Bloodrock Cyclops, a static). Rows from a candidate
// export of main; 4 seats.
const mustAttackRows = `
{"name": "Bloodrock Cyclops", "oracle_text": "This creature attacks each combat if able.", "type_line": "Creature — Cyclops", "mana_cost": "{2}{R}", "cmc": 3.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Bloodrock Cyclops", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "attacks_each_combat", "args": [], "layer": null}, "raw": "this creature attacks each combat if able"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Into the Fray", "oracle_text": "Target creature attacks this turn if able.\nSplice onto Arcane {R} (As you cast an Arcane spell, you may reveal this card from your hand and pay its splice cost. If you do, add this card's effects to that spell.)", "type_line": "Instant — Arcane", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Into the Fray", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "must_attack", "args": ["eot"], "layer": null}], "layer": null}, "raw": "target creature attacks this turn if able"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "keyword_splice_arcane", "args": ["{r}"], "layer": null}, "raw": "splice onto arcane {r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func mustAttackAST(t *testing.T, name string) *Card {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(mustAttackRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("no row for %s", name)
	}
	return &Card{Name: name, AST: ast}
}

// Into the Fray on seat 1's turn: seat 1's creature must attack this turn,
// and only this turn.
func TestMustAttack_IntoTheFray(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1401)), nil)
	gs.Active, gs.Phase, gs.Step = 1, "main", "precombat_main"
	ogre := addBattlefield(gs, 1, "Gray Ogre", 2, 2, "creature")
	card := mustAttackAST(t, "Into the Fray")
	card.Owner, card.Types = 0, []string{"instant"}
	PushStackItem(gs, &StackItem{Controller: 0, Card: card, Kind: "spell", Effect: CollectSpellEffectOf(card),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: ogre, Seat: 1}}})
	ResolveStackTop(gs)
	if !MustAttackIfAble(gs, ogre) {
		t.Fatal("the Ogre must attack this turn")
	}
	gs.Turn++
	if MustAttackIfAble(gs, ogre) {
		t.Fatal("only this turn")
	}
}

// Sibling: Bloodrock Cyclops's static.
func TestMustAttack_BloodrockCyclops(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(1402)), nil)
	gs.Active = 0
	cy := addBattlefield(gs, 0, "Bloodrock Cyclops", 3, 3, "creature")
	cy.Card.AST = mustAttackAST(t, "Bloodrock Cyclops").AST
	if !MustAttackIfAble(gs, cy) {
		t.Fatal("the Cyclops attacks each combat if able")
	}
	gs.Active = 1
	if MustAttackIfAble(gs, cy) {
		t.Fatal("only on its controller's turn")
	}
}
