package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// withDoublerText gives p the printed source-based trigger doubler static
// the engine reads (trigger_doubling.go).
func withDoublerText(p *gameengine.Permanent, raw string) {
	p.Card.AST = &gameast.CardAST{Name: p.Card.Name, Abilities: []gameast.Ability{
		&gameast.Static{Raw: raw, Modification: &gameast.Modification{ModKind: "if_intervening_tail"}},
	}}
}

// Katara, the Fearless doubled only ETB triggers (a would_fire_etb_trigger
// hook): an Ally's attack trigger fired once. Source-based doubling applies
// to every triggered ability of an Ally its controller controls, per_card
// handlers included.
func TestKatara_DoublesAnAllysPerCardAttackTrigger(t *testing.T) {
	gs := newGame(t, 4)
	katara := stampCreaturePT(addPerm(gs, 0, "Katara, the Fearless", "legendary", "creature", "human", "warrior", "ally"), 3, 3)
	withDoublerText(katara, "if a triggered ability of an ally you control triggers, that ability triggers an additional time")
	coram := stampCreaturePT(addPerm(gs, 0, "Coram, the Undertaker", "legendary", "creature", "human", "warrior", "ally"), 0, 5)
	withText(coram, "whenever coram attacks, each player mills a card. coram gets +x/+0 until end of turn")
	declare(coram)
	for seat := 0; seat < 4; seat++ {
		addLibrary(gs, seat, "A", "B", "C")
	}
	fireAttack(gs, coram)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 2 {
		t.Fatalf("Coram (an Ally) triggered %d time(s) under Katara, want 2", got)
	}
}

func TestKatara_DoesNotDoubleANonAllysTrigger(t *testing.T) {
	gs := newGame(t, 4)
	katara := stampCreaturePT(addPerm(gs, 0, "Katara, the Fearless", "legendary", "creature", "human", "warrior", "ally"), 3, 3)
	withDoublerText(katara, "if a triggered ability of an ally you control triggers, that ability triggers an additional time")
	coram := stampCreaturePT(addPerm(gs, 0, "Coram, the Undertaker", "legendary", "creature", "human", "warrior"), 0, 5)
	withText(coram, "whenever coram attacks, each player mills a card. coram gets +x/+0 until end of turn")
	declare(coram)
	for seat := 0; seat < 4; seat++ {
		addLibrary(gs, seat, "A", "B", "C")
	}
	fireAttack(gs, coram)
	if got := perCardPushes(gs, "Coram, the Undertaker"); got != 1 {
		t.Fatalf("a non-Ally triggered %d time(s), want 1", got)
	}
}
