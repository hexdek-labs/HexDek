package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Tape r6 g503: Ulrich's transform trigger went on the stack whenever
// another Werewolf transformed, and transforming back to the front face
// resolved the back face's fight instead of the +4/+4.

func ulrichDFC(gs *gameengine.GameState, seat int, front, back string, pt int) *gameengine.Permanent {
	p := addPerm(gs, seat, front, "creature", "human", "werewolf")
	p.Card.BasePower, p.Card.BaseToughness = pt, pt
	p.FrontFaceAST = &gameast.CardAST{Name: front}
	p.BackFaceAST = &gameast.CardAST{Name: back}
	p.FrontFaceName = front + " // " + back
	p.BackFaceName = back
	return p
}

func ulrichPushes(gs *gameengine.GameState) int {
	n := 0
	for _, e := range gs.EventLog {
		if e.Kind == "stack_push" && (e.Source == "Ulrich of the Krallenhorde" || e.Source == "Ulrich, Uncontested Alpha" ||
			e.Source == "Ulrich of the Krallenhorde // Ulrich, Uncontested Alpha") {
			n++
		}
	}
	return n
}

func TestUlrich_OtherWerewolfTransformingDoesNotTrigger(t *testing.T) {
	gs := newGame(t, 2)
	gs.EventPolicy = gameengine.EventLogFull
	gs.Turn, gs.Active = 3, 0
	ulrichDFC(gs, 0, "Ulrich of the Krallenhorde", "Ulrich, Uncontested Alpha", 4)
	hermit := ulrichDFC(gs, 0, "Hermit of the Natterknolls", "Lone Wolf of the Natterknolls", 2)
	gameengine.TransformPermanent(gs, hermit, "test")
	gameengine.DrainStack(gs)
	if n := ulrichPushes(gs); n != 0 {
		t.Fatalf("another Werewolf transforming put %d Ulrich triggers on the stack", n)
	}
}

func TestUlrich_BackToFrontBuffsAndDoesNotFight(t *testing.T) {
	gs := newGame(t, 2)
	gs.Turn, gs.Active = 3, 0
	ulrich := ulrichDFC(gs, 0, "Ulrich of the Krallenhorde", "Ulrich, Uncontested Alpha", 4)
	friend := addPerm(gs, 0, "Friend", "creature")
	friend.Card.BasePower, friend.Card.BaseToughness = 2, 2
	foe := addPerm(gs, 1, "Foe", "creature")
	foe.Card.BasePower, foe.Card.BaseToughness = 3, 10

	gameengine.TransformPermanent(gs, ulrich, "test") // front -> back: fight
	gameengine.DrainStack(gs)
	if foe.MarkedDamage == 0 {
		t.Fatal("transforming into Ulrich, Uncontested Alpha did not fight")
	}
	foeDamage := foe.MarkedDamage
	ulrich.MarkedDamage = 0

	gameengine.TransformPermanent(gs, ulrich, "test") // back -> front: +4/+4
	gameengine.DrainStack(gs)
	if foe.MarkedDamage != foeDamage {
		t.Fatalf("transforming into the front face fought again (foe damage %d -> %d)", foeDamage, foe.MarkedDamage)
	}
	if got := gs.PowerOf(friend); got != 6 {
		t.Fatalf("friend power %d after Ulrich transformed into its front face, want 6 (+4/+4)", got)
	}
}
