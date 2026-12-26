package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// Saheeli, Sublime Artificer — {1}{U/R}{U/R} Legendary Planeswalker.
//
//	Whenever you cast a noncreature spell, create a 1/1 colorless Servo
//	artifact creature token.
//	−2: Target artifact you control becomes a copy of another target
//	artifact or creature you control until end of turn, except it's an
//	artifact in addition to its other types.
//
// The −2 parsed to a "becomes_copy:" parsed_effect_residual: loyalty was
// paid and nothing happened (tape r6 g503 #436-441, #588-593). The Servo
// trigger is a plain AST trigger and is left alone.
//
// Target policy: the artifact that becomes the copy is the cheapest one
// you control (tokens first); the copied permanent is the most expensive
// other nonlegendary artifact or creature you control (a legendary copy
// would put two of the same legend under your control).
func init() {
	registerSaheeliSublimeArtificer(Global())
	AddResetHook(registerSaheeliSublimeArtificer)
}

func registerSaheeliSublimeArtificer(r *Registry) {
	r.OnActivated("Saheeli, Sublime Artificer", saheeliSublimeMinusTwo)
	r.OwnsActivatedEffect("Saheeli, Sublime Artificer")
	// The −2 needs two distinct targets (CR 602.2b); with one artifact and
	// nothing else it was activated and lost 2 loyalty for nothing (tape
	// r13 g1206 #121, #200: per_card_failed no_second_target).
	gameengine.RegisterActivationPolicy("Saheeli, Sublime Artificer", 1, gameengine.ActivationPolicy{
		TargetsAvailable: func(gs *gameengine.GameState, seat int, _ *gameengine.Permanent) bool {
			subject, source := saheeliSublimeTargets(gs, seat)
			return subject != nil && source != nil
		},
	})
}

// saheeliSublimeTargets picks the −2's two targets per the target policy
// above; either is nil when there is none.
func saheeliSublimeTargets(gs *gameengine.GameState, seat int) (subject, source *gameengine.Permanent) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil, nil
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut || !gs.HasTypeOf(p, "artifact") || !gameengine.CanBeTargetedBy(gs, p, seat) {
			continue
		}
		if subject == nil || saheeliCheaper(p, subject) {
			subject = p
		}
	}
	if subject == nil {
		return nil, nil
	}
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p == subject || p.Card == nil || p.PhasedOut || p.IsLegendary() {
			continue
		}
		if !gs.HasTypeOf(p, "artifact") && !gs.HasTypeOf(p, "creature") {
			continue
		}
		if !gameengine.CanBeTargetedBy(gs, p, seat) {
			continue
		}
		if source == nil || gameengine.ManaCostOf(p.Card) > gameengine.ManaCostOf(source.Card) {
			source = p
		}
	}
	return subject, source
}

func saheeliSublimeMinusTwo(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "saheeli_sublime_artificer_minus_two"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	subject, source := saheeliSublimeTargets(gs, seat)
	if subject == nil {
		emitFail(gs, slug, "Saheeli, Sublime Artificer", "no_artifact_to_change", nil)
		return
	}
	if source == nil {
		emitFail(gs, slug, "Saheeli, Sublime Artificer", "no_second_target", nil)
		return
	}
	before := subject.Card.DisplayName()
	gameengine.CopyPermanentLayeredWithTypes(gs, subject, source, gameengine.DurationEndOfTurn, "artifact")
	emit(gs, slug, "Saheeli, Sublime Artificer", map[string]interface{}{
		"seat":    seat,
		"subject": before,
		"copy_of": source.Card.DisplayName(),
	})
}

// saheeliCheaper: tokens before nontokens, then lower mana value.
func saheeliCheaper(a, b *gameengine.Permanent) bool {
	if a.IsToken() != b.IsToken() {
		return a.IsToken()
	}
	return gameengine.ManaCostOf(a.Card) < gameengine.ManaCostOf(b.Card)
}
