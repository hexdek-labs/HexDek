package per_card

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// -----------------------------------------------------------------------------
// Bojuka Bog
// -----------------------------------------------------------------------------
//
// Oracle text:
//
//   Bojuka Bog enters the battlefield tapped.
//   When Bojuka Bog enters the battlefield, exile all cards from target
//   player's graveyard.
//   {T}: Add {B}.
//
// Utility land — free graveyard hate stapled to a land.

func registerBojukaBog(r *Registry) {
	r.OnETB("Bojuka Bog", bojukaBogETB)
}

func bojukaBogETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "bojuka_bog_etb"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	// Enters tapped.
	perm.Tapped = true

	// Target an opponent's graveyard (MVP: pick the opponent with the
	// largest graveyard).
	opps := gs.Opponents(seat)
	if len(opps) == 0 {
		emit(gs, slug, "Bojuka Bog", map[string]interface{}{
			"seat":   seat,
			"exiled": 0,
			"reason": "no_opponents",
		})
		return
	}
	bestOpp := opps[0]
	bestSize := len(gs.Seats[opps[0]].Graveyard)
	for _, opp := range opps[1:] {
		sz := len(gs.Seats[opp].Graveyard)
		if sz > bestSize {
			bestOpp = opp
			bestSize = sz
		}
	}

	// Exile all cards from that player's graveyard.
	exiled := gameengine.ExileGraveyard(gs, bestOpp)

	gs.LogEvent(gameengine.Event{
		Kind:   "exile_graveyard",
		Seat:   seat,
		Target: bestOpp,
		Source: "Bojuka Bog",
		Amount: exiled,
		Details: map[string]interface{}{
			"reason": "bojuka_bog_etb",
		},
	})
	emit(gs, slug, "Bojuka Bog", map[string]interface{}{
		"seat":       seat,
		"target":     bestOpp,
		"exiled":     exiled,
	})
}

// Otawara, Soaring City and Boseiju, Who Endures have no handlers: their
// channel abilities resolve from the card's own AST through ActivateChannel
// (keywords_channel.go).

// -----------------------------------------------------------------------------
// Rogue's Passage
// -----------------------------------------------------------------------------
//
// Oracle text:
//
//   {T}: Add {C}.
//   {4}, {T}: Target creature can't be blocked this turn.
//
// Utility land for pushing through combat damage.

func registerRoguesPassage(r *Registry) {
	r.OnActivated("Rogue's Passage", roguesPassageActivated)
}

func roguesPassageActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "rogues_passage_unblockable"
	if gs == nil || src == nil {
		return
	}
	if abilityIdx == 0 {
		return // tap-for-mana handled by generic
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	if src.Tapped {
		emitFail(gs, slug, "Rogue's Passage", "already_tapped", nil)
		return
	}

	// Pay {4} from mana pool.
	s := gs.Seats[seat]
	if s.ManaPool < 4 {
		emitFail(gs, slug, "Rogue's Passage", "insufficient_mana", nil)
		return
	}
	s.ManaPool -= 4
	gameengine.SyncManaAfterSpend(s)
	src.Tapped = true

	// Target the best creature we control (highest power).
	var bestCreature *gameengine.Permanent
	bestPow := -1
	for _, p := range s.Battlefield {
		if p == nil || !p.IsCreature() {
			continue
		}
		pow := p.Power()
		if pow > bestPow {
			bestPow = pow
			bestCreature = p
		}
	}
	if bestCreature == nil {
		emitFail(gs, slug, "Rogue's Passage", "no_creatures", nil)
		return
	}

	// Grant "can't be blocked" until end of turn.
	if bestCreature.Flags == nil {
		bestCreature.Flags = map[string]int{}
	}
	bestCreature.Flags["unblockable"] = 1

	emit(gs, slug, "Rogue's Passage", map[string]interface{}{
		"seat":     seat,
		"target":   bestCreature.Card.DisplayName(),
	})
}

