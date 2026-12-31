package gameengine

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
)

// "Draw two cards, then proliferate" (Tezzeret's Gambit) was one residual
// sentence nothing ran; and a Saga that reached its final chapter without
// having entered through the ETB path was never sacrificed (CR 714.4 /
// 714.2d: its final chapter number is its greatest chapter). Rows are
// verbatim; four seats.
const sagaThenRows = `{"name": "The Eldest Reborn", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — Each opponent sacrifices a creature or planeswalker of their choice.\nII — Each opponent discards a card.\nIII — Put target creature or planeswalker card from a graveyard onto the battlefield under your control.", "type_line": "Enchantment — Saga", "mana_cost": "{4}{B}", "cmc": 5.0, "colors": ["B"], "ast": {"__ast_type__": "CardAST", "name": "The Eldest Reborn", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["I", "each opponent sacrifices a creature or planeswalker of their choice"], "layer": null}, "raw": "i - each opponent sacrifices a creature or planeswalker of their choice"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["II", "each opponent discards a card"], "layer": null}, "raw": "ii - each opponent discards a card"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "put target creature or planeswalker card from a graveyard onto the battlefield under your control"], "layer": null}, "raw": "iii - put target creature or planeswalker card from a graveyard onto the battlefield under your control"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Tezzeret's Gambit", "oracle_text": "({U/P} can be paid with either {U} or 2 life.)\nDraw two cards, then proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)", "type_line": "Sorcery", "mana_cost": "{3}{U/P}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Tezzeret's Gambit", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "typed_spell_effect", "args": [{"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["draw two cards, then proliferate"], "layer": null}], "layer": null}, "raw": "draw two cards, then proliferate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}
{"name": "Chalk Outline", "oracle_text": "Whenever one or more creature cards leave your graveyard, create a 2/2 white and blue Detective creature token, then investigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this token: Draw a card.\")", "type_line": "Enchantment", "mana_cost": "{3}{G}", "cmc": 4.0, "colors": ["G"], "ast": {"__ast_type__": "CardAST", "name": "Chalk Outline", "abilities": [{"__ast_type__": "Triggered", "trigger": {"__ast_type__": "Trigger", "event": "creature_cards_leave_gy", "actor": null, "target_filter": null, "phase": null, "controller": null, "condition": null}, "effect": {"__ast_type__": "Modification", "kind": "parsed_effect_residual", "args": ["create a 2/2 white and blue detective creature token, then investigate"], "layer": null}, "intervening_if": null, "raw": "whenever one or more creature cards leave your graveyard, create a 2/2 white and blue detective creature token, then investigate"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}
{"name": "History of Benalia", "oracle_text": "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI, II — Create a 2/2 white Knight creature token with vigilance.\nIII — Knights you control get +2/+1 until end of turn.", "type_line": "Enchantment — Saga", "mana_cost": "{1}{W}{W}", "cmc": 3.0, "colors": ["W"], "ast": {"__ast_type__": "CardAST", "name": "History of Benalia", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": [["I", "II"], "create a 2/2 white knight creature token with vigilance"], "layer": null}, "raw": "i, ii - create a 2/2 white knight creature token with vigilance"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "saga_chapter", "args": ["III", "knights you control get +2/+1 until end of turn"], "layer": null}, "raw": "iii - knights you control get +2/+1 until end of turn"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false}}`

func sagaThenAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(sagaThenRows))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := corpus.Get(name)
	if !ok {
		t.Fatalf("fixture missing %q", name)
	}
	return a
}

func sagaThenGame() *GameState {
	gs := NewGameState(4, rand.New(rand.NewSource(714)), nil)
	gs.Active, gs.Phase, gs.Step = 2, "main", "precombat_main"
	for i := range gs.Seats {
		for j := 0; j < 5; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, &Card{Name: "Wastes", Owner: i, Types: []string{"basic", "land"}})
		}
	}
	return gs
}

func TestThenAction_TezzeretsGambitDrawsAndProliferates(t *testing.T) {
	gs := sagaThenGame()
	ringer := addBattlefield(gs, 2, "Walking Ballista", 0, 0, "artifact", "creature")
	ringer.Counters["+1/+1"] = 1
	c := &Card{Name: "Tezzeret's Gambit", Owner: 2, AST: sagaThenAST(t, "Tezzeret's Gambit"), Types: []string{"sorcery"}}
	PushStackItem(gs, &StackItem{Kind: "spell", Card: c, Controller: 2, Effect: collectSpellEffect(c)})
	ResolveStackTop(gs)
	if len(gs.Seats[2].Hand) != 2 {
		t.Fatalf("Tezzeret's Gambit draws two, hand=%d", len(gs.Seats[2].Hand))
	}
	if ringer.Counters["+1/+1"] != 2 {
		t.Fatalf("then proliferate: the +1/+1 counter becomes two, got %d", ringer.Counters["+1/+1"])
	}
}

// Sibling (not on the benchmark): Chalk Outline's "create a 2/2 ...
// Detective creature token, then investigate".
func TestThenAction_ChalkOutlineInvestigates(t *testing.T) {
	gs := sagaThenGame()
	ast := sagaThenAST(t, "Chalk Outline")
	src := addBattlefieldWithAST(gs, 2, "Chalk Outline", 0, 0, ast, "enchantment")
	PushTriggeredAbilityNode(gs, src, ast.Abilities[0].(*gameast.Triggered))
	for len(gs.Stack) > 0 {
		ResolveStackTop(gs)
	}
	det, clue := 0, 0
	for _, p := range gs.Seats[2].Battlefield {
		n := strings.ToLower(p.Card.Name)
		if strings.Contains(n, "detective") {
			det++
		}
		if strings.Contains(n, "clue") {
			clue++
		}
	}
	if det != 1 || clue != 1 {
		t.Fatalf("Chalk Outline makes a Detective, then a Clue: detectives=%d clues=%d", det, clue)
	}
}

func TestSagaFinal_SacrificedWithoutETB(t *testing.T) {
	for _, tc := range []struct {
		name string
		lore int
	}{{"The Eldest Reborn", 3}, {"History of Benalia", 3}} {
		gs := sagaThenGame()
		saga := addBattlefieldWithAST(gs, 2, tc.name, 0, 0, sagaThenAST(t, tc.name), "enchantment", "saga")
		saga.Counters["lore"] = tc.lore
		StateBasedActions(gs)
		for _, p := range gs.Seats[2].Battlefield {
			if p == saga {
				t.Fatalf("%s with %d lore counters is past its final chapter and is sacrificed", tc.name, tc.lore)
			}
		}
		// One chapter short: it stays.
		gs = sagaThenGame()
		saga = addBattlefieldWithAST(gs, 2, tc.name, 0, 0, sagaThenAST(t, tc.name), "enchantment", "saga")
		saga.Counters["lore"] = tc.lore - 1
		StateBasedActions(gs)
		if len(gs.Seats[2].Battlefield) != 1 {
			t.Fatalf("%s at chapter %d stays", tc.name, tc.lore-1)
		}
	}
}
