package per_card

import (
	"github.com/hexdek/hexdek/internal/astload"
	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
	"strings"
	"testing"
)

// Verbatim row from the exported corpus used in the failing probe.
const waterCrystalAuditASTRow = `{"name": "The Water Crystal", "oracle_text": "Blue spells you cast cost {1} less to cast.\nIf an opponent would mill one or more cards, they mill that many cards plus four instead.\n{4}{U}{U}, {T}: Each opponent mills cards equal to the number of cards in your hand.", "type_line": "Legendary Artifact", "mana_cost": "{2}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "The Water Crystal", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "colored_cost_reduce", "args": ["blue", "{1}"], "layer": null}, "raw": "blue spells you cast cost {1} less to cast"}, {"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "if_intervening_tail", "args": ["an opponent would mill one or more cards", "they mill that many cards plus four instead"], "layer": null}, "raw": "if an opponent would mill one or more cards, they mill that many cards plus four instead"}, {"__ast_type__": "Activated", "cost": {"__ast_type__": "Cost", "mana": {"__ast_type__": "ManaCost", "symbols": [{"__ast_type__": "ManaSymbol", "raw": "{4}", "generic": 4, "color": [], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}, {"__ast_type__": "ManaSymbol", "raw": "{u}", "generic": 0, "color": ["U"], "is_x": false, "is_phyrexian": false, "is_snow": false}]}, "tap": true, "untap": false, "sacrifice": null, "discard": null, "pay_life": null, "exile_self": false, "return_self_to_hand": false, "remove_counters": null, "extra": []}, "effect": {"__ast_type__": "Modification", "kind": "each_player_effect", "args": ["each opponent mills cards equal to the number of cards in your hand"], "layer": null}, "timing_restriction": null, "raw": "{4}{u}{u}, {t}: each opponent mills cards equal to the number of cards in your hand"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func waterCrystalAuditGame(t *testing.T, seats int) *gameengine.GameState {
	t.Helper()
	gs := newGame(t, seats)
	gs.EventPolicy = gameengine.EventLogFull
	for _, s := range gs.Seats {
		s.Life = 40
	}
	return gs
}

func waterCrystalAuditAST(t *testing.T, name string) *gameast.CardAST {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(waterCrystalAuditASTRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get(name)
	if !ok || ast == nil {
		t.Fatalf("exact AST row not found for %s", name)
	}
	return ast
}

func TestAuditRemaining_WaterCrystalParsedEffect(t *testing.T) {
	ast := waterCrystalAuditAST(t, "The Water Crystal")
	gs := waterCrystalAuditGame(t, 4)
	crystal := addPerm(gs, 0, "The Water Crystal", "artifact")
	crystal.Card.AST = ast
	var effect gameast.Effect
	n := 0
	for _, a := range ast.Abilities {
		if ac, ok := a.(*gameast.Activated); ok {
			effect = ac.Effect
			n++
		}
	}
	if n != 1 || effect == nil {
		t.Fatalf("expected one parsed activated effect, got %d", n)
	}
	for i := 0; i < 3; i++ {
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, addCard(gs, 0, "Hand card", "land"))
	}
	for i := 0; i < 4; i++ {
		for j := 0; j < 20; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, addCard(gs, i, "Library card", "sorcery"))
		}
	}
	gameengine.ResolveEffect(gs, crystal, effect)
	for i := 1; i < 4; i++ {
		if got := len(gs.Seats[i].Library); got != 13 {
			t.Errorf("seat %d library=%d, want 13", i, got)
		}
	}
	if got := len(gs.Seats[0].Library); got != 20 {
		t.Errorf("controller library=%d, want 20", got)
	}
	if got := hasEvent(gs, "mill_batch"); got != 1 {
		t.Errorf("mill_batch events=%d, want 1", got)
	}
	gs.Seats[0].Hand = nil
	gameengine.ResolveEffect(gs, crystal, effect)
	for i := 1; i < 4; i++ {
		if got := len(gs.Seats[i].Library); got != 13 {
			t.Errorf("zero-hand seat %d library=%d, want 13", i, got)
		}
	}
	if got := len(gs.Seats[0].Library); got != 20 {
		t.Errorf("zero hand milled controller library: %d", got)
	}
	if got := hasEvent(gs, "mill_batch"); got != 1 {
		t.Errorf("zero-hand added mill event: %d", got)
	}
}

// The stack controller remains seat 0 after the source changes control.
// This uses the exported activated effect, not a fabricated effect body.
func TestAuditRemaining_WaterCrystalStackController(t *testing.T) {
	ast := waterCrystalAuditAST(t, "The Water Crystal")
	gs := waterCrystalAuditGame(t, 4)
	crystal := addPerm(gs, 0, "The Water Crystal", "artifact")
	crystal.Card.AST = ast
	var effect gameast.Effect
	var abilityIdx int
	for i, a := range ast.Abilities {
		if ac, ok := a.(*gameast.Activated); ok {
			effect, abilityIdx = ac.Effect, i
		}
	}
	if effect == nil {
		t.Fatal("missing activated effect")
	}
	for i := 0; i < 3; i++ {
		gs.Seats[0].Hand = append(gs.Seats[0].Hand, addCard(gs, 0, "Hand card", "land"))
	}
	gs.Seats[1].Hand = append(gs.Seats[1].Hand, addCard(gs, 1, "Other hand card", "land"))
	for i := 0; i < 4; i++ {
		for j := 0; j < 20; j++ {
			gs.Seats[i].Library = append(gs.Seats[i].Library, addCard(gs, i, "Library card", "sorcery"))
		}
	}
	gameengine.PushStackItem(gs, &gameengine.StackItem{Kind: "activated", Controller: 0, Source: crystal, Card: crystal.Card, AbilityIdx: abilityIdx, Effect: effect})
	// Model a control-change response after announcement. The static +4
	// replacement now belongs to seat 1, but the ability still belongs to 0.
	gs.Seats[0].Battlefield = nil
	gs.Seats[1].Battlefield = append(gs.Seats[1].Battlefield, crystal)
	crystal.Controller = 1
	gs.InvalidateCharacteristicsCache()
	gameengine.ResolveStackTop(gs)
	for _, e := range gs.EventLog {
		if e.Kind == "mill_batch" && e.Seat != 0 {
			t.Errorf("mill event controller=%d, want 0", e.Seat)
		}
	}
	for i, want := range []int{20, 17, 13, 13} {
		if got := len(gs.Seats[i].Library); got != want {
			t.Errorf("seat %d library=%d, want %d", i, got, want)
		}
	}
	if got := hasEvent(gs, "mill_batch"); got != 1 {
		t.Errorf("mill_batch events=%d, want 1", got)
	}
}
