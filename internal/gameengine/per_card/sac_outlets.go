package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// ============================================================================
// Sacrifice outlets — combo-backbone cards with "sacrifice a creature" as cost.
//
// Pattern: activated ability whose cost is sacrificing a creature you control.
// Each outlet's EFFECT differs (mana, scry, counter, mill, damage, indestructible).
// Uses gameengine.SacrificePermanent() for proper §701.21a sacrifice handling.
// ============================================================================

// --- Ashnod's Altar ---
//
// Oracle text:
//
//	Sacrifice a creature: Add {C}{C}.
//
// Infinite mana engine. Sacrifice a creature to add 2 colorless mana.
func registerAshnodsAltar(r *Registry) {
	r.OnActivated("Ashnod's Altar", ashnodsAltarActivated)
}

func ashnodsAltarActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "ashnods_altar"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictim(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Ashnod's Altar", "no_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "ashnods_altar")

	// Add {C}{C} = 2 colorless mana.
	gs.Seats[seat].ManaPool += 2
	gameengine.SyncManaAfterAdd(gs.Seats[seat], 2)

	emit(gs, slug, "Ashnod's Altar", map[string]interface{}{
		"seat":       seat,
		"sacrificed": victimName,
		"mana_added": 2,
	})
}

// --- Phyrexian Altar ---
//
// Oracle text:
//
//	Sacrifice a creature: Add one mana of any color.
//
// Sacrifice a creature to add 1 mana of any color.
func registerPhyrexianAltar(r *Registry) {
	r.OnActivated("Phyrexian Altar", phyrexianAltarActivated)
}

func phyrexianAltarActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "phyrexian_altar"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictim(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Phyrexian Altar", "no_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "phyrexian_altar")

	// Add 1 mana of any color. MVP: generic mana pool.
	gs.Seats[seat].ManaPool++
	gameengine.SyncManaAfterAdd(gs.Seats[seat], 1)

	emit(gs, slug, "Phyrexian Altar", map[string]interface{}{
		"seat":       seat,
		"sacrificed": victimName,
		"mana_added": 1,
	})
}

// --- Viscera Seer ---
//
// Oracle text:
//
//	Sacrifice a creature: Scry 1.
//
// Free sac outlet. 1/1 vampire for B.
func registerVisceraSeer(r *Registry) {
	r.OnActivated("Viscera Seer", visceraSeerActivated)
}

func visceraSeerActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "viscera_seer"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictim(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Viscera Seer", "no_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "viscera_seer")

	// Scry 1.
	gameengine.Scry(gs, seat, 1)

	emit(gs, slug, "Viscera Seer", map[string]interface{}{
		"seat":       seat,
		"sacrificed": victimName,
	})
}

// --- Carrion Feeder ---
//
// Oracle text:
//
//	Sacrifice a creature: Put a +1/+1 counter on Carrion Feeder.
//	Carrion Feeder can't block.
//
// Free sac outlet. 1/1 zombie for B.
func registerCarrionFeeder(r *Registry) {
	r.OnActivated("Carrion Feeder", carrionFeederActivated)
}

func carrionFeederActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	// #1372 — the engine already paid this ability's printed cost and
	// resolves its parsed effect after this handler (which reproduced
	// both); paying and resolving again here did each twice.
	if activationCostsPaid(ctx) {
		return
	}
	const slug = "carrion_feeder"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictim(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Carrion Feeder", "no_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "carrion_feeder")

	// Put a +1/+1 counter on Carrion Feeder.
	src.AddCounter("+1/+1", 1)

	emit(gs, slug, "Carrion Feeder", map[string]interface{}{
		"seat":       seat,
		"sacrificed": victimName,
		"counters":   src.Counters["+1/+1"],
	})
}

// --- Altar of Dementia ---
//
// Oracle text:
//
//	Sacrifice a creature: Target player mills cards equal to the
//	sacrificed creature's power.
//
// Combo mill outlet.
func registerAltarOfDementia(r *Registry) {
	r.OnActivated("Altar of Dementia", altarOfDementiaActivated)
}

func altarOfDementiaActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "altar_of_dementia"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if controller, ok := ctx["controller"].(int); ok {
		seat = controller
	}
	if gameengine.SeatHasLeftGame(gs, seat) {
		return
	}
	targetSeat := pickTargetSeat(gs, seat, ctx)
	if targets, ok := ctx["targets"].([]gameengine.Target); ok && len(targets) == 1 {
		targetSeat, _ = targets[0].SeatTarget()
	}
	if gameengine.SeatHasLeftGame(gs, targetSeat) {
		return
	}

	victim, paid := ctx["sacrificed_perm"].(*gameengine.Permanent)
	power, _ := ctx["sacrificed_power"].(int)
	if !paid || victim == nil {
		// Direct hook callers supply an unpaid sacrifice.
		victim = chooseSacVictim(gs, seat, src, ctx)
		if victim == nil {
			emitFail(gs, slug, "Altar of Dementia", "no_creature_to_sacrifice", nil)
			return
		}
		power = gs.PowerOf(victim)
		gameengine.SacrificePermanent(gs, victim, "altar_of_dementia")
	}
	source := *src
	source.Controller = seat
	results := gameengine.MillBatch(gs, []int{targetSeat}, max(power, 0), &source)
	milled := 0
	for _, result := range results {
		milled += len(result.Cards)
	}

	emit(gs, slug, "Altar of Dementia", map[string]interface{}{
		"seat":        seat,
		"sacrificed":  victim.Card.DisplayName(),
		"power":       power,
		"target_seat": targetSeat,
		"milled":      milled,
	})
}

// --- Goblin Bombardment ---
//
// Oracle text:
//
//	Sacrifice a creature: Goblin Bombardment deals 1 damage to any
//	target.
//
// Combo damage outlet.
func registerGoblinBombardment(r *Registry) {
	r.OnActivated("Goblin Bombardment", goblinBombardmentActivated)
}

func goblinBombardmentActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	// #1372 — the engine already paid this ability's printed cost and
	// resolves its parsed effect after this handler (which reproduced
	// both); paying and resolving again here did each twice.
	if activationCostsPaid(ctx) {
		return
	}
	const slug = "goblin_bombardment"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictim(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Goblin Bombardment", "no_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "goblin_bombardment")

	// Deal 1 damage to any target. MVP: target the highest-threat opponent.
	targetSeat := pickTargetSeat(gs, seat, ctx)
	if targetSeat >= 0 && targetSeat < len(gs.Seats) {
		gameengine.DealDamage(gs, targetSeat, 1, "Goblin Bombardment")
		_ = gs.CheckEnd()
	}

	emit(gs, slug, "Goblin Bombardment", map[string]interface{}{
		"seat":        seat,
		"sacrificed":  victimName,
		"target_seat": targetSeat,
		"damage":      1,
	})
}

// --- Yahenni, Undying Partisan ---
//
// Oracle text:
//
//	Whenever a creature an opponent controls dies, put a +1/+1 counter
//	on Yahenni, Undying Partisan.
//	Sacrifice another creature: Yahenni gains indestructible until end
//	of turn.
//
// Free sac outlet with indestructible payoff.
func registerYahenni(r *Registry) {
	r.OnActivated("Yahenni, Undying Partisan", yahenniActivated)
	// Trigger: opponent's creature dies → +1/+1 counter.
	r.OnTrigger("Yahenni, Undying Partisan", "creature_dies", yahenniTrigger)
}

func yahenniActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "yahenni_sac"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictimNotSelf(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Yahenni, Undying Partisan", "no_other_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "yahenni_indestructible")

	// Yahenni gains indestructible until end of turn.
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	src.Flags["indestructible"] = 1
	src.GrantedAbilities = append(src.GrantedAbilities, "indestructible")

	emit(gs, slug, "Yahenni, Undying Partisan", map[string]interface{}{
		"seat":       seat,
		"sacrificed": victimName,
	})
}

func yahenniTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	// Only trigger on opponent's creatures dying.
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat == perm.Controller {
		return // own creature, not opponent's
	}

	perm.AddCounter("+1/+1", 1)

	emit(gs, "yahenni_trigger", "Yahenni, Undying Partisan", map[string]interface{}{
		"seat":     perm.Controller,
		"counters": perm.Counters["+1/+1"],
	})
}

// --- Woe Strider ---
//
// Oracle text:
//
//	When Woe Strider enters the battlefield, create a 0/1 white
//	Goat creature token.
//	Sacrifice another creature: Scry 1.
//	Escape — {3}{B}{B}, Exile four other cards from your graveyard.
//	Woe Strider escapes with two +1/+1 counters on it.
//
// Free sac outlet with scry 1. Has escape (partial — flag only).
func registerWoeStrider(r *Registry) {
	r.OnActivated("Woe Strider", woeStriderActivated)
	r.OnETB("Woe Strider", woeStriderETB)
	r.OwnsETBTrigger("Woe Strider")
}

func woeStriderETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "woe_strider_etb"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	// Create a 0/1 white Goat creature token.
	mintTokens(gs, seat, 1, perm, false, func() *gameengine.Card {
		return &gameengine.Card{
			Name:          "Goat",
			Types:         []string{"token", "creature", "goat"},
			Colors:        []string{"W"},
			BasePower:     0,
			BaseToughness: 1,
		}
	})

	emit(gs, slug, "Woe Strider", map[string]interface{}{
		"seat":  seat,
		"token": "0/1 Goat",
	})
}

func woeStriderActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "woe_strider_sac"
	if gs == nil || src == nil {
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	victim := chooseSacVictimNotSelf(gs, seat, src, ctx)
	if victim == nil {
		emitFail(gs, slug, "Woe Strider", "no_other_creature_to_sacrifice", nil)
		return
	}

	victimName := victim.Card.DisplayName()
	gameengine.SacrificePermanent(gs, victim, "woe_strider")

	// Scry 1.
	gameengine.Scry(gs, seat, 1)

	emit(gs, slug, "Woe Strider", map[string]interface{}{
		"seat":       seat,
		"sacrificed": victimName,
	})
}

// ============================================================================
// Shared sacrifice-outlet helpers
// ============================================================================

// chooseSacVictim picks a creature to sacrifice from seat's battlefield.
// If ctx["creature_perm"] is set (by test or Hat), use that; otherwise
// use sacVictimScore to pick the best sacrifice candidate based on
// token status, death triggers, summoning sickness, and strategic value.
func chooseSacVictim(gs *gameengine.GameState, seat int, src *gameengine.Permanent, ctx map[string]interface{}) *gameengine.Permanent {
	if ctx != nil {
		if p, ok := ctx["creature_perm"].(*gameengine.Permanent); ok && p != nil {
			return p
		}
	}
	if seat < 0 || seat >= len(gs.Seats) {
		return nil
	}
	var best *gameengine.Permanent
	bestScore := -999.0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || !p.IsCreature() {
			continue
		}
		score := sacVictimScore(gs, seat, p, src)
		if best == nil || score > bestScore {
			best = p
			bestScore = score
		}
	}
	return best
}

// chooseSacVictimNotSelf picks a creature to sacrifice that is NOT the
// source permanent (for "sacrifice another creature" costs).
func chooseSacVictimNotSelf(gs *gameengine.GameState, seat int, src *gameengine.Permanent, ctx map[string]interface{}) *gameengine.Permanent {
	if ctx != nil {
		if p, ok := ctx["creature_perm"].(*gameengine.Permanent); ok && p != nil && p != src {
			return p
		}
	}
	if seat < 0 || seat >= len(gs.Seats) {
		return nil
	}
	var best *gameengine.Permanent
	bestScore := -999.0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || !p.IsCreature() || p == src {
			continue
		}
		score := sacVictimScore(gs, seat, p, src)
		if best == nil || score > bestScore {
			best = p
			bestScore = score
		}
	}
	return best
}

