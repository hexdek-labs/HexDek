package per_card

import (
	"github.com/hexdek/hexdek/internal/gameengine"
)

// gelatinous_cube.go — Gelatinous Cube.
//
// Oracle text (prod ast_dataset.jsonl):
//
//	Engulf — When this creature enters, exile target non-Ooze creature an
//	opponent controls until this creature leaves the battlefield.
//	Dissolve — {X}{B}: Put target creature card with mana value X exiled
//	with this creature into its owner's graveyard.
//
// The exporter kept Engulf as a parsed_tail static (never a trigger) and
// Dissolve as an untargeted residual, so nothing was ever exiled and
// Dissolve did nothing (#1399). Engulf uses the Banisher Priest family's
// linked exile (returns when the Cube leaves); Dissolve moves a card
// exiled with this Cube whose mana value is X to its owner's graveyard.

func init() {
	registerGelatinousCube(Global())
	AddResetHook(registerGelatinousCube)
}

func registerGelatinousCube(r *Registry) {
	if r == nil {
		return
	}
	r.OnETB("Gelatinous Cube", gelatinousCubeEngulf)
	r.OnTrigger("Gelatinous Cube", "permanent_ltb", ltbReturnLinkedExile)
	r.OnActivated("Gelatinous Cube", gelatinousCubeDissolve)
	r.OwnsActivatedEffect("Gelatinous Cube", 1)
}

func gelatinousCubeEngulf(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "gelatinous_cube_engulf"
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	var best *gameengine.Permanent
	bestScore := -1
	for _, opp := range gs.Opponents(perm.Controller) {
		if gs.Seats[opp] == nil {
			continue
		}
		for _, p := range gs.Seats[opp].Battlefield {
			if p == nil || p.Card == nil || p.PhasedOut || !gs.IsCreatureOf(p) || cardHasSubtype(p.Card, "ooze") {
				continue
			}
			if !gameengine.CanBeTargetedBy(gs, p, perm.Controller) {
				continue
			}
			if score := gs.PowerOf(p)*10 + p.Card.CMC; score > bestScore {
				best, bestScore = p, score
			}
		}
	}
	if best == nil {
		emitFail(gs, slug, perm.Card.DisplayName(), "no_non_ooze_creature_target", nil)
		return
	}
	name := best.Card.DisplayName()
	exileLinkedPermanent(gs, perm, best)
	emit(gs, slug, perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"target": name,
	})
}

func gelatinousCubeDissolve(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "gelatinous_cube_dissolve"
	if gs == nil || src == nil || src.Card == nil {
		return
	}
	x, _ := ctx["x"].(int)
	for _, c := range src.LinkedExile {
		if c == nil || !cardHasType(c, "creature") || cardCMC(c) != x {
			continue
		}
		owner := c.Owner
		if owner < 0 || owner >= len(gs.Seats) || !cardInZone(gs.Seats[owner].Exile, c) {
			continue
		}
		gameengine.MoveCard(gs, c, owner, "exile", "graveyard", slug)
		emit(gs, slug, src.Card.DisplayName(), map[string]interface{}{
			"seat": src.Controller,
			"card": c.DisplayName(),
			"x":    x,
		})
		return
	}
	emitFail(gs, slug, src.Card.DisplayName(), "no_exiled_card_with_mana_value_x", map[string]interface{}{"x": x})
}
