package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r11 g1003 #947-#958: Ratadrabik of Urborg made a "Varina, Lich
// Queen Token" when Varina died. It was not a copy: a new name, no
// abilities, no AST, created outside the token pipeline. The per_card
// Varina handler still answered to it, and with no ability text to scope
// by, the token's "whenever you attack with one or more Zombies" trigger
// fired three times on an OPPONENT's attack. Ratadrabik's token is a copy
// of the creature (CR 707.2), except not legendary and a 2/2 black
// Zombie.

const varinaAttackText = "whenever you attack with one or more zombies, draw that many cards, then discard that many cards"

func ratadrabikVarinaCopy(t *testing.T) (*gameengine.GameState, *gameengine.Permanent) {
	t.Helper()
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 30, 1
	rata := addPerm(gs, 1, "Ratadrabik of Urborg", "legendary", "creature", "zombie", "wizard")
	varina := addPerm(gs, 1, "Varina, Lich Queen", "legendary", "creature", "zombie", "wizard")
	withText(varina, varinaAttackText)
	varina.Card.Colors = []string{"W", "U", "B"}
	ratadrabikLegendaryDies(gs, rata, map[string]interface{}{
		"controller_seat": 1, "card": varina.Card, "perm": varina,
	})
	var tok *gameengine.Permanent
	for _, p := range gs.Seats[1].Battlefield {
		if p != nil && p.IsToken() {
			tok = p
		}
	}
	if tok == nil {
		t.Fatal("Ratadrabik made no token")
	}
	return gs, tok
}

func TestRatadrabikR11_TokenIsACopy(t *testing.T) {
	_, tok := ratadrabikVarinaCopy(t)
	c := tok.Card
	if c.DisplayName() != "Varina, Lich Queen" {
		t.Errorf("token name %q, want the copied name %q", c.DisplayName(), "Varina, Lich Queen")
	}
	if c.AST == nil || len(c.AST.Abilities) == 0 {
		t.Errorf("token has no abilities; a copy keeps the creature's abilities")
	}
	if cardHasType(c, "legendary") {
		t.Errorf("token is legendary; Ratadrabik's copy is not")
	}
	if !cardHasType(c, "zombie") || c.BasePower != 2 || c.BaseToughness != 2 {
		t.Errorf("token types %v P/T %d/%d, want a 2/2 Zombie", c.Types, c.BasePower, c.BaseToughness)
	}
	black := false
	for _, col := range c.Colors {
		if col == "B" {
			black = true
		}
	}
	if !black || len(c.Colors) != 3 {
		t.Errorf("token colors %v, want W U B (black in addition to its colors)", c.Colors)
	}
}

func TestRatadrabikR11_CopiedTriggerScopedToItsController(t *testing.T) {
	gs, tok := ratadrabikVarinaCopy(t)
	oppAttacker := addPerm(gs, 2, "Fearless Pup", "creature", "zombie")
	declare(oppAttacker)
	fireAttack(gs, oppAttacker)
	if got := perCardPushes(gs, tok.Card.DisplayName()); got != 0 {
		t.Fatalf("the Varina copy triggered %d time(s) on an opponent's attack, want 0", got)
	}
}
