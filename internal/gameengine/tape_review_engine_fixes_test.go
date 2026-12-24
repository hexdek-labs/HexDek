package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Tape g33 #1765/#1773: Witch-king of Angmar's "... Tap him." tapped an
// opponent's creature (the harmful pronoun picker) instead of Witch-king.
func TestR179Tap_HimNamesTheSource(t *testing.T) {
	gs := r179RemovalGame(t)
	wk := r179Perm(gs, 0, "Witch-king of Angmar", "creature")
	opp := r179Perm(gs, 1, "Bello", "creature")
	if !r179Tap(gs, wk, "him") {
		t.Fatal("tap him did nothing")
	}
	if !wk.Tapped || opp.Tapped {
		t.Fatalf("tap him: Witch-king tapped=%v, opponent's creature tapped=%v; want true/false", wk.Tapped, opp.Tapped)
	}
}

// Tape g33 #396-#398: a fight picked the same creature for both halves,
// so Lord of the Nazgul dealt 4 damage to itself twice and died.
func TestResolveFight_TwoCreaturesAreDistinct(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Domri", "planeswalker")
	big := r179Perm(gs, 1, "Lord of the Nazgul", "creature")
	big.Card.BasePower, big.Card.BaseToughness = 4, 5
	small := r179Perm(gs, 0, "Bello", "creature")
	small.Card.BasePower, small.Card.BaseToughness = 1, 1
	resolveFight(gs, src, &gameast.Fight{
		A: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true},
		B: gameast.Filter{Base: "creature", Quantifier: "one", Targeted: true},
	})
	if big.MarkedDamage != 1 || small.MarkedDamage != 4 {
		t.Fatalf("want the two creatures to fight each other (4/5 marked 1, 1/1 marked 4); got %d and %d",
			big.MarkedDamage, small.MarkedDamage)
	}
}

// Tape g45 #892: Bloodthirsty Blade (no equip ability; "{1}: Attach this
// Equipment to target creature an opponent controls") was equipped for
// free to its controller's creature.
func TestActivateEquip_RequiresAnEquipAbility(t *testing.T) {
	gs := r179RemovalGame(t)
	blade := r179Perm(gs, 0, "Bloodthirsty Blade", "artifact", "equipment")
	blade.Card.AST = &gameast.CardAST{Name: "Bloodthirsty Blade", Abilities: []gameast.Ability{
		&gameast.Activated{Raw: "{1}: attach this equipment to target creature an opponent controls"},
	}}
	bear := r179Perm(gs, 0, "Grizzly Bears", "creature")
	if ActivateEquip(gs, 0, blade, bear) || blade.AttachedTo != nil {
		t.Fatal("an Equipment with no equip ability was equipped")
	}
	sword := r179Perm(gs, 0, "Bonesplitter", "artifact", "equipment")
	sword.Card.AST = &gameast.CardAST{Name: "Bonesplitter", Abilities: []gameast.Ability{
		&gameast.Keyword{Name: "equip", Args: []interface{}{"{1}"}, Raw: "equip {1}"},
	}}
	AddMana(gs, gs.Seats[0], "C", 1, "test")
	if !ActivateEquip(gs, 0, sword, bear) {
		t.Fatal("a normal Equip {1} should still equip")
	}
}
