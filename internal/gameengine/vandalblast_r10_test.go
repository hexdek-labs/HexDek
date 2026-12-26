package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r10 g905: Vandalblast ("Destroy target artifact you don't
// control") was aimed at Boros Signet and destroyed Arcane Signet. The
// export dropped "you don't control", so the caster's own artifacts were
// legal targets and the resolution-time pick could land on one. Row is the
// verbatim prod ast_dataset.jsonl entry.
const vandalblastRow = `
{"name": "Vandalblast", "oracle_text": "Destroy target artifact you don't control.\nOverload {4}{R} (You may cast this spell for its overload cost. If you do, change \"target\" in its text to \"each.\")", "type_line": "Sorcery", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Vandalblast", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact you don't control"}, {"__ast_type__": "Keyword", "name": "overload", "args": ["{4}{r}"], "raw": "overload {4}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func vandalblastGame(t *testing.T) (*GameState, *Card, *Permanent, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(vandalblastRow)))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Vandalblast")
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active = 5, 2
	gs.Phase, gs.Step = "main", "precombat_main"
	own := addBattlefield(gs, 2, "Arcane Signet", 0, 0, "artifact")
	own.Card.CMC = 2
	theirs := addBattlefield(gs, 1, "Boros Signet", 0, 0, "artifact")
	theirs.Card.CMC = 2
	card := &Card{Name: "Vandalblast", Owner: 2, Types: []string{"sorcery"}, Colors: []string{"R"}, CMC: 1, AST: ast}
	return gs, card, own, theirs
}

func TestVandalblast_NeverDestroysItsCastersArtifact(t *testing.T) {
	gs, card, own, theirs := vandalblastGame(t)
	gs.Stack = append(gs.Stack, &StackItem{ID: 1, Controller: 2, Card: card, Effect: collectSpellEffect(card)})
	ResolveStackTop(gs)
	if !permanentOnBattlefield(gs, own) {
		t.Fatal("Vandalblast destroyed its caster's own artifact")
	}
	if permanentOnBattlefield(gs, theirs) {
		t.Fatal("Vandalblast didn't destroy the opponent's artifact")
	}
}

func TestVandalblast_OnlyOwnArtifactsMeansNoLegalTarget(t *testing.T) {
	gs, card, _, theirs := vandalblastGame(t)
	gs.removePermanent(theirs)
	if requiredCastTargetsExist(gs, 2, card, collectSpellEffect(card)) {
		t.Fatal("Vandalblast has a legal target when only its caster controls an artifact")
	}
}
