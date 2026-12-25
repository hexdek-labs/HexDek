package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape r7: the "flying" and "with_counter:+1/+1" extras astload adds
// (Bow of Nylea mode 2, Urdnan) restrict which creatures are targetable.
func TestMatchesPermanent_FlyingAndCounterExtras(t *testing.T) {
	gs := newTestGame(t, 2)
	bird := addBattlefield(gs, 1, "Bird", 1, 1, "creature")
	bird.Flags["kw:flying"] = 1
	bird.Card.AST = &gameast.CardAST{Abilities: []gameast.Ability{&gameast.Keyword{Name: "flying"}}}
	bear := addBattlefield(gs, 1, "Bear", 2, 2, "creature")
	fly := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, Extra: []string{"flying"}}
	if !matchesPermanent(fly, bird) {
		t.Fatal("a flyer should match 'creature with flying'")
	}
	if matchesPermanent(fly, bear) {
		t.Fatal("a non-flyer matched 'creature with flying'")
	}

	climber := addBattlefield(gs, 0, "Veteran Ice Climber", 1, 3, "creature")
	climber.Counters["+1/+1"] = 1
	plain := addBattlefield(gs, 0, "Rafiq", 3, 3, "creature")
	ctr := gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true, Extra: []string{"with_counter:+1/+1"}}
	if !matchesPermanent(ctr, climber) || matchesPermanent(ctr, plain) {
		t.Fatalf("counter rider: with counter=%v, without=%v; want true/false",
			matchesPermanent(ctr, climber), matchesPermanent(ctr, plain))
	}
}
