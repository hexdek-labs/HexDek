package gameengine

// Tests for residual_removal_r179.go.
//
// Every assertion below was calibrated by stubbing the arm under test to
// `return false` and confirming the test turns RED, then restoring it and
// confirming GREEN. The calibrated arms are listed in NOTES.md.

import (
	"math/rand"
	"testing"

	"github.com/hexdek/hexdek/internal/gameast"
)

// ---------------------------------------------------------------------------
// fixtures
// ---------------------------------------------------------------------------

func r179RemovalGame(t *testing.T) *GameState {
	t.Helper()
	gs := NewGameState(2, rand.New(rand.NewSource(7)), nil)
	gs.Active = 0
	return gs
}

// r179Perm puts a permanent of the given types on seat's battlefield.
func r179Perm(gs *GameState, seat int, name string, types ...string) *Permanent {
	c := &Card{
		Name:          name,
		Owner:         seat,
		Types:         types,
		BasePower:     2,
		BaseToughness: 2,
	}
	p := &Permanent{
		Card:       c,
		Controller: seat,
		Timestamp:  gs.NextTimestamp(),
		Counters:   map[string]int{},
		Flags:      map[string]int{},
	}
	gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, p)
	return p
}

func r179OnBattlefield(gs *GameState, p *Permanent) bool {
	return permanentOnBattlefield(gs, p)
}

