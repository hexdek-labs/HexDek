package gameengine

import (
	"strings"
	"testing"

	"github.com/hexdek/hexdek/internal/astload"
)

// Cryptic Command chose its modes as it resolved: a Cryptic cast at a
// spell that left the stack before it resolved drew a card and tapped the
// opponents' team instead, and its counter mode hit whatever opposing
// spell was on top then. Modes (and the counter's spell) are chosen as the
// spell is cast (CR 601.2b / 700.2a). Row is the verbatim prod entry.
const crypticCommandRow = `{"name": "Cryptic Command", "oracle_text": "Choose two —\n• Counter target spell.\n• Return target permanent to its owner's hand.\n• Tap all creatures your opponents control.\n• Draw a card.", "type_line": "Instant", "mana_cost": "{1}{U}{U}{U}", "cmc": 4.0, "colors": ["U"], "ast": {"__ast_type__": "CardAST", "name": "Cryptic Command", "abilities": [{"__ast_type__": "Static", "condition": null, "modification": {"__ast_type__": "Modification", "kind": "parsed_tail", "args": ["choose two — • counter target spell. ; • return target permanent to its owner's hand. ; • tap all creatures your opponents control. ; • draw a card"], "layer": null}, "raw": "choose two — • counter target spell. ; • return target permanent to its owner's hand. ; • tap all creatures your opponents control. ; • draw a card"}], "parse_errors": [], "fully_parsed": true, "morph_cost": null, "disguise_cost": null, "manifest_token": false, "has_morph": false, "has_megamorph": false, "has_disguise": false, "faces": []}}`

func crypticCard(t *testing.T) *Card {
	t.Helper()
	corpus, err := astload.LoadReader(strings.NewReader(crypticCommandRow))
	if err != nil {
		t.Fatal(err)
	}
	ast, ok := corpus.Get("Cryptic Command")
	if !ok {
		t.Fatal("no Cryptic Command row")
	}
	return &Card{Name: "Cryptic Command", Owner: 0, Types: []string{"instant"}, AST: ast,
		ManaCostString: "{1}{U}{U}{U}", CMC: 4, Colors: []string{"U"}}
}

func TestModalCastChoice_CrypticModesLockedAtCast(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 1, "main", "precombat_main"
	bear2 := addBattlefield(gs, 2, "Bear Two", 2, 2, "creature")
	bear3 := addBattlefield(gs, 3, "Bear Three", 3, 3, "creature")
	lower := &StackItem{Controller: 2, Card: &Card{Name: "Lower Spell", Owner: 2, Types: []string{"sorcery"}}}
	upper := &StackItem{Controller: 1, Card: &Card{Name: "Upper Spell", Owner: 1, Types: []string{"sorcery"}}}
	gs.Stack = append(gs.Stack, lower, upper)

	cryptic := crypticCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, cryptic)
	AddMana(gs, gs.Seats[0], "U", 3, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	// After Cryptic is cast and before it resolves, the spell it was cast
	// at leaves the stack (as if countered by a response).
	prevHook := CastHook
	defer func() { CastHook = prevHook }()
	CastHook = func(gs *GameState, item *StackItem) {
		if item.Card != cryptic {
			return
		}
		kept := gs.Stack[:0]
		for _, it := range gs.Stack {
			if it != upper {
				kept = append(kept, it)
			}
		}
		gs.Stack = kept
	}
	handBefore := len(gs.Seats[0].Hand) - 1
	if err := CastSpell(gs, 0, cryptic, nil); err != nil {
		t.Fatal(err)
	}

	if lower.Countered {
		t.Error("Cryptic Command countered a spell it was not cast at")
	}
	if got := len(gs.Seats[0].Hand); got != handBefore {
		t.Errorf("caster's hand %d -> %d: Cryptic drew a card, a mode it did not choose", handBefore, got)
	}
	for _, b := range []*Permanent{bear2, bear3} {
		if b.Tapped {
			t.Errorf("%s was tapped: Cryptic tapped the team, a mode it did not choose", b.Card.Name)
		}
	}
	bounced := 0
	for _, b := range []*Permanent{bear2, bear3} {
		if !raidOnBattlefield(gs, b) {
			bounced++
		}
	}
	if bounced != 1 {
		t.Errorf("%d opposing creatures bounced, want 1 (the chosen bounce mode)", bounced)
	}
}

func TestModalCastChoice_CrypticCountersTheSpellItWasCastAt(t *testing.T) {
	gs := newTestGame(t, 4)
	gs.Turn, gs.Active, gs.Phase, gs.Step = 7, 1, "main", "precombat_main"
	addBattlefield(gs, 2, "Bear Two", 2, 2, "creature")
	upper := &StackItem{Controller: 1, Card: &Card{Name: "Upper Spell", Owner: 1, Types: []string{"sorcery"}}}
	gs.Stack = append(gs.Stack, upper)
	cryptic := crypticCard(t)
	gs.Seats[0].Hand = append(gs.Seats[0].Hand, cryptic)
	AddMana(gs, gs.Seats[0], "U", 3, "test")
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if err := CastSpell(gs, 0, cryptic, nil); err != nil {
		t.Fatal(err)
	}
	if !upper.Countered {
		t.Error("Cryptic Command did not counter the spell it was cast at")
	}
}
