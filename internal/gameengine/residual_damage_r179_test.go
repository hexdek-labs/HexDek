package gameengine

import (
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_damage_r179_test.go — regressions for resolveDamageResidual.
// Every positive test here was calibrated by stubbing its arm out and
// confirming the test goes red (see NOTES.md).

// dmgSrc returns a spell-shaped source permanent for seat.
func dmgSrc(seat int) *Permanent {
	return &Permanent{
		Card:       &Card{Name: "Residual Burn", Owner: seat},
		Controller: seat,
		Owner:      seat,
		Flags:      map[string]int{},
		Counters:   map[string]int{},
	}
}

// dmgCreature puts an N/N creature on seat's battlefield.
func dmgCreature(gs *GameState, seat int, name string, pow, tou int) *Permanent {
	p := addTestPerm(gs, seat, name, "creature")
	p.Card.BasePower = pow
	p.Card.BaseToughness = tou
	return p
}

// ---------------------------------------------------------------------------
// Arm 1 — literal damage
// ---------------------------------------------------------------------------

func TestResidualDamage_LiteralEachOpponent(t *testing.T) {
	gs := newTestGame(t, 4)
	for i := 0; i < 4; i++ {
		gs.Seats[i].Life = 40
	}
	if !resolveDamageResidual(gs, dmgSrc(0), "~ deals 2 damage to each opponent") {
		t.Fatal("clause should be handled")
	}
	for i := 1; i < 4; i++ {
		if gs.Seats[i].Life != 38 {
			t.Errorf("seat %d life = %d, want 38", i, gs.Seats[i].Life)
		}
	}
	if gs.Seats[0].Life != 40 {
		t.Errorf("controller must not be damaged, life=%d", gs.Seats[0].Life)
	}
}

func TestResidualDamage_LiteralToYou(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[0].Life = 40
	if !resolveDamageResidual(gs, dmgSrc(0), "this creature deals 7 damage to you") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[0].Life != 33 {
		t.Errorf("controller life = %d, want 33", gs.Seats[0].Life)
	}
}

func TestResidualDamage_LiteralAnyTargetHitsHighestLife(t *testing.T) {
	gs := newTestGame(t, 3)
	gs.Seats[1].Life = 12
	gs.Seats[2].Life = 31
	if !resolveDamageResidual(gs, dmgSrc(0), "~ deals 7 damage to any target") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[2].Life != 24 || gs.Seats[1].Life != 12 {
		t.Errorf("want seat2=24 seat1=12, got %d / %d", gs.Seats[2].Life, gs.Seats[1].Life)
	}
}

func TestResidualDamage_LiteralEachCreatureAndEachPlayer(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[0].Life, gs.Seats[1].Life = 40, 40
	mine := dmgCreature(gs, 0, "Mine", 2, 3)
	theirs := dmgCreature(gs, 1, "Theirs", 2, 3)
	if !resolveDamageResidual(gs, dmgSrc(0), "this creature deals 1 damage to each creature and each player") {
		t.Fatal("clause should be handled")
	}
	if mine.MarkedDamage != 1 || theirs.MarkedDamage != 1 {
		t.Errorf("both creatures should be marked 1, got %d / %d", mine.MarkedDamage, theirs.MarkedDamage)
	}
	if gs.Seats[0].Life != 39 || gs.Seats[1].Life != 39 {
		t.Errorf("both players should be at 39, got %d / %d", gs.Seats[0].Life, gs.Seats[1].Life)
	}
}

// ---------------------------------------------------------------------------
// Damage vs. life loss — proves the canonical damage API is used
// ---------------------------------------------------------------------------

// TestResidualDamage_IsDamageNotLifeLoss pins that the player-facing arm
// routes through applyDamage: a lifelinking source GAINS its controller
// life, and the target's damage_taken_this_turn bookkeeping is set.
// A `seat.Life -= n` implementation passes neither check.
func TestResidualDamage_IsDamageNotLifeLoss(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[0].Life, gs.Seats[1].Life = 40, 40

	src := dmgCreature(gs, 0, "Lifelinking Pinger", 1, 1)
	src.Card.AST = &gameast.CardAST{
		Abilities: []gameast.Ability{&gameast.Keyword{Name: "lifelink"}},
	}
	if !keywordActive(gs, src, "lifelink") {
		t.Fatal("test setup: source should have lifelink")
	}

	if !resolveDamageResidual(gs, src, "this creature deals 3 damage to any target") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[1].Life != 37 {
		t.Errorf("opponent life = %d, want 37", gs.Seats[1].Life)
	}
	if gs.Seats[0].Life != 43 {
		t.Errorf("lifelink should have gained 3 (life=43), got %d — damage was dealt as raw life loss", gs.Seats[0].Life)
	}
	if gs.Seats[1].Flags["damage_taken_this_turn"] == 0 {
		t.Error("damage_taken_this_turn not set — target took life loss, not damage")
	}
	if gs.Seats[1].Turn.DamageReceived != 3 {
		t.Errorf("Turn.DamageReceived = %d, want 3", gs.Seats[1].Turn.DamageReceived)
	}
}

// TestResidualDamage_CreatureDamageIsMarked pins that creature damage lands
// as MarkedDamage (so §704.5g lethality, prevention and wither all see it)
// rather than as a toughness decrement.
func TestResidualDamage_CreatureDamageIsMarked(t *testing.T) {
	gs := newTestGame(t, 2)
	victim := dmgCreature(gs, 1, "Ogre", 3, 5)
	if !resolveDamageResidual(gs, dmgSrc(0), "~ deals 3 damage to target creature") {
		t.Fatal("clause should be handled")
	}
	if victim.MarkedDamage != 3 {
		t.Errorf("MarkedDamage = %d, want 3", victim.MarkedDamage)
	}
	if gs.ToughnessOf(victim) != 5 {
		t.Errorf("toughness must be untouched (5), got %d", gs.ToughnessOf(victim))
	}
}

// ---------------------------------------------------------------------------
// Arm 2 — count-scaled damage
// ---------------------------------------------------------------------------

func TestResidualDamage_CountTargetPlayersOwnHand(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Life = 40
	gs.Seats[1].Hand = []*Card{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}
	gs.Seats[0].Hand = []*Card{{Name: "z"}}
	if !resolveDamageResidual(gs, dmgSrc(0),
		"~ deals damage to target player equal to the number of cards in that player's hand") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[1].Life != 36 {
		t.Errorf("life = %d, want 36 (4 cards in THEIR hand, not ours)", gs.Seats[1].Life)
	}
}

func TestResidualDamage_CountPerPlayerNonbasicLandsDoubled(t *testing.T) {
	gs := newTestGame(t, 3)
	for i := 0; i < 3; i++ {
		gs.Seats[i].Life = 40
	}
	// Seat 1: 2 nonbasic + 1 basic. Seat 2: 1 nonbasic. Seat 0: none.
	addTestPerm(gs, 1, "Ancient Tomb", "land")
	addTestPerm(gs, 1, "City of Brass", "land")
	addTestPerm(gs, 1, "Mountain", "basic", "land")
	addTestPerm(gs, 2, "Wasteland", "land")
	if !resolveDamageResidual(gs, dmgSrc(0),
		"~ deals damage to each player equal to twice the number of nonbasic lands that player controls") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[1].Life != 36 {
		t.Errorf("seat1 life = %d, want 36 (2 nonbasic x2)", gs.Seats[1].Life)
	}
	if gs.Seats[2].Life != 38 {
		t.Errorf("seat2 life = %d, want 38 (1 nonbasic x2)", gs.Seats[2].Life)
	}
	if gs.Seats[0].Life != 40 {
		t.Errorf("seat0 life = %d, want 40 (no nonbasic lands)", gs.Seats[0].Life)
	}
}

func TestResidualDamage_CountEquipmentToAttackingCreature(t *testing.T) {
	gs := newTestGame(t, 2)
	addTestPerm(gs, 0, "Bonesplitter", "artifact", "equipment")
	addTestPerm(gs, 0, "Skullclamp", "artifact", "equipment")
	addTestPerm(gs, 0, "Sol Ring", "artifact")
	idle := dmgCreature(gs, 1, "Idle Ogre", 3, 6)
	attacker := dmgCreature(gs, 1, "Charging Ogre", 4, 6)
	attacker.Flags[flagAttacking] = 1
	if !resolveDamageResidual(gs, dmgSrc(0),
		"~ deals damage to target attacking creature equal to the number of equipment you control") {
		t.Fatal("clause should be handled")
	}
	if attacker.MarkedDamage != 2 {
		t.Errorf("attacker marked = %d, want 2", attacker.MarkedDamage)
	}
	if idle.MarkedDamage != 0 {
		t.Errorf("non-attacking creature must not be hit, marked=%d", idle.MarkedDamage)
	}
}

func TestResidualDamage_CountPlusOneCountersOnSource(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Life = 40
	src := dmgCreature(gs, 0, "Counter Pinger", 1, 1)
	src.Counters["+1/+1"] = 5
	if !resolveDamageResidual(gs, src,
		"it deals damage to any target equal to the number of +1/+1 counters on this creature") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[1].Life != 35 {
		t.Errorf("life = %d, want 35", gs.Seats[1].Life)
	}
}

func TestResidualDamage_CountOwnPowerToAnyTarget(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Life = 40
	src := dmgCreature(gs, 0, "Big Hitter", 6, 6)
	if !resolveDamageResidual(gs, src, "~ deals damage equal to its power to any target") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[1].Life != 34 {
		t.Errorf("life = %d, want 34", gs.Seats[1].Life)
	}
}

// ---------------------------------------------------------------------------
// Arm 3 — divided damage
// ---------------------------------------------------------------------------

func TestResidualDamage_DividedAmongUpToThreeTargets(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Life = 40
	a := dmgCreature(gs, 1, "Goblin A", 1, 1)
	b := dmgCreature(gs, 1, "Goblin B", 1, 1)
	if !resolveDamageResidual(gs, dmgSrc(0),
		"it deals 3 damage divided as you choose among one, two, or three targets") {
		t.Fatal("clause should be handled")
	}
	total := a.MarkedDamage + b.MarkedDamage + (40 - gs.Seats[1].Life)
	if total != 3 {
		t.Errorf("the full 3 damage must be divided and dealt, accounted %d (a=%d b=%d face=%d)",
			total, a.MarkedDamage, b.MarkedDamage, 40-gs.Seats[1].Life)
	}
	if a.MarkedDamage == 3 || b.MarkedDamage == 3 {
		t.Error("damage was dumped on a single target instead of divided")
	}
}

func TestResidualDamage_DividedCreatureOnlyAllToCreatures(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Life = 40
	a := dmgCreature(gs, 1, "Bear", 2, 2)
	b := dmgCreature(gs, 1, "Wall", 0, 3)
	if !resolveDamageResidual(gs, dmgSrc(0),
		"it deals 5 damage divided as you choose among any number of target creatures and/or planeswalkers your opponents control") {
		t.Fatal("clause should be handled")
	}
	if a.MarkedDamage+b.MarkedDamage != 5 {
		t.Errorf("all 5 must land on creatures, got %d + %d", a.MarkedDamage, b.MarkedDamage)
	}
	if gs.Seats[1].Life != 40 {
		t.Errorf("a creature-only division must not hit a player, life=%d", gs.Seats[1].Life)
	}
}

func TestResidualDamage_DividedCreatureOnlyNoTargetsRefused(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[1].Life = 40
	if resolveDamageResidual(gs, dmgSrc(0),
		"it deals 5 damage divided as you choose among any number of target creatures and/or planeswalkers your opponents control") {
		t.Fatal("with no legal creature target the clause must NOT be claimed")
	}
	if gs.Seats[1].Life != 40 {
		t.Error("no damage may be dealt when the division has no legal target")
	}
}

// ---------------------------------------------------------------------------
// Arms 4/5 — creature-subject damage
// ---------------------------------------------------------------------------

func TestResidualDamage_EachCreatureDealsItsPowerToItself(t *testing.T) {
	gs := newTestGame(t, 2)
	a := dmgCreature(gs, 0, "Mine", 2, 5)
	b := dmgCreature(gs, 1, "Theirs", 4, 9)
	if !resolveDamageResidual(gs, dmgSrc(0), "each creature deals damage to itself equal to its power") {
		t.Fatal("clause should be handled")
	}
	if a.MarkedDamage != 2 || b.MarkedDamage != 4 {
		t.Errorf("want 2 / 4 marked, got %d / %d", a.MarkedDamage, b.MarkedDamage)
	}
}

// TestResidualDamage_TargetCreatureDealsItsPowerToItself covers the exact
// wording that resolveResidualByText's reResDamageToSelf arm currently
// LOGS and does not execute ("damage_to_self" event, zero damage). Wired
// ahead of that arm, this handler actually deals the damage.
func TestResidualDamage_TargetCreatureDealsItsPowerToItself(t *testing.T) {
	gs := newTestGame(t, 2)
	victim := dmgCreature(gs, 1, "Ogre", 4, 9)
	if !resolveDamageResidual(gs, dmgSrc(0), "target creature deals damage to itself equal to its power") {
		t.Fatal("clause should be handled")
	}
	if victim.MarkedDamage != 4 {
		t.Errorf("marked = %d, want 4 (its own power)", victim.MarkedDamage)
	}
}

func TestResidualDamage_TargetCreatureDealsFixedDamageToItself(t *testing.T) {
	gs := newTestGame(t, 2)
	victim := dmgCreature(gs, 1, "Ogre", 3, 9)
	if !resolveDamageResidual(gs, dmgSrc(0), "target creature deals 6 damage to itself") {
		t.Fatal("clause should be handled")
	}
	if victim.MarkedDamage != 6 {
		t.Errorf("marked = %d, want 6", victim.MarkedDamage)
	}
}

func TestResidualDamage_OppCreatureDealsItsPowerToItsController(t *testing.T) {
	gs := newTestGame(t, 2)
	gs.Seats[0].Life, gs.Seats[1].Life = 40, 40
	dmgCreature(gs, 1, "Big", 6, 6)
	if !resolveDamageResidual(gs, dmgSrc(0),
		"target creature an opponent controls deals damage equal to its power to that player") {
		t.Fatal("clause should be handled")
	}
	if gs.Seats[1].Life != 34 {
		t.Errorf("the creature's own controller should take 6 (life 34), got %d", gs.Seats[1].Life)
	}
	if gs.Seats[0].Life != 40 {
		t.Errorf("we must not be damaged, life=%d", gs.Seats[0].Life)
	}
}

func TestResidualDamage_OppCreatureFightsSibling(t *testing.T) {
	gs := newTestGame(t, 2)
	big := dmgCreature(gs, 1, "Big", 5, 5)
	small := dmgCreature(gs, 1, "Small", 1, 2)
	if !resolveDamageResidual(gs, dmgSrc(0),
		"target creature an opponent controls deals damage equal to its power to another target creature that player controls") {
		t.Fatal("clause should be handled")
	}
	if small.MarkedDamage != 5 {
		t.Errorf("sibling should take 5, got %d", small.MarkedDamage)
	}
	if big.MarkedDamage != 0 {
		t.Errorf("the attacker must not damage itself, marked=%d", big.MarkedDamage)
	}
}

func TestResidualDamage_OppCreatureFightsSibling_NeedsTwo(t *testing.T) {
	gs := newTestGame(t, 2)
	lonely := dmgCreature(gs, 1, "Lonely", 5, 5)
	if resolveDamageResidual(gs, dmgSrc(0),
		"target creature an opponent controls deals damage equal to its power to another target creature that player controls") {
		t.Fatal("must not be claimed with only one creature to choose from")
	}
	if lonely.MarkedDamage != 0 {
		t.Error("no damage may be dealt without two legal targets")
	}
}

// ---------------------------------------------------------------------------
// Refusals — wordings we read but must NOT claim
// ---------------------------------------------------------------------------

func TestResidualDamage_RefusesUnexecutableWordings(t *testing.T) {
	cases := []string{
		// Replacement effects — need §614 registration + an antecedent.
		"it deals double that damage instead",
		"it deals that much damage plus 1 to that permanent or player instead",
		"~ deals 4 damage instead",
		// Unresolvable antecedent: no trigger context reaches the matcher.
		"~ deals 3 damage to that creature's controller",
		"it deals 3 damage to that player",
		"this creature deals 2 damage to that creature's controller",
		"~ deals that much damage to any target",
		// Variable amounts.
		"this creature deals x damage to any target, where x is the number of cards revealed this way",
		"~ deals x damage to each opponent",
		// Combat-context targets we cannot bind.
		"it deals damage to defending player equal to the number of artifacts they control",
		"this creature deals 4 damage to each creature blocking it",
		// Unrecognized count bases.
		"~ deals damage to any target equal to the greatest mana value among permanents you control",
		"it deals damage to any target equal to the number of zubera that died this turn",
		"~ deals damage to each player equal to the number of creatures of that color that player controls",
		// Compound clauses whose second half we would silently drop.
		"it deals 1 damage to any target. return ~ to its owner's hand.",
		"~ deals damage to each opponent who controls more lands than you equal to the difference. then create a number of treasure tokens equal to the damage dealt this way",
		// Quoted ability grants, not a resolution.
		`each opponent gets an emblem with "at the beginning of your upkeep, this emblem deals 1 damage to you."`,
		// Static/recurring wrappers.
		"each turn, this enchantment deals 2 damage to that player",
		// Not a damage clause at all.
		"draw a card",
	}
	for _, raw := range cases {
		gs := newTestGame(t, 3)
		for i := range gs.Seats {
			gs.Seats[i].Life = 40
		}
		dmgCreature(gs, 1, "Ogre", 3, 3)
		dmgCreature(gs, 1, "Bear", 2, 2)
		if resolveDamageResidual(gs, dmgSrc(0), raw) {
			t.Errorf("must NOT claim %q", raw)
			continue
		}
		for i := range gs.Seats {
			if gs.Seats[i].Life != 40 {
				t.Errorf("%q: refused clause still changed seat %d life to %d", raw, i, gs.Seats[i].Life)
			}
		}
		for _, p := range gs.Seats[1].Battlefield {
			if p.MarkedDamage != 0 {
				t.Errorf("%q: refused clause still marked damage", raw)
			}
		}
	}
}

func TestResidualDamage_NilSafety(t *testing.T) {
	if resolveDamageResidual(nil, nil, "~ deals 2 damage to each opponent") {
		t.Error("nil state must be refused")
	}
	gs := newTestGame(t, 2)
	if resolveDamageResidual(gs, nil, "~ deals 2 damage to each opponent") {
		t.Error("nil source must be refused")
	}
}