func r179InGraveyard(gs *GameState, seat int, name string) bool {
	for _, c := range gs.Seats[seat].Graveyard {
		if c != nil && c.Name == name {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// destroy
// ---------------------------------------------------------------------------

// "destroy it" — the antecedent in a trigger tail is an opposing permanent.
// The old behaviour for this text was no arm at all (false, nothing happens).
func TestR179_Destroy_Pronoun_DestroysOpponentPermanent(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	victim := r179Perm(gs, 1, "Victim", "creature")

	if !resolveRemovalResidual(gs, src, "destroy it") {
		t.Fatal("resolveRemovalResidual(destroy it) = false, want true")
	}
	if r179OnBattlefield(gs, victim) {
		t.Error("victim still on the battlefield after destroy")
	}
	if !r179InGraveyard(gs, 1, "Victim") {
		t.Error("victim not in its owner's graveyard")
	}
}

// "destroy this aura" — self-reference resolves to the source.
func TestR179_Destroy_Self(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Self Aura", "enchantment", "aura")

	if !resolveRemovalResidual(gs, src, "destroy this aura") {
		t.Fatal("destroy this aura = false, want true")
	}
	if r179OnBattlefield(gs, src) {
		t.Error("source aura still on the battlefield")
	}
}

// REQUIRED: destroy must not kill an indestructible creature. Two surfaces —
// the flag grant that DestroyPermanent's own guard sees, and the AST-keyword
// grant that it does NOT (only the layer-aware gs.HasKeywordOf reader finds
// it). Both must survive, and the arm must report no mutation.
func TestR179_Destroy_IndestructibleSurvives(t *testing.T) {
	t.Run("flag_grant", func(t *testing.T) {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Source", "enchantment")
		tough := r179Perm(gs, 1, "Darksteel Colossus", "creature")
		tough.Flags["kw:indestructible"] = 1

		if resolveRemovalResidual(gs, src, "destroy it") {
			t.Error("destroy returned true against an indestructible permanent")
		}
		if !r179OnBattlefield(gs, tough) {
			t.Error("indestructible permanent was destroyed")
		}
	})

	t.Run("layer_aware_keyword", func(t *testing.T) {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Source", "enchantment")
		tough := r179Perm(gs, 1, "Printed Indestructible", "creature")
		// No Flags / GrantedAbilities / counters: p.IsIndestructible() is
		// blind to this, only GetEffectiveCharacteristics sees it.
		tough.Card.AST = &gameast.CardAST{
			Name:      "Printed Indestructible",
			Abilities: []gameast.Ability{&gameast.Keyword{Name: "indestructible"}},
		}
		if tough.IsIndestructible() {
			t.Fatal("fixture invalid: the layer-blind reader already sees this grant")
		}
		if !gs.HasKeywordOf(tough, "indestructible") {
			t.Fatal("fixture invalid: the layer-aware reader does not see the grant")
		}

		if resolveRemovalResidual(gs, src, "destroy it") {
			t.Error("destroy returned true against a layer-granted indestructible")
		}
		if !r179OnBattlefield(gs, tough) {
			t.Error("layer-granted indestructible permanent was destroyed")
		}
	})
}

// Destroy must interact with regeneration shields: the shield replaces the
// destruction, the permanent survives tapped, and the arm reports no kill.
func TestR179_Destroy_RegenerationShieldReplaces(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	victim := r179Perm(gs, 1, "Regenerator", "creature")
	GrantRegenerationShield(gs, victim)

	if resolveRemovalResidual(gs, src, "destroy it") {
		t.Error("destroy returned true although the shield replaced it")
	}
	if !r179OnBattlefield(gs, victim) {
		t.Fatal("regenerated permanent left the battlefield")
	}
	if !victim.Tapped {
		t.Error("regeneration did not tap the permanent")
	}
	if victim.Flags["regeneration_shield"] != 0 {
		t.Errorf("shield not consumed: %d", victim.Flags["regeneration_shield"])
	}
}

// "destroy all creatures" — mass destruction across both seats.
func TestR179_Destroy_AllCreatures(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Wrath Source", "enchantment")
	mine := r179Perm(gs, 0, "Mine", "creature")
	theirs := r179Perm(gs, 1, "Theirs", "creature")
	land := r179Perm(gs, 1, "Their Land", "land")

	if !resolveRemovalResidual(gs, src, "destroy all creatures") {
		t.Fatal("destroy all creatures = false, want true")
	}
	if r179OnBattlefield(gs, mine) || r179OnBattlefield(gs, theirs) {
		t.Error("a creature survived the mass destroy")
	}
	if !r179OnBattlefield(gs, land) {
		t.Error("a land was destroyed by 'destroy all creatures'")
	}
	if !r179OnBattlefield(gs, src) {
		t.Error("the non-creature source was destroyed")
	}
}

// "destroy all creatures other than this creature" — the "other" exclusion
// must spare the source.
func TestR179_Destroy_AllOtherSparesSource(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Survivor", "creature")
	theirs := r179Perm(gs, 1, "Theirs", "creature")

	if !resolveRemovalResidual(gs, src, "destroy all creatures other than this creature") {
		t.Fatal("arm returned false")
	}
	if !r179OnBattlefield(gs, src) {
		t.Error("the source was destroyed by an 'other than this creature' mass destroy")
	}
	if r179OnBattlefield(gs, theirs) {
		t.Error("the opposing creature survived")
	}
}

// "destroy x target creatures" with X unresolvable must NOT mutate and must
// return false, so the node stays visible on the telemetry census.
func TestR179_Destroy_XZero_NoMutationReturnsFalse(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	victim := r179Perm(gs, 1, "Victim", "creature")

	if resolveRemovalResidual(gs, src, "destroy x target creatures") {
		t.Error("arm returned true with X = 0")
	}
	if !r179OnBattlefield(gs, victim) {
		t.Error("a permanent was destroyed with X = 0")
	}

	gs.Flags["x"] = 1
	if !resolveRemovalResidual(gs, src, "destroy x target creatures") {
		t.Fatal("arm returned false with X = 1")
	}
	if r179OnBattlefield(gs, victim) {
		t.Error("X = 1 destroyed nothing")
	}
}

// ---------------------------------------------------------------------------
// sacrifice
// ---------------------------------------------------------------------------

// "sacrifice this creature" / "sacrifice it" — the source leaves.
func TestR179_Sacrifice_Self(t *testing.T) {
	for _, text := range []string{"sacrifice this creature", "sacrifice it", "sacrifice ~"} {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Self", "creature")
		if !resolveRemovalResidual(gs, src, text) {
			t.Fatalf("%q = false, want true", text)
		}
		if r179OnBattlefield(gs, src) {
			t.Errorf("%q: source still on the battlefield", text)
		}
		if !r179InGraveyard(gs, 0, "Self") {
			t.Errorf("%q: source not in graveyard", text)
		}
	}
}

// Sacrifice ignores indestructible — it is NOT destruction.
func TestR179_Sacrifice_IgnoresIndestructible(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Indestructible Self", "creature")
	src.Flags["kw:indestructible"] = 1

	if !resolveRemovalResidual(gs, src, "sacrifice this creature") {
		t.Fatal("sacrifice returned false for an indestructible source")
	}
	if r179OnBattlefield(gs, src) {
		t.Error("indestructible permanent survived a sacrifice")
	}
}

// Sacrifice ignores regeneration shields too.
func TestR179_Sacrifice_IgnoresRegenerationShield(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Shielded Self", "creature")
	GrantRegenerationShield(gs, src)

	if !resolveRemovalResidual(gs, src, "sacrifice this creature") {
		t.Fatal("sacrifice returned false for a shielded source")
	}
	if r179OnBattlefield(gs, src) {
		t.Error("a regeneration shield saved a permanent from a sacrifice")
	}
}

// "sacrifice all creatures you control" — controller's board only.
func TestR179_Sacrifice_AllYouControl(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	mine := r179Perm(gs, 0, "Mine", "creature")
	theirs := r179Perm(gs, 1, "Theirs", "creature")

	if !resolveRemovalResidual(gs, src, "sacrifice all creatures you control") {
		t.Fatal("arm returned false")
	}
	if r179OnBattlefield(gs, mine) {
		t.Error("controller's creature survived")
	}
	if !r179OnBattlefield(gs, theirs) {
		t.Error("an opponent's creature was sacrificed by a 'you control' clause")
	}
}

// "sacrifice any number of creatures" is a player choice whose legal minimum
// is zero. The arm must decline rather than invent "all".
//
// The "you control" variant is the one that isolates the anyNumber guard: for
// the bare wording the control guard (control != 1) already declines, so only
// this form proves the anyNumber check is load-bearing.
func TestR179_Sacrifice_AnyNumberDeclines(t *testing.T) {
	for _, text := range []string{
		"sacrifice any number of creatures",
		"sacrifice any number of creatures you control",
	} {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Source", "enchantment")
		mine := r179Perm(gs, 0, "Mine", "creature")

		if resolveRemovalResidual(gs, src, text) {
			t.Errorf("%q returned true for an 'any number of' choice", text)
		}
		if !r179OnBattlefield(gs, mine) {
			t.Errorf("%q sacrificed a permanent", text)
		}
	}
}

// "its controller sacrifices a creature of their choice" names a seat this
// residual cannot identify — it must stay on the census.
func TestR179_Sacrifice_ForeignControllerDeclines(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	r179Perm(gs, 1, "Theirs", "creature")

	if resolveRemovalResidual(gs, src, "its controller sacrifices a creature of their choice") {
		t.Error("arm claimed to handle an 'its controller sacrifices' wording")
	}
}

// ---------------------------------------------------------------------------
// tap — the arm that shadows the log-only reResTapTarget
// ---------------------------------------------------------------------------

// The defect this file exists to remove: "tap target creature" reached an arm
// that logged tap_target and tapped nothing.
func TestR179_Tap_TargetCreatureActuallyTaps(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Tapper", "enchantment")
	victim := r179Perm(gs, 1, "Victim", "creature")

	if !resolveRemovalResidual(gs, src, "tap target creature") {
		t.Fatal("tap target creature = false, want true")
	}
	if !victim.Tapped {
		t.Error("the target creature was not tapped")
	}
}

// REQUIRED combat-behaviour check: the tap arm's effect is observable in
// combat, not merely as a flag. A creature this arm taps can no longer be
// declared as an attacker (canAttackGS, combat.go).
func TestR179_Tap_ChangesCombatLegality(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Tapper", "enchantment")
	victim := r179Perm(gs, 1, "Would-Be Attacker", "creature")

	if !canAttackGS(gs, victim) {
		t.Fatal("fixture invalid: creature could not attack before the tap")
	}
	if !resolveRemovalResidual(gs, src, "tap target creature") {
		t.Fatal("tap arm returned false")
	}
	if canAttackGS(gs, victim) {
		t.Error("a tapped creature is still a legal attacker — the tap had no combat effect")
	}
}

// "tap x target creatures" — X-scaled count, resolved through evalNumber.
func TestR179_Tap_XTargets(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Tapper", "enchantment")
	a := r179Perm(gs, 1, "A", "creature")
	b := r179Perm(gs, 1, "B", "creature")
	c := r179Perm(gs, 1, "C", "creature")

	if resolveRemovalResidual(gs, src, "tap x target creatures") {
		t.Error("arm returned true with X = 0")
	}
	if a.Tapped || b.Tapped || c.Tapped {
		t.Error("something was tapped with X = 0")
	}

	gs.Flags["x"] = 2
	if !resolveRemovalResidual(gs, src, "tap x target creatures") {
		t.Fatal("arm returned false with X = 2")
	}
	tapped := 0
	for _, p := range []*Permanent{a, b, c} {
		if p.Tapped {
			tapped++
		}
	}
	if tapped != 2 {
		t.Errorf("tapped %d creatures, want exactly 2 (X = 2)", tapped)
	}
}

// Compound: "tap target creature an opponent controls and put a stun counter
// on it" — BOTH halves execute, the counter via PutCountersTriggered.
func TestR179_Tap_WithStunCounterCompound(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Tapper", "enchantment")
	victim := r179Perm(gs, 1, "Victim", "creature")

	text := "tap target creature an opponent controls and put a stun counter on it"
	if !resolveRemovalResidual(gs, src, text) {
		t.Fatal("arm returned false")
	}
	if !victim.Tapped {
		t.Error("the tap half did not run")
	}
	if victim.Counters["stun"] != 1 {
		t.Errorf("stun counters = %d, want 1 — the counter half did not run", victim.Counters["stun"])
	}
}

// A compound whose second half this file cannot execute must return FALSE.
// Executing only the tap would silently drop the rest, which is strictly
// worse than leaving the whole node on the census.
//
// NOTE on calibration: stubbing r179HasUnhandledConjunction alone does NOT
// turn this red — the strict base whitelist in parseR179TypePhrase declines
// these bodies anyway, because the trailing clause ends up inside the base
// string and fails r179BaseOK. The explicit guard is defence in depth against
// a future loosening of the parser, not the decisive check today.
func TestR179_Tap_UnhandledCompoundDeclines(t *testing.T) {
	for _, text := range []string{
		"tap enchanted creature and remove all counters from it",
		"tap enchanted creature, then proliferate",
		"tap enchanted creature and remove it from combat",
		"tap this creature unless you pay {3}",
	} {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Aura", "enchantment", "aura")
		host := r179Perm(gs, 1, "Host", "creature")
		src.AttachedTo = host

		if resolveRemovalResidual(gs, src, text) {
			t.Errorf("%q returned true", text)
		}
		if host.Tapped || src.Tapped {
			t.Errorf("%q tapped something while dropping its other half", text)
		}
	}
}

// ---------------------------------------------------------------------------
// untap
// ---------------------------------------------------------------------------

// "untap all creatures you control" — controller's board only, and only
// permanents that were actually tapped count as a mutation.
func TestR179_Untap_AllYouControl(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	mine := r179Perm(gs, 0, "Mine", "creature")
	theirs := r179Perm(gs, 1, "Theirs", "creature")
	mine.Tapped = true
	theirs.Tapped = true

	if !resolveRemovalResidual(gs, src, "untap all creatures you control") {
		t.Fatal("arm returned false")
	}
	if mine.Tapped {
		t.Error("controller's creature stayed tapped")
	}
	if !theirs.Tapped {
		t.Error("an opponent's creature was untapped by a 'you control' clause")
	}
}

// An untap subject with NO control clause defaults to the controller's own
// board — untap is beneficial, and a residual that untapped an opponent's
// creature would be strictly harmful to its controller. Two tapped creatures
// exist (one per seat) and two targets are asked for, so without the default
// both would be untapped.
func TestR179_Untap_NoControlClauseDefaultsToYouControl(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	mine := r179Perm(gs, 0, "Mine", "creature")
	theirs := r179Perm(gs, 1, "Theirs", "creature")
	mine.Tapped = true
	theirs.Tapped = true

	if !resolveRemovalResidual(gs, src, "untap two target creatures") {
		t.Fatal("arm returned false")
	}
	if mine.Tapped {
		t.Error("the controller's creature stayed tapped")
	}
	if !theirs.Tapped {
		t.Error("an opponent's creature was untapped by an unqualified untap")
	}
}

// Untap routes through UntapPermanent, so a stun counter is removed instead
// (CR §122.4 per keywords_inspired.go) and the permanent stays tapped.
func TestR179_Untap_RespectsStunCounter(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	mine := r179Perm(gs, 0, "Stunned", "creature")
	mine.Tapped = true
	mine.Counters["stun"] = 1

	resolveRemovalResidual(gs, src, "untap all creatures you control")
	if !mine.Tapped {
		t.Error("a stun-countered permanent was untapped")
	}
	if mine.Counters["stun"] != 0 {
		t.Errorf("stun counter not consumed: %d", mine.Counters["stun"])
	}
}

// "untap equipped creature" — the attachment host.
func TestR179_Untap_EquippedCreature(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Equipment", "artifact", "equipment")
	host := r179Perm(gs, 0, "Host", "creature")
	host.Tapped = true
	src.AttachedTo = host

	if !resolveRemovalResidual(gs, src, "untap equipped creature") {
		t.Fatal("arm returned false")
	}
	if host.Tapped {
		t.Error("the equipped creature stayed tapped")
	}
}

// Nothing tapped → nothing mutated → false.
func TestR179_Untap_NothingTappedReturnsFalse(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Source", "enchantment")
	r179Perm(gs, 0, "Mine", "creature")

	if resolveRemovalResidual(gs, src, "untap all creatures you control") {
		t.Error("arm returned true without untapping anything")
	}
}

// ---------------------------------------------------------------------------
// counter target spell
// ---------------------------------------------------------------------------

func TestR179_CounterTargetInstantOrSorcery(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Counter Source", "enchantment")
	spell := &StackItem{
		ID:         1,
		Controller: 1,
		Kind:       "spell",
		Card:       &Card{Name: "Opposing Sorcery", Owner: 1, Types: []string{"sorcery"}},
	}
	gs.Stack = append(gs.Stack, spell)

	if !resolveRemovalResidual(gs, src, "counter target instant or sorcery spell") {
		t.Fatal("arm returned false")
	}
	if !spell.Countered {
		t.Error("the spell was not countered")
	}
}

// A creature spell is not an instant or sorcery — nothing is countered.
func TestR179_CounterTargetInstantOrSorcery_WrongType(t *testing.T) {
	gs := r179RemovalGame(t)
	src := r179Perm(gs, 0, "Counter Source", "enchantment")
	spell := &StackItem{
		ID:         1,
		Controller: 1,
		Kind:       "spell",
		Card:       &Card{Name: "Opposing Creature", Owner: 1, Types: []string{"creature"}},
	}
	gs.Stack = append(gs.Stack, spell)

	if resolveRemovalResidual(gs, src, "counter target instant or sorcery spell") {
		t.Error("arm countered a creature spell")
	}
	if spell.Countered {
		t.Error("the creature spell was countered")
	}
}

// ---------------------------------------------------------------------------
// what this file deliberately does NOT claim
// ---------------------------------------------------------------------------

// No combat-restriction flag is written by this file. Flags["cant_block"] has
// no engine-side reader at all and Flags["must_attack"]'s only gate
// (MustAttackIfAble) requires IsGoaded, so writing either would be a silent
// no-op. These wordings must return false AND leave the flags unset.
func TestR179_NoDeadCombatRestrictionFlags(t *testing.T) {
	for _, text := range []string{
		"target creature can't block this turn",
		"it can't attack or block this turn",
		"target creature attacks this turn if able",
	} {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Source", "enchantment")
		victim := r179Perm(gs, 1, "Victim", "creature")

		if resolveRemovalResidual(gs, src, text) {
			t.Errorf("%q returned true", text)
		}
		for _, key := range []string{"cant_block", "must_attack", "cant_attack", "detained"} {
			if victim.Flags[key] != 0 {
				t.Errorf("%q wrote reader-less flag %q", text, key)
			}
		}
	}
}

// Damage-prevention tails ("prevent that damage") carry no reference to the
// in-flight damage event; this signature cannot reach it, so they stay on the
// census rather than being faked with a turn-long shield.
func TestR179_PreventTailsDeclined(t *testing.T) {
	for _, text := range []string{
		"prevent that damage",
		"prevent 1 of that damage",
		"prevent all but 1 of that damage",
	} {
		gs := r179RemovalGame(t)
		src := r179Perm(gs, 0, "Source", "enchantment")
		if resolveRemovalResidual(gs, src, text) {
			t.Errorf("%q returned true", text)
		}
		if len(gs.PreventionShields) != 0 {
			t.Errorf("%q registered a prevention shield", text)
		}
	}
}

// An unrecognized adjective must fail the whole parse rather than silently
// widening the effect ("snow lands" must not read as "lands").
func TestR179_UnknownAdjectiveDoesNotWiden(t *testing.T) {
	gs := r179RemovalGame(t)
	gs.Flags["x"] = 2
	src := r179Perm(gs, 0, "Source", "enchantment")
	land := r179Perm(gs, 1, "Plain Land", "land")

	if resolveRemovalResidual(gs, src, "destroy x target snow lands") {
		t.Error("arm returned true for an unmodellable 'snow' filter")
	}
	if !r179OnBattlefield(gs, land) {
		t.Error("a non-snow land was destroyed by 'destroy x target snow lands'")
	}
}
