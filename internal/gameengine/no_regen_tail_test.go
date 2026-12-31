package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// "Destroy target creature. It can't be regenerated." (Terminate): the
// sentence exports as a no_regen_tail_it static that the generic destroy
// ignored, so a regeneration shield saved the creature. Rows are verbatim.
const noRegenRows = `{"name": "Terminate", "oracle_text": "Destroy target creature. It can't be regenerated.", "type_line": "Instant", "mana_cost": "{B}{R}", "cmc": 2.0, "colors": ["B", "R"], "ast": {"__ast_type__": "CardAST", "name": "Terminate", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail_it", "args": [], "layer": null}, "raw": "it can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Murder", "oracle_text": "Destroy target creature.", "type_line": "Instant", "mana_cost": "{1}{B}{B}", "cmc": 3.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Murder", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target creature"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "Putrefy", "oracle_text": "Destroy target artifact or creature. It can't be regenerated.", "type_line": "Instant", "mana_cost": "{1}{B}{G}", "cmc": 3.0, "colors": ["B", "G"], "ast": {"__ast_type__": "CardAST", "name": "Putrefy", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact or creature"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "no_regen_tail_it", "args": [], "layer": null}, "raw": "it can't be regenerated"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func noRegenCast(t *testing.T, name string, victimTypes ...string) (*GameState, *Permanent) {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(noRegenRows))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	gs := NewGameState(4, rand.New(rand.NewSource(701)), nil)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	victim := addBattlefield(gs, 3, "Drudge Skeletons", 1, 1, victimTypes...)
	victim.Flags["regeneration_shield"] = 1
	spell := &Card{Name: name, Owner: 0, Types: []string{"instant"}, AST: ast}
	PushStackItem(gs, &StackItem{Card: spell, Controller: 0, Kind: "spell", Effect: collectSpellEffect(spell),
		Targets: []Target{{Kind: TargetKindPermanent, Permanent: victim, Seat: 3}}})
	ResolveStackTop(gs)
	StateBasedActions(gs)
	return gs, victim
}

func TestNoRegen_TerminateIgnoresShield(t *testing.T) {
	gs, victim := noRegenCast(t, "Terminate", "creature")
	if onBattlefield(gs, victim) {
		t.Fatalf("Terminate: the creature can't be regenerated and should die")
	}
}

// Sibling (not on the benchmark): Putrefy on an artifact creature.
func TestNoRegen_PutrefyIgnoresShield(t *testing.T) {
	gs, victim := noRegenCast(t, "Putrefy", "artifact", "creature")
	if onBattlefield(gs, victim) {
		t.Fatalf("Putrefy: the creature can't be regenerated and should die")
	}
}

// A plain destroy still lets the shield work.
func TestNoRegen_MurderRespectsShield(t *testing.T) {
	gs, victim := noRegenCast(t, "Murder", "creature")
	if !onBattlefield(gs, victim) || !victim.Tapped {
		t.Fatalf("Murder: the regeneration shield should save (and tap) the creature")
	}
}