// -----------------------------------------------------------------------------
// Reliquary Tower
// -----------------------------------------------------------------------------
//
// Oracle text:
//
//   You have no maximum hand size.
//   {T}: Add {C}.
//
// Utility land. The "no maximum hand size" is a static ability modeled
// via a game flag. The tap-for-mana is handled by generic.

func registerReliquaryTower(r *Registry) {
	r.OnETB("Reliquary Tower", reliquaryTowerETB)
}

func reliquaryTowerETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "reliquary_tower_etb"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["no_max_hand_size_seat_"+intToStr(seat)] = 1

	emit(gs, slug, "Reliquary Tower", map[string]interface{}{
		"seat":          seat,
		"no_max_hand":   true,
	})
}

// -----------------------------------------------------------------------------
// Ancient Tomb
// -----------------------------------------------------------------------------
//
// Oracle text:
//
//   {T}: Add {C}{C}. Ancient Tomb deals 2 damage to you.
//
// Fast mana land. Produces 2 colorless at the cost of 2 life per use.

func registerAncientTomb(r *Registry) {
	r.OnActivated("Ancient Tomb", ancientTombActivated)
	// #1140 — on the live path the dispatcher pays {T} and this handler
	// used to abort, so only the AST {C}{C} resolved and the "deals 2
	// damage to you" rider (skipped for per_card-owned mana abilities) never
	// happened: Ancient Tomb was a free Sol Ring land. The handler now runs
	// and owns the effect (mana + damage); the AST AddMana must not add a
	// second {C}{C}.
	r.OwnsActivatedEffect("Ancient Tomb", 0)
}

func ancientTombActivated(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	const slug = "ancient_tomb_tap"
	if gs == nil || src == nil {
		return
	}
	if src.Tapped && !dispatcherHandledActivationCosts(src, abilityIdx) {
		emitFail(gs, slug, "Ancient Tomb", "already_tapped", nil)
		return
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}

	src.Tapped = true

	// Add {C}{C}.
	gameengine.AddMana(gs, gs.Seats[seat], "C", 2, "Ancient Tomb")

	// Deal 2 damage to controller.
	gameengine.DealDamage(gs, seat, 2, "Ancient Tomb")

	emit(gs, slug, "Ancient Tomb", map[string]interface{}{
		"seat":    seat,
		"mana":    2,
		"damage":  2,
		"life":    gs.Seats[seat].Life,
	})
	_ = gs.CheckEnd()
}

// -----------------------------------------------------------------------------
// Urza's Saga
// -----------------------------------------------------------------------------
//
// Oracle text (saga):
//
//   (As this Saga enters and after your draw step, add a lore counter.)
//   I — Urza's Saga gains "{T}: Add {C}."
//   II — Urza's Saga gains "{2}, {T}: Create a 0/0 colorless Construct
//        artifact creature token with 'This creature gets +1/+1 for each
//        artifact you control.'"
//   III — Search your library for an artifact card with mana cost {0}
//         or {1}, put it onto the battlefield, then shuffle.
//
// Enchantment Land — Urza's Saga. The III chapter searches for cheap
// artifacts (Sol Ring, Mana Crypt, Mana Vault, etc.).

func registerUrzasSaga(r *Registry) {
	r.OnETB("Urza's Saga", urzasSagaETB)
	r.OnTrigger("Urza's Saga", "lore_counter_added", urzasSagaLore)
}

func urzasSagaETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	const slug = "urzas_saga_etb"
	if gs == nil || perm == nil {
		return
	}
	urzasSagaRepairConstructAbility(perm)
	// Chapter I: gains tap for {C}. This is implicit from being a land.
	// The entering lore counter is the engine's (initSagaLoreCounters, CR
	// 714.3a); adding a second one here sent Urza's Saga straight to
	// chapter II the turn it was played (tape r2 g102 #39-#41: a free 0/0
	// Construct that died).
	emit(gs, slug, "Urza's Saga", map[string]interface{}{
		"seat":    perm.Controller,
		"chapter": 1,
	})
}

