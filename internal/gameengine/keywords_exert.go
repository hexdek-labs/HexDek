package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// keywords_exert.go — Exert (CR §701.43, Amonkhet 2017).
//
// CR §701.43d: "You may exert [this creature] as it attacks" is a special
//                action a player may take as they declare attackers.
// CR §701.43a: "An exerted creature won't untap during your next untap step."
//                (A one-time skip, consumed by exactly that one untap step;
//                it untaps normally thereafter.)
// Cards with exert grant a bonus or trigger an ability when exerted.
//
// Engine model (mirrors the SaddleMount / enlist explicit-action primitives —
// a validated, optional action the caller drives; auto-offering the exert
// choice in the live DeclareAttackers/AI is a separate wiring step):
//
//   - HasExert       — thin keyword reader.
//   - ExertCreature  — exert an ATTACKING creature: set the one-shot
//                      skip-next-untap flag and fire the "exert" trigger for
//                      the "when you exert this creature, [bonus]" payoff.
//
// The skip flag is `exert_skip_next_untap` — deliberately DISTINCT from the
// permanent `skip_untap` flag (Basalt/Grim Monolith, which never untap on
// their own). UntapAll consumes (deletes) the exert flag after skipping one
// untap, so the creature untaps normally on the following untap step.

// HasExert reports whether the card has the exert keyword.
func HasExert(card *Card) bool {
	return cardHasKeywordByName(card, "exert")
}

// ExertCreature exerts `perm` as it attacks (CR §701.43). Only an attacking
// creature can be exerted (the action is taken "as it attacks"); exert is
// optional, so the caller decides whether to call this. On success the
// creature is flagged to skip its controller's next untap step (one-shot) and
// the "exert" trigger fires for any "when you exert this creature, [bonus]"
// ability. Returns true if the creature was exerted.
func ExertCreature(gs *GameState, perm *Permanent) bool {
	if gs == nil || perm == nil || perm.Card == nil {
		return false
	}
	if !perm.IsCreature() {
		return false
	}
	// CR §701.43d — a creature can only be exerted as it attacks.
	if !perm.IsAttacking() {
		return false
	}
	if perm.Flags == nil {
		perm.Flags = map[string]int{}
	}
	// Already exerted this combat — don't re-fire the trigger.
	if perm.Flags["exert_skip_next_untap"] > 0 {
		return false
	}
	// One-shot skip-next-untap (consumed by exactly one untap step in
	// UntapAll), distinct from the permanent `skip_untap` of Basalt/Grim
	// Monolith.
	perm.Flags["exert_skip_next_untap"] = 1

	gs.LogEvent(Event{
		Kind:   "exert",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"rule": "701.43",
		},
	})
	// "When you exert this creature, [bonus]" — the you_exert_creature → exert
	// alias family. Per-card payoffs consume this.
	FireCardTrigger(gs, "exert", map[string]interface{}{
		"perm":       perm,
		"card":       perm.Card,
		"controller": perm.Controller,
	})
	return true
}

// reExertAsItAttacks: "you may exert this creature / ~ / it as it attacks"
// (27 cards; Combat Celebrant prefixes "If this creature hasn't been
// exerted this turn, ").
var reExertAsItAttacks = regexp.MustCompile(`you may exert (?:it|this creature|~) as it attacks`)

// ExertChooser is an optional Hat capability: whether to exert an
// attacking creature that may be exerted as it attacks. A Hat without it
// never exerts (the engine's choice so far).
type ExertChooser interface {
	ChooseExert(gs *GameState, seatIdx int, attacker *Permanent) bool
}

// canExertAsItAttacks: the creature has exert, or the printed "If this
// creature hasn't been exerted this turn, you may exert it as it attacks"
// (Combat Celebrant), which the export keeps as an if-tail static.
func canExertAsItAttacks(card *Card) (exertIdx int, ok bool) {
	if card == nil || card.AST == nil {
		return -1, false
	}
	for i, ab := range card.AST.Abilities {
		if k, isKw := ab.(*gameast.Keyword); isKw && strings.EqualFold(k.Name, "exert") {
			return i, true
		}
		if st, isSt := ab.(*gameast.Static); isSt && reExertAsItAttacks.MatchString(strings.ToLower(st.Raw)) {
			return i, true
		}
	}
	return -1, false
}

// ApplyExertForAttackers offers each declared attacker that can be exerted
// to its controller (CR 701.43d: as it attacks). An exerted creature's
// "When you do, ..." / "When you exert this creature, ..." abilities go on
// the stack.
func ApplyExertForAttackers(gs *GameState, seatIdx int, declared []*Permanent) {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return
	}
	chooser, ok := gs.Seats[seatIdx].Hat.(ExertChooser)
	if !ok {
		return
	}
	for _, p := range declared {
		if p == nil || p.Card == nil || gs.HasLostAllAbilities(p) {
			continue
		}
		idx, can := canExertAsItAttacks(p.Card)
		// "hasn't been exerted this turn": ExertCreature refuses a creature
		// still carrying its one-shot skip-untap flag.
		if !can || !chooser.ChooseExert(gs, seatIdx, p) {
			continue
		}
		if !ExertCreature(gs, p) {
			continue
		}
		// The reflexive "When you do, ..." right after the exert sentence.
		if idx+1 < len(p.Card.AST.Abilities) {
			if tr, isTr := p.Card.AST.Abilities[idx+1].(*gameast.Triggered); isTr && tr.Effect != nil &&
				strings.EqualFold(tr.Trigger.Event, "when_you_do") {
				PushTriggeredAbilityNode(gs, p, tr)
			}
		}
		// "Whenever you exert a creature, ..." (Vizier of the True,
		// Resolute Survivors) on any of the controller's permanents.
		for _, q := range gs.Seats[seatIdx].Battlefield {
			if q == nil || q.Card == nil || q.Card.AST == nil || gs.HasLostAllAbilities(q) {
				continue
			}
			for _, ab := range q.Card.AST.Abilities {
				if tr, isTr := ab.(*gameast.Triggered); isTr && tr.Effect != nil &&
					(strings.EqualFold(tr.Trigger.Event, "you_exert_creature") || strings.EqualFold(tr.Trigger.Event, "exert")) {
					PushTriggeredAbilityNode(gs, q, tr)
				}
			}
		}
	}
}
