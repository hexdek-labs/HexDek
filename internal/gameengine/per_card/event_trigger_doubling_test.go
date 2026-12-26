package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Event-based trigger doubling applies to per_card handlers too: Teysa
// Karlov doubles a per_card death trigger, Isshin a per_card attack
// trigger (trigger_doubling.go).

func withEventDoubler(p *gameengine.Permanent, raw string) {
	p.Card.AST = &gameast.CardAST{Name: p.Card.Name, Abilities: []gameast.Ability{
		&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "if_intervening_tail"}},
	}}
}

func TestTeysa_DoublesPitilessPlunderer(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 5, 1
	teysa := stampCreaturePT(addPerm(gs, 1, "Teysa Karlov", "legendary", "creature"), 2, 4)
	withEventDoubler(teysa, "if a creature dying causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time")
	stampCreaturePT(addPerm(gs, 1, "Pitiless Plunderer", "creature"), 1, 4)
	victim := stampCreaturePT(addPerm(gs, 1, "Grizzly Bears", "creature"), 2, 2)
	gameengine.SacrificePermanent(gs, victim, "test")
	gameengine.DrainStack(gs)
	if got := len(tokensWith(gs, 1, "treasure")); got != 2 {
		t.Fatalf("Pitiless Plunderer made %d Treasure(s) under Teysa, want 2", got)
	}
}

func TestIsshin_DoublesAPerCardAttackTrigger(t *testing.T) {
	gs := newGame(t, 4)
	gs.Turn, gs.Active = 5, 0
	isshin := stampCreaturePT(addPerm(gs, 0, "Isshin, Two Heavens as One", "legendary", "creature"), 3, 4)
	withEventDoubler(isshin, "if a creature attacking causes a triggered ability of a permanent you control to trigger, that ability triggers an additional time")
	coram := stampCreaturePT(addPerm(gs, 0, "Coram, the Undertaker", "legendary", "creature"), 0, 5)
	withText(coram, "whenever coram attacks, each player mills a card. coram gets +x/+0 until end of turn")
	declare(coram)
	for seat := 0; seat < 4; seat++ {
		addLibrary(gs, seat, "A", "B", "C")
	}
	fireAttack(gs, coram)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 2 {
		t.Fatalf("Coram's attack trigger fired %d time(s) under Isshin, want 2", got)
	}
	if got := perCardPushes(gs, "Isshin, Two Heavens as One"); got != 0 {
		t.Fatalf("Isshin put %d trigger(s) of its own on the stack; it has no triggered ability", got)
	}
}