func urzasSagaLore(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	const slug = "urzas_saga_chapter"
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	lore := 0
	if perm.Counters != nil {
		lore = perm.Counters["lore"]
	}

	switch lore {
	case 2:
		// Chapter II grants "{2}, {T}: Create a 0/0 colorless Construct
		// artifact creature token ...". It makes no token itself (tape r7
		// g603: a free Construct with the Saga untapped). The granted
		// ability is the card's own Activated node, usable from chapter II
		// (activation_window_gate.go sagaGainedAbilityReady) with the cost
		// and token repaired by urzasSagaRepairConstructAbility at ETB.
		emit(gs, slug, "Urza's Saga", map[string]interface{}{
			"seat":    seat,
			"chapter": 2,
		})

	case 3:
		// Chapter III: search for 0-or-1 CMC artifact, put onto battlefield.
		s := gs.Seats[seat]
		foundIdx := -1
		for i, c := range s.Library {
			if c == nil {
				continue
			}
			isArt := false
			for _, t := range c.Types {
				if t == "artifact" {
					isArt = true
					break
				}
			}
			if isArt && c.CMC <= 1 {
				foundIdx = i
				break
			}
		}
		if foundIdx >= 0 {
			found := s.Library[foundIdx]
			s.Library = append(s.Library[:foundIdx], s.Library[foundIdx+1:]...)
			enterBattlefieldWithETB(gs, seat, found, false)
			gs.LogEvent(gameengine.Event{
				Kind:   "search_library",
				Seat:   seat,
				Source: "Urza's Saga",
				Details: map[string]interface{}{
					"found_card":  found.DisplayName(),
					"destination": "battlefield",
				},
			})
		}
		shuffleLibraryPerCard(gs, seat)

		// Saga is sacrificed after chapter III.
		gameengine.SacrificePermanent(gs, perm, "saga_chapter_iii_complete")

		emit(gs, slug, "Urza's Saga", map[string]interface{}{
			"seat":      seat,
			"chapter":   3,
			"found":     foundIdx >= 0,
			"sacrificed": true,
		})
	}
}

// urzasSagaRepairConstructAbility fixes the exporter's chapter II node on
// this permanent's own copy of the AST: the "{2}" of "{2}, {T}" is left in
// Cost.Extra (no mana cost) and the token is typed only "construct", so it
// would be a free, typeless token. The repaired node costs {2} and {T} and
// makes the 0/0 artifact creature Construct whose +1/+1 per artifact
// gameengine/construct_token_scaling.go applies.
func urzasSagaRepairConstructAbility(perm *gameengine.Permanent) {
	if perm == nil || perm.Card == nil || perm.Card.AST == nil {
		return
	}
	abs := perm.Card.AST.Abilities
	for i, ab := range abs {
		a, ok := ab.(*gameast.Activated)
		if !ok || a == nil || a.Cost.Mana != nil ||
			!strings.HasPrefix(strings.ToLower(strings.TrimSpace(a.Raw)), "ii - this saga gains") {
			continue
		}
		fixed := *a
		fixed.Cost = gameast.Cost{
			Mana: &gameast.ManaCost{Symbols: []gameast.ManaSymbol{{Raw: "{2}", Generic: 2}}},
			Tap:  true,
		}
		fixed.Effect = &gameast.CreateToken{
			Count: *gameast.NumInt(1),
			PT:    &[2]int{0, 0},
			Types: []string{"artifact", "creature", "construct"},
			Color: []string{"colorless"},
		}
		ast := *perm.Card.AST
		ast.Abilities = append([]gameast.Ability(nil), abs...)
		ast.Abilities[i] = &fixed
		perm.Card.AST = &ast
		return
	}
}
