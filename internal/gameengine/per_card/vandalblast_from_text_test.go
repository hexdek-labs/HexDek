package per_card

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Vandalblast resolves from its own text (its per-card handler is gone).
// The handler checked "artifact" on the printed card, so under Mycosynth
// Lattice ("All permanents are artifacts") an overloaded Vandalblast
// destroyed nothing. Run here, with the per-card registry loaded, so the
// old handler would have been used. Rows are verbatim export entries.
const vandalblastRows = `
{"name": "Vandalblast", "oracle_text": "Destroy target artifact you don't control.\nOverload {4}{R} (You may cast this spell for its overload cost. If you do, change \"target\" in its text to \"each.\")", "type_line": "Sorcery", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Vandalblast", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact you don't control"}, {"__ast_type__": "Keyword", "name": "overload", "args": ["{4}{r}"], "raw": "overload {4}{r}"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Shatter", "oracle_text": "Destroy target artifact.", "type_line": "Instant", "mana_cost": "{1}{R}", "cmc": 2.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Shatter", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy target artifact"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Mycosynth Lattice", "oracle_text": "All permanents are artifacts in addition to their other types.\nAll cards that aren't on the battlefield, spells, and permanents are colorless.\nPlayers may spend mana as though it were mana of any color.", "type_line": "Artifact", "mana_cost": "{6}", "cmc": 6.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Mycosynth Lattice", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["mycosynth_lattice_all_artifacts"], "layer": null}, "raw": "<per-card:mycosynth_lattice_all_artifacts>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["mycosynth_lattice_all_colorless"], "layer": null}, "raw": "<per-card:mycosynth_lattice_all_colorless>"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "custom", "args": ["mycosynth_lattice_any_color_mana"], "layer": null}, "raw": "<per-card:mycosynth_lattice_any_color_mana>"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func vandalblastSetup(t *testing.T) (*gameengine.GameState, *astload.Corpus) {
	t.Helper()
	c, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(vandalblastRows)))
	if err != nil {
		t.Fatal(err)
	}
	gs := newGame(t, 4)
	gs.Active, gs.Phase, gs.Step = 0, "main", "precombat_main"
	lattice := addPerm(gs, 0, "Mycosynth Lattice", "artifact")
	lattice.Card.AST, _ = c.Get("Mycosynth Lattice")
	gameengine.RegisterContinuousEffectsForPermanent(gs, lattice)
	return gs, c
}

func vandalblastResolveItem(t *testing.T, gs *gameengine.GameState, c *astload.Corpus, name string, overload bool, targets []gameengine.Target) {
	t.Helper()
	ast, ok := c.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	card := &gameengine.Card{Name: name, Owner: 0, Types: []string{"sorcery"}, AST: ast}
	item := &gameengine.StackItem{Controller: 0, Card: card, Kind: "spell", Targets: targets,
		Effect: gameengine.CollectSpellEffectOf(card)}
	if overload {
		item.CostMeta = map[string]interface{}{"overloaded": true}
	}
	gameengine.PushStackItem(gs, item)
	gameengine.ResolveStackTop(gs)
	gameengine.StateBasedActions(gs)
}

func onBF(gs *gameengine.GameState, p *gameengine.Permanent) bool {
	for _, q := range gs.Seats[p.Controller].Battlefield {
		if q == p {
			return true
		}
	}
	return false
}

func TestVandalblastFromText_OverloadUnderLattice(t *testing.T) {
	gs, c := vandalblastSetup(t)
	forest := addPerm(gs, 1, "Forest", "land")
	wurm := addPerm(gs, 1, "Craw Wurm", "creature")
	study := addPerm(gs, 2, "Rhystic Study", "enchantment")
	own := addPerm(gs, 0, "Mountain", "land")
	vandalblastResolveItem(t, gs, c, "Vandalblast", true, nil)
	for _, p := range []*gameengine.Permanent{forest, wurm, study} {
		if onBF(gs, p) {
			t.Fatalf("every permanent is an artifact: %s should be destroyed", p.Card.Name)
		}
	}
	if !onBF(gs, own) {
		t.Fatal("its controller's permanents are spared")
	}
}

func TestVandalblastFromText_SingleTarget(t *testing.T) {
	gs, c := vandalblastSetup(t)
	ring := addPerm(gs, 2, "Sol Ring", "artifact")
	forge := addPerm(gs, 3, "Darksteel Forge", "artifact")
	vandalblastResolveItem(t, gs, c, "Vandalblast", false,
		[]gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: forge, Seat: 3}})
	if onBF(gs, forge) || !onBF(gs, ring) {
		t.Fatal("it destroys the announced artifact and nothing else")
	}
}

// Sibling (not on the benchmark): Shatter destroys a land under the Lattice.
func TestVandalblastFromText_ShatterUnderLattice(t *testing.T) {
	gs, c := vandalblastSetup(t)
	forest := addPerm(gs, 1, "Forest", "land")
	vandalblastResolveItem(t, gs, c, "Shatter", false,
		[]gameengine.Target{{Kind: gameengine.TargetKindPermanent, Permanent: forest, Seat: 1}})
	if onBF(gs, forest) {
		t.Fatal("the Forest is an artifact under Mycosynth Lattice")
	}
}
