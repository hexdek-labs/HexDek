package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// Verbatim CI-sample row.
const supremeVerdictRow = `{"name": "Supreme Verdict", "oracle_text": "This spell can't be countered.\nDestroy all creatures.", "type_line": "Sorcery", "mana_cost": "{1}{W}{W}{U}", "cmc": 4.0, "colors": ["U", "W"], "ast": {"__ast_type__": "CardAST", "name": "Supreme Verdict", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "restriction", "args": ["uncounterable"], "layer": null}, "raw": "this spell can't be countered"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Destroy", "kind": "destroy", "target": {"__ast_type__": "Filter", "base": "creature", "quantifier": "all", "count": null, "targeted": false, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}}], "layer": null}, "raw": "destroy all creatures"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func supremeVerdictCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(supremeVerdictRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, _ := corpus.Get("Supreme Verdict")
	return &Card{Name: "Supreme Verdict", Owner: 0, Types: []string{"sorcery"}, AST: ast}
}

// "This spell can't be countered" is exported as Static{restriction
// ["uncounterable"]} (81 corpus cards). spellCannotBeCountered only read a
// parsed_tail, and per-card counterspells set Countered directly without
// asking, so Counterspell countered Supreme Verdict. A counter effect now
// does nothing to such a spell (CR 101.2) wherever it was flagged.

func uncounterableSpell(name string, body gameast.Effect) *Card {
	return &Card{Name: name, Owner: 0, Types: []string{"sorcery"}, AST: &gameast.CardAST{Name: name, Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "restriction", Args: []interface{}{"uncounterable"}}, Raw: "this spell can't be countered"},
		&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{body}}},
	}}}
}

func pushUncounterableItem(gs *GameState, c *Card) *StackItem {
	item := &StackItem{Card: c, Controller: 0, Kind: "spell", Effect: collectSpellEffect(c)}
	PushStackItem(gs, item)
	return item
}

func TestCantBeCountered_SupremeVerdictFlaggedCounteredStillResolves(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(21)), nil)
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	verdict := supremeVerdictCard(t)
	item := pushUncounterableItem(gs, verdict)
	if !spellCannotBeCountered(item) {
		t.Fatalf("Supreme Verdict's restriction static should make it uncounterable")
	}
	item.Countered = true // what a per-card Counterspell does
	ResolveStackTop(gs)
	StateBasedActions(gs)
	if onBattlefield(gs, wurm) {
		t.Fatalf("Supreme Verdict should resolve and destroy Craw Wurm despite the counter")
	}
	if !cardIn(gs.Seats[0].Graveyard, verdict) {
		t.Fatalf("Supreme Verdict should be in the graveyard after resolving")
	}
}

// Sibling (not on the benchmark): Abrupt Decay against the generic
// "counter target spell" resolver.
func TestCantBeCountered_AbruptDecayGenericCounterBlocked(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(21)), nil)
	ring := addBattlefield(gs, 2, "Sol Ring", 0, 0, "artifact")
	decay := uncounterableSpell("Abrupt Decay", &gameast.Destroy{Target: gameast.Filter{Base: "permanent", Quantifier: "one", Targeted: true}})
	decay.Types = []string{"instant"}
	item := pushUncounterableItem(gs, decay)
	item.Targets = []Target{{Kind: TargetKindPermanent, Permanent: ring, Seat: 2}}
	if ResolveCounterSpellGeneric(gs, 3, &gameast.CounterSpell{Target: gameast.Filter{Base: "spell"}}) {
		t.Fatalf("a generic counter should not counter Abrupt Decay")
	}
	if item.Countered {
		t.Fatalf("Abrupt Decay should not be flagged countered")
	}
}

// A spell without the restriction is still countered.
func TestCantBeCountered_PlainSpellStillCountered(t *testing.T) {
	gs := NewGameState(4, rand.New(rand.NewSource(21)), nil)
	wurm := addBattlefield(gs, 1, "Craw Wurm", 6, 4, "creature")
	wrath := &Card{Name: "Wrath of God", Owner: 0, Types: []string{"sorcery"}, AST: &gameast.CardAST{Name: "Wrath of God", Abilities: []gameast.Ability{
		&gameast.Static{Modification: &gameast.Modification{ModKind: "typed_spell_effect", Args: []interface{}{&gameast.Destroy{Target: gameast.Filter{Base: "creature", Quantifier: "all"}}}}},
	}}}
	item := pushUncounterableItem(gs, wrath)
	item.Countered = true
	ResolveStackTop(gs)
	StateBasedActions(gs)
	if !onBattlefield(gs, wurm) {
		t.Fatalf("a countered Wrath of God should not destroy Craw Wurm")
	}
}
