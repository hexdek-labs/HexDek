package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Tape r11 g1004 #2091/#2216: Life from the Loam ("Return up to three
// target land cards from your graveyard to your hand") returned a creature
// card; g1002 #1927: Myr Retriever ("When this creature dies, return
// another target artifact card from your graveyard to your hand") returned
// itself. The Recurse query had lost its type, count and "another"
// (astload recurse_query.go). Rows are verbatim prod entries.
const recurseQueryRows = `
{"name": "Sanguine Indulgence", "oracle_text": "This spell costs {3} less to cast if you've gained 3 or more life this turn.\nReturn up to two target creature cards from your graveyard to your hand.", "type_line": "Sorcery", "mana_cost": "{3}{B}", "cmc": 4.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "Sanguine Indulgence", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "this_spell_colored_cost_reduce", "args": ["{3}", "if you've gained 3 or more life this turn"], "layer": null}, "raw": "this spell costs {3} less to cast if you've gained 3 or more life this turn"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}], "layer": null}, "raw": "return up to two target creature cards from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Life from the Loam", "oracle_text": "Return up to three target land cards from your graveyard to your hand.\nDredge 3 (If you would draw a card, you may mill three cards instead. If you do, return this card from your graveyard to your hand.)", "type_line": "Sorcery", "mana_cost": "{1}{G}", "cmc": 2.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Life from the Loam", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "card", "quantifier": "up_to_n", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}], "layer": null}, "raw": "return up to three target land cards from your graveyard to your hand"}, {"__ast_type__": "Keyword", "name": "dredge", "args": [3], "raw": "dredge 3"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Myr Retriever", "oracle_text": "When this creature dies, return another target artifact card from your graveyard to your hand.", "type_line": "Artifact Creature — Myr", "mana_cost": "{2}", "cmc": 2.0, "colors": [], "ast": {"__ast_type__": "CardAST", "name": "Myr Retriever", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "die", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Recurse", "kind": "recurse", "query": {"__ast_type__": "Filter", "base": "artifact", "quantifier": "one", "count": null, "targeted": true, "you_control": false, "opponent_controls": false, "nontoken": false, "creature_types": [], "color_filter": [], "color_exclude": [], "mana_value_op": null, "mana_value": null, "extra": []}, "from_zone": "your_graveyard", "destination": "hand"}, "intervening_if": null, "timing_restriction": null, "raw": "when this creature dies, return another target artifact card from your graveyard to your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
`

func recurseQueryAST(t *testing.T, name string) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(strings.TrimSpace(recurseQueryRows)))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("no AST row for %q", name)
	}
	return &Card{Name: name, Owner: 0, AST: ast}
}

func recurseHandHas(gs *GameState, seat int, name string) bool {
	for _, c := range gs.Seats[seat].Hand {
		if c.Name == name {
			return true
		}
	}
	return false
}

func TestRecurseQuery_LifeFromTheLoamReturnsUpToThreeLands(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	loam := recurseQueryAST(t, "Life from the Loam")
	loam.Types = []string{"sorcery"}
	loam.ManaCostString, loam.CMC, loam.Colors = "{1}{G}", 2, []string{"G"}
	gy := &gs.Seats[0].Graveyard
	*gy = append(*gy, &Card{Name: "Defiler of Souls", Owner: 0, Types: []string{"creature"}})
	for _, n := range []string{"Forest", "Island", "Swamp", "Mountain"} {
		*gy = append(*gy, &Card{Name: n, Owner: 0, Types: []string{"basic", "land", strings.ToLower(n)}})
	}
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, loam)
	AddMana(gs, gs.Seats[0], "G", 1, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, loam, nil); err != nil {
		t.Fatal(err)
	}
	if recurseHandHas(gs, 0, "Defiler of Souls") {
		t.Error("Life from the Loam returned a creature card")
	}
	lands := 0
	for _, c := range gs.Seats[0].Hand {
		if cardHasType(c, "land") {
			lands++
		}
	}
	if lands != 3 {
		t.Errorf("Life from the Loam returned %d land cards, want 3", lands)
	}
}

func TestRecurseQuery_MyrRetrieverDoesNotReturnItself(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Grizzly Bears", Owner: 0, Types: []string{"creature"}})
	retriever := addBattlefield(gs, 0, "Myr Retriever", 1, 1, "artifact", "creature")
	retriever.Card.AST = recurseQueryAST(t, "Myr Retriever").AST
	DestroyPermanent(gs, retriever, nil)
	DrainStack(gs)
	if recurseHandHas(gs, 0, "Myr Retriever") {
		t.Fatal("Myr Retriever returned itself (\"another target artifact card\")")
	}
	if len(gs.Seats[0].Hand) != 0 {
		t.Fatalf("hand %d, want 0 (no other artifact card in the graveyard)", len(gs.Seats[0].Hand))
	}
}

func TestRecurseQuery_MyrRetrieverReturnsAnotherArtifact(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 9, 0, "main", "precombat_main"
	retriever := addBattlefield(gs, 0, "Myr Retriever", 1, 1, "artifact", "creature")
	retriever.Card.AST = recurseQueryAST(t, "Myr Retriever").AST
	gs.Seats[0].Graveyard = append(gs.Seats[0].Graveyard, &Card{Name: "Sol Ring", Owner: 0, Types: []string{"artifact"}})
	DestroyPermanent(gs, retriever, nil)
	DrainStack(gs)
	if !recurseHandHas(gs, 0, "Sol Ring") || recurseHandHas(gs, 0, "Myr Retriever") {
		t.Fatalf("hand %v, want just Sol Ring", gs.Seats[0].Hand)
	}
}
