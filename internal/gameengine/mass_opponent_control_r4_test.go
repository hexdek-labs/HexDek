package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r4 (g305): Ruinous Ultimatum ("Destroy all nonland permanents your
// opponents control") also destroyed its caster's whole board. The
// exporter drops "your opponents control" from an all/each subject; the
// loader now restores it. Rows are verbatim prod ast_dataset.jsonl entries.
const massOppRows = `
{"name": "Ruinous Ultimatum", "oracle_text": "Destroy all nonland permanents your opponents control.", "type_line": "Sorcery", "mana_cost": "{R}{R}{W}{W}{W}{B}{B}", "cmc": 7.0, "colors": ["B", "R", "W"], "ast": {"__ast_type__": "CardAST", "name": "Ruinous Ultimatum", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "permanent", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": ["non-land"]}}], "layer": null}, "raw": "destroy all nonland permanents your opponents control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Bond of Discipline", "oracle_text": "Tap all creatures your opponents control. Creatures you control gain lifelink until end of turn.", "type_line": "Sorcery", "mana_cost": "{4}{W}", "cmc": 5.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "Bond of Discipline", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "tap all creatures your opponents control"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "creatures_gain_keyword_eot", "args": ["lifelink"], "layer": "6"}, "raw": "creatures you control gain lifelink until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Blazing Volley", "oracle_text": "Blazing Volley deals 1 damage to each creature your opponents control.", "type_line": "Sorcery", "mana_cost": "{R}", "cmc": 1.0, "colors": ["R"], "ast": {"__ast_type__": "CardAST", "name": "Blazing Volley", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Damage", "kind": "damage", "amount": 1, "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "each", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "divided": false}], "layer": null}, "raw": "~ deals 1 damage to each creature your opponents control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Thoughtweft Gambit", "oracle_text": "Tap all creatures your opponents control and untap all creatures you control.", "type_line": "Instant", "mana_cost": "{4}{W/U}{W/U}", "cmc": 6.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Thoughtweft Gambit", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Sequence", "kind": "sequence", "items": [{"__ast_type__": "TapEffect", "kind": "tap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}, {"__ast_type__": "UntapEffect", "kind": "untap", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": true, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}]}], "layer": null}, "raw": "tap all creatures your opponents control and untap all creatures you control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func massOppSpell(t *testing.T, name string) gameast.Effect {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(massOppRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "typed_spell_effect" {
			if eff, ok := st.Modification.Args[0].(gameast.Effect); ok {
				return eff
			}
		}
	}
	t.Fatalf("%s: no spell effect", name)
	return nil
}

func massOppGame() *GameState {
	gs := NewGameState(3, rand.New(rand.NewSource(5)), nil)
	gs.Turn, gs.Active = 4, 0
	gs.Phase, gs.Step = "main", "precombat_main"
	return gs
}

func massOppResolve(gs *GameState, name string, eff gameast.Effect) {
	src := &Permanent{Card: &Card{Name: name, Owner: 0, Types: []string{"sorcery"}}, Controller: 0, Owner: 0, Flags: map[string]int{}}
	ResolveEffect(gs, src, eff)
	DrainStack(gs)
}

func massOppOnBattlefield(gs *GameState, p *Permanent) bool {
	for _, s := range gs.Seats {
		for _, q := range s.Battlefield {
			if q == p {
				return true
			}
		}
	}
	return false
}

func TestMassOpponentControl_RuinousUltimatumSparesCaster(t *testing.T) {
	gs := massOppGame()
	eff := massOppSpell(t, "Ruinous Ultimatum")
	mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	myRelic := addBattlefield(gs, 0, "My Relic", 0, 0, "artifact")
	myLand := addBattlefield(gs, 0, "My Forest", 0, 0, "land")
	opp1 := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	opp2 := addBattlefield(gs, 2, "Opp Relic", 0, 0, "artifact")
	oppLand := addBattlefield(gs, 2, "Opp Forest", 0, 0, "land")
	massOppResolve(gs, "Ruinous Ultimatum", eff)
	if !massOppOnBattlefield(gs, mine) || !massOppOnBattlefield(gs, myRelic) || !massOppOnBattlefield(gs, myLand) {
		t.Error("Ruinous Ultimatum destroyed its caster's own permanents")
	}
	if massOppOnBattlefield(gs, opp1) || massOppOnBattlefield(gs, opp2) {
		t.Error("Ruinous Ultimatum left an opponent's nonland permanent")
	}
	if !massOppOnBattlefield(gs, oppLand) {
		t.Error("Ruinous Ultimatum destroyed a land")
	}
}

func TestMassOpponentControl_TapAndDamage(t *testing.T) {
	gs := massOppGame()
	mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	massOppResolve(gs, "Bond of Discipline", massOppSpell(t, "Bond of Discipline"))
	if mine.Tapped {
		t.Error("Bond of Discipline tapped its caster's creature")
	}
	if !opp.Tapped {
		t.Error("Bond of Discipline did not tap an opponent's creature")
	}

	gs = massOppGame()
	mine = addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	opp = addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	massOppResolve(gs, "Blazing Volley", massOppSpell(t, "Blazing Volley"))
	if mine.MarkedDamage != 0 {
		t.Errorf("Blazing Volley dealt %d damage to its caster's creature", mine.MarkedDamage)
	}
	if opp.MarkedDamage != 1 {
		t.Errorf("Blazing Volley dealt %d damage to an opponent's creature, want 1", opp.MarkedDamage)
	}
}

// Thoughtweft Gambit: "tap all creatures your opponents control and untap
// all creatures you control" — two mass filters, one already "you control".
func TestMassOpponentControl_ThoughtweftGambit(t *testing.T) {
	gs := massOppGame()
	mine := addBattlefield(gs, 0, "My Bear", 2, 2, "creature")
	mine.Tapped = true
	opp := addBattlefield(gs, 1, "Opp Bear", 2, 2, "creature")
	massOppResolve(gs, "Thoughtweft Gambit", massOppSpell(t, "Thoughtweft Gambit"))
	if mine.Tapped {
		t.Error("Thoughtweft Gambit left its caster's creature tapped")
	}
	if !opp.Tapped {
		t.Error("Thoughtweft Gambit did not tap an opponent's creature")
	}
}