// sacVictimScore rates how desirable a creature is as a sacrifice victim.
// Higher score = better to sacrifice.
//
// Priorities:
//   - Tokens are ideal fodder (+3)
//   - Creatures with death triggers WANT to die (+2)
//   - Recursion path back to play/hand makes sacrifice nearly free:
//     persist/undying (+2.5), graveyard zone-cast grants like unearth/
//     escape/disturb/embalm/eternalize (+1.8), self-return death trigger
//     (+1.5), recursion engine on controller's battlefield (+0.5 per).
//   - Summoning-sick creatures can't attack/tap yet (+1)
//   - Low power = low combat value (scaled +0.5 to -0.5)
//   - Avoid the sac outlet itself (-10)
//   - Strongly avoid commanders (-5)
//   - Avoid value engines and ongoing draw/mana sources (-2)
func sacVictimScore(gs *gameengine.GameState, seat int, p, src *gameengine.Permanent) float64 {
	score := 0.0

	// Tokens are ideal sacrifice fodder.
	if p.Card != nil {
		for _, t := range p.Card.Types {
			if t == "token" {
				score += 3.0
				break
			}
		}
	}

	// Creatures with death triggers WANT to die.
	if p.Card != nil {
		ot := gameengine.OracleTextLower(p.Card)
		if strings.Contains(ot, "when") && (strings.Contains(ot, "dies") || strings.Contains(ot, "leaves the battlefield")) {
			score += 2.0
		}

		// Avoid value engines and combo pieces (ongoing draw/mana sources).
		if strings.Contains(ot, "whenever") && (strings.Contains(ot, "draw") || strings.Contains(ot, "add")) {
			score -= 2.0
		}

		// Self-return death trigger: "when ~ dies, return it to your
		// hand / to the battlefield". Common on cards like Bloodghast,
		// Reassembling Skeleton, Gravecrawler, Squee, etc. Doesn't
		// double-count the generic +2.0 above — adds on top because the
		// recursion is automatic, not just a value trigger.
		if strings.Contains(ot, "dies") && (strings.Contains(ot, "return it to") ||
			strings.Contains(ot, "return that card") ||
			strings.Contains(ot, "return ~ to") ||
			strings.Contains(ot, "return this card") ||
			strings.Contains(ot, "return this creature")) {
			score += 1.5
		}
	}

	// Persist / undying come back automatically -- close to free sacrifice.
	if p.HasKeyword("persist") || p.HasKeyword("undying") {
		score += 2.5
	}

	// Graveyard zone-cast grants: the card can be cast / recurred from
	// the graveyard. Sacrificing it is half the setup.
	if p.Card != nil {
		// Card-level keyword grants (parsed from oracle / static keywords).
		if p.HasKeyword("unearth") || p.HasKeyword("escape") ||
			p.HasKeyword("disturb") || p.HasKeyword("embalm") ||
			p.HasKeyword("eternalize") || p.HasKeyword("flashback") ||
			p.HasKeyword("encore") {
			score += 1.8
		} else if gs != nil && gs.ZoneCastGrants != nil {
			if grant, ok := gs.ZoneCastGrants[p.Card]; ok && grant != nil &&
				grant.Zone == gameengine.ZoneGraveyard {
				score += 1.8
			}
		}
	}

	// Recursion engines on the controller's battlefield make any creature
	// in the graveyard reusable. Heuristic name match -- these are the
	// canonical reanimation engines that loop creatures back.
	if gs != nil && seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
		score += float64(recursionEngineCount(gs.Seats[seat].Battlefield)) * 0.5
	}

	// Summoning-sick creatures can't attack or tap anyway.
	if p.SummoningSick {
		score += 1.0
	}

	// Low power = low combat value = better to sacrifice.
	// Maps power 0->+0.5, power 5->0.0, power 10->-0.5.
	score += float64(5-p.Power()) * 0.1

	// Avoid sacrificing the source permanent (the sac outlet itself).
	if p == src {
		score -= 10.0
	}

	// Strongly avoid commanders -- recastable but with increasing tax.
	if p.Card != nil && gs != nil && seat >= 0 && seat < len(gs.Seats) {
		if gameengine.IsCommanderCard(gs, seat, p.Card) {
			score -= 5.0
		}
	}

	return score
}

// recursionEngineCount counts known graveyard-recursion engines on a
// battlefield. These cards loop creatures from graveyard back to hand
// or play, making sacrifice fodder reusable.
func recursionEngineCount(battlefield []*gameengine.Permanent) int {
	n := 0
	for _, p := range battlefield {
		if p == nil || p.Card == nil {
			continue
		}
		switch p.Card.DisplayName() {
		case "Phyrexian Reclamation",
			"Volrath's Stronghold",
			"Oversold Cemetery",
			"Genesis",
			"Sun Titan",
			"Meren of Clan Nel Toth",
			"The Cauldron of Eternity",
			"Sheoldred, Whispering One",
			"Liliana, Death's Majesty",
			"Whisper, Blood Liturgist",
			"Athreos, God of Passage",
			"Karador, Ghost Chieftain",
			"Muldrotha, the Gravetide":
			n++
		}
	}
	return n
}

// pickTargetSeat returns a target seat from context or picks the
// highest-threat opponent.
func pickTargetSeat(gs *gameengine.GameState, seat int, ctx map[string]interface{}) int {
	if ctx != nil {
		if ts, ok := ctx["target_seat"].(int); ok {
			return ts
		}
	}
	// Pick first living opponent.
	for _, opp := range gs.Opponents(seat) {
		return opp
	}
	return seat
}
