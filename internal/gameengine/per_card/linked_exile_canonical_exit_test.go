package per_card

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// #2028 / #2120: the "exile until this leaves" handlers took their target
// off with removePermanent and then moved its card, so the exiled
// permanent's own bookkeeping never ran. An Oblivion Ring exiled that way
// orphaned the card IT held (ExileLinkageIntegrity: Lunar Convocation,
// Ardyn) and an Aura stayed attached to the vanished permanent. Four seats.

func linkedInvariants(gs *gameengine.GameState, name string) []string {
	var out []string
	for _, v := range gameengine.RunAllInvariants(gs) {
		if v.Name == name {
			out = append(out, v.Message)
		}
	}
	return out
}

func onSeatBF(gs *gameengine.GameState, seat int, c *gameengine.Card) bool {
	for _, p := range gs.Seats[seat].Battlefield {
		if p.Card == c {
			return true
		}
	}
	return false
}

func TestLinkedExileExit_ORingExilingORingReturnsItsPrisoner(t *testing.T) {
	gs := newGame(t, 4)
	lunar := addPerm(gs, 1, "Lunar Convocation", "enchantment")
	ringA := addPerm(gs, 0, "Oblivion Ring", "enchantment")
	exileLinkedPermanent(gs, ringA, lunar)
	if onSeatBF(gs, 1, lunar.Card) {
		t.Fatal("setup: Lunar Convocation should be exiled by the first Oblivion Ring")
	}
	ringB := addPerm(gs, 1, "Oblivion Ring", "enchantment")
	exileLinkedPermanent(gs, ringB, ringA)
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)
	if !onSeatBF(gs, 1, lunar.Card) {
		t.Fatal("the first Oblivion Ring left the battlefield: Lunar Convocation returns")
	}
	if v := linkedInvariants(gs, "ExileLinkageIntegrity"); len(v) > 0 {
		t.Fatalf("ExileLinkageIntegrity: %v", v)
	}
}

// Sibling (not on the benchmark as a pair): Mardu Siegebreaker exiles its
// controller's Banisher Priest, which was holding an opponent's Ardyn.
func TestLinkedExileExit_SiegebreakerExilingBanisherPriest(t *testing.T) {
	gs := newGame(t, 4)
	ardyn := addPerm(gs, 1, "Ardyn, the Usurper", "legendary", "creature", "demon")
	ardyn.Card.BasePower, ardyn.Card.BaseToughness = 4, 4
	priest := addPerm(gs, 0, "Banisher Priest", "creature", "human", "cleric")
	priest.Card.BasePower, priest.Card.BaseToughness = 2, 2
	exileLinkedPermanent(gs, priest, ardyn)
	mardu := addPerm(gs, 0, "Mardu Siegebreaker", "creature", "human", "warrior")
	mardu.Card.BasePower, mardu.Card.BaseToughness = 4, 4
	gameengine.InvokeETBHook(gs, mardu)
	gameengine.DrainStack(gs)
	gameengine.StateBasedActions(gs)
	if onSeatBF(gs, 0, priest.Card) {
		t.Fatal("setup: Mardu Siegebreaker should exile Banisher Priest")
	}
	if !onSeatBF(gs, 1, ardyn.Card) {
		t.Fatal("Banisher Priest left the battlefield: Ardyn returns to its owner")
	}
	if v := linkedInvariants(gs, "ExileLinkageIntegrity"); len(v) > 0 {
		t.Fatalf("ExileLinkageIntegrity: %v", v)
	}
}

func TestLinkedExileExit_AuraDetachesFromTheExiledCreature(t *testing.T) {
	gs := newGame(t, 4)
	rox := addPerm(gs, 2, "Roxanne, Starfall Savant", "legendary", "creature")
	rox.Card.BasePower, rox.Card.BaseToughness = 4, 3
	ad := addPerm(gs, 2, "Animate Dead", "enchantment", "aura")
	ad.AttachedTo = rox
	ring := addPerm(gs, 0, "Oblivion Ring", "enchantment")
	exileLinkedPermanent(gs, ring, rox)
	if ad.AttachedTo == rox {
		t.Fatal("the exiled creature's Aura is detached as it leaves")
	}
	gameengine.StateBasedActions(gs)
	if v := linkedInvariants(gs, "AttachmentConsistency"); len(v) > 0 {
		t.Fatalf("AttachmentConsistency: %v", v)
	}
}

// CR 610.3b: if the source left before its exile happens, nothing is exiled.
func TestLinkedExileExit_SourceAlreadyLeft(t *testing.T) {
	gs := newGame(t, 4)
	bear := addPerm(gs, 1, "Grizzly Bears", "creature", "bear")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	ring := addPerm(gs, 0, "Oblivion Ring", "enchantment")
	gameengine.DestroyPermanent(gs, ring, nil)
	exileLinkedPermanent(gs, ring, bear)
	if !onSeatBF(gs, 1, bear.Card) {
		t.Fatal("Oblivion Ring already left: the Bears are not exiled")
	}
}

// A linked card that reaches the battlefield through the entry chokepoint
// (not MoveCard from exile) is no longer held by its source.
func TestLinkedExileExit_BattlefieldEntryUnlinksTheSource(t *testing.T) {
	gs := newGame(t, 4)
	bear := addPerm(gs, 1, "Grizzly Bears", "creature", "bear")
	bear.Card.BasePower, bear.Card.BaseToughness = 2, 2
	ring := addPerm(gs, 0, "Oblivion Ring", "enchantment")
	exileLinkedPermanent(gs, ring, bear)
	c := bear.Card
	if len(ring.LinkedExile) != 1 {
		t.Fatalf("setup: the ring holds the Bears, got %d", len(ring.LinkedExile))
	}
	kept := gs.Seats[1].Exile[:0]
	for _, e := range gs.Seats[1].Exile {
		if e != c {
			kept = append(kept, e)
		}
	}
	gs.Seats[1].Exile = kept
	gameengine.EnforceBattlefieldUniqueInstanceID(gs, c, 1)
	if len(ring.LinkedExile) != 0 || len(ring.ExiledByMe) != 0 || c.ExiledByTimestamp != 0 {
		t.Fatalf("the ring still claims the Bears: linked=%d ids=%v ts=%d", len(ring.LinkedExile), ring.ExiledByMe, c.ExiledByTimestamp)
	}
}
