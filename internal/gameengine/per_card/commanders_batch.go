package per_card

import (
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameengine"
)

// =============================================================================
// Batch #9 — 23 commander per-card handlers for the deck collection.
//
// Each handler implements the PRIMARY ability of the named commander. Complex
// secondary abilities are logged as partial.
// =============================================================================

// ---------------------------------------------------------------------------
// 1. Ardenn, Intrepid Archaeologist
//
// "At the beginning of combat on your turn, you may attach any number of
// Auras and Equipment you control to target permanent you control or
// target player."
//
// Implementation: OnTrigger "combat_begin" (or beginning-of-combat phase
// trigger). Auto-attaches all unattached Equipment to the best creature
// controlled by Ardenn's controller.
// ---------------------------------------------------------------------------

func registerArdenn(r *Registry) {
	// "At the beginning of combat on your turn" — it was registered on
	// the upkeep, so it attached in every player's upkeep (and the
	// printed combat trigger pushed an empty AST effect; #1465).
	// Registering on combat_begin also suppresses that AST push.
	r.OnTrigger("Ardenn, Intrepid Archaeologist", "combat_begin", ardennCombatTrigger)
}

func ardennCombatTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	activeSeat, _ := ctx["active_seat"].(int)
	if activeSeat != perm.Controller {
		return
	}
	seat := gs.Seats[perm.Controller]
	// Find best creature (highest power) to attach equipment to.
	var bestCreature *gameengine.Permanent
	// A phased-out permanent is treated as though it doesn't exist (CR
	// 702.26b), so it can't be the target (tape r9 g802 #1350: Swiftfoot
	// Boots attached to a phased-out Lyse Hext).
	for _, p := range seat.Battlefield {
		if p == nil || p == perm || !p.IsCreature() || p.PhasedOut ||
			!gameengine.CanBeTargetedBy(gs, p, perm.Controller) {
			continue
		}
		if bestCreature == nil || p.Power() > bestCreature.Power() {
			bestCreature = p
		}
	}
	if bestCreature == nil {
		return
	}
	// Attach all unattached Equipment to it.
	attached := 0
	for _, p := range seat.Battlefield {
		if p == nil || !p.IsArtifact() {
			continue
		}
		isEquipment := false
		if p.Card != nil {
			for _, t := range p.Card.Types {
				if strings.EqualFold(t, "equipment") {
					isEquipment = true
					break
				}
			}
		}
		// #1385: an Equipment can't equip itself — a Reconfigure
		// creature-Equipment (Lion Sash, Lizard Blades) chosen as the best
		// creature was attached to itself.
		if !isEquipment || p.AttachedTo != nil || p == bestCreature || p.PhasedOut {
			continue
		}
		p.AttachedTo = bestCreature
		attached++
	}
	if attached > 0 {
		emit(gs, "ardenn_attach", perm.Card.DisplayName(), map[string]interface{}{
			"seat":   perm.Controller,
			"target": bestCreature.Card.DisplayName(),
			"count":  attached,
		})
	}
}

// ---------------------------------------------------------------------------
// 2. Coram, the Undertaker
//
// "Whenever Coram, the Undertaker attacks, each player mills a card."
// Also: "Coram gets +X/+0, where X is the greatest power among creature
// cards in all graveyards." (static buff via modification)
// ---------------------------------------------------------------------------

func registerCoram(r *Registry) {
	r.OnTrigger("Coram, the Undertaker", "creature_attacks", coramAttackTrigger)
	r.OnETB("Coram, the Undertaker", coramRegisterStaticBuff)
}

// coramGreatestGraveyardPower is the greatest power among creature cards
// in all graveyards.
func coramGreatestGraveyardPower(gs *gameengine.GameState) int {
	maxPow := 0
	for _, s := range gs.Seats {
		// A player who left the game took their graveyard with them
		// (tape r11 g1004: an eliminated seat's 8/8 kept pumping Coram
		// for 15 turns).
		if s == nil || s.LeftGame {
			continue
		}
		for _, c := range s.Graveyard {
			if c != nil && cardHasType(c, "creature") && c.BasePower > maxPow {
				maxPow = c.BasePower
			}
		}
	}
	return maxPow
}

// coramRegisterStaticBuff: "Coram gets +X/+0, where X is the greatest
// power among creature cards in all graveyards" is a static ability (layer
// 7c), not part of the attack trigger. It was applied only when Coram
// attacked, so a blocking Coram had 0 power (tape r10 g901: it blocked
// with an 8/8 creature card in a graveyard and dealt no damage).
func coramRegisterStaticBuff(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil || perm.Card == nil {
		return
	}
	src := perm
	gs.RegisterContinuousEffect(&gameengine.ContinuousEffect{
		Layer:          gameengine.LayerPT,
		Sublayer:       "c",
		Timestamp:      perm.Timestamp,
		SourcePerm:     src,
		SourceCardName: "Coram, the Undertaker",
		ControllerSeat: perm.Controller,
		HandlerID:      "Coram, the Undertaker:graveyard_power:" + strconv.Itoa(perm.Timestamp),
		Duration:       gameengine.DurationUntilSourceLeaves,
		Predicate: func(_ *gameengine.GameState, t *gameengine.Permanent) bool {
			return t == src
		},
		ApplyFn: func(gs *gameengine.GameState, _ *gameengine.Permanent, chars *gameengine.Characteristics) {
			if chars != nil {
				chars.Power += coramGreatestGraveyardPower(gs)
			}
		},
	})
}

func coramAttackTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	attackerPerm, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	if attackerPerm != perm {
		return
	}
	// Each player mills a card as one simultaneous instruction.
	var seats []int
	for i, s := range gs.Seats {
		if s != nil && !s.Lost && !s.LeftGame {
			seats = append(seats, i)
		}
	}
	milled := 0
	var milledCards []*gameengine.Card
	for _, result := range gameengine.MillBatch(gs, seats, 1, perm) {
		milled += len(result.Cards)
		milledCards = append(milledCards, result.Graveyard...)
	}
	// +X/+0 is Coram's static ability (coramRegisterStaticBuff), live
	// at all times, not an attack bonus.
	maxPow := coramGreatestGraveyardPower(gs)

	// "During each of your turns, you may play a land or cast a spell from
	// among cards in all graveyards that were put there from libraries this
	// turn." — cast the best nonland milled card for free.
	coramGraveyardCast(gs, perm, milledCards)

	emit(gs, "coram_attack", perm.Card.DisplayName(), map[string]interface{}{
		"milled":     milled,
		"power_buff": maxPow,
	})
}

// coramGraveyardCast picks the best nonland card from the just-milled cards
// and casts it for free under Coram's controller.
func coramGraveyardCast(gs *gameengine.GameState, coram *gameengine.Permanent, milledCards []*gameengine.Card) {
	if len(milledCards) == 0 {
		return
	}
	controller := coram.Controller
	seat := gs.Seats[controller]
	if seat == nil || seat.Lost {
		return
	}

	// Pick the highest-CMC nonland card among milled cards.
	var best *gameengine.Card
	bestCMC := -1
	bestSeatIdx := -1
	for _, mc := range milledCards {
		if mc == nil || cardHasType(mc, "land") {
			continue
		}
		cmc := mc.CMC
		if cmc > bestCMC {
			best = mc
			bestCMC = cmc
			// Find which graveyard this card is in.
			for si, s := range gs.Seats {
				if s == nil {
					continue
				}
				for _, gc := range s.Graveyard {
					if gc == best {
						bestSeatIdx = si
						break
					}
				}
				if bestSeatIdx >= 0 {
					break
				}
			}
		}
	}
	if best == nil || bestSeatIdx < 0 {
		return
	}

	// Check mana availability — Coram lets you cast without paying, but
	// we still need to verify the card is castable (not a land).
	if cardHasType(best, "land") {
		return
	}

	// Remove from graveyard.
	gySeat := gs.Seats[bestSeatIdx]
	removed := false
	for i, c := range gySeat.Graveyard {
		if c == best {
			gySeat.Graveyard = append(gySeat.Graveyard[:i], gySeat.Graveyard[i+1:]...)
			removed = true
			break
		}
	}
	if !removed {
		return
	}

	// Cast for free: put into hand then cast with mana waived.
	seat.Hand = append(seat.Hand, best)
	err := gameengine.CastSpell(gs, controller, best, nil)
	if err != nil {
		// Cast failed — put back in graveyard.
		for i, c := range seat.Hand {
			if c == best {
				seat.Hand = append(seat.Hand[:i], seat.Hand[i+1:]...)
				break
			}
		}
		gySeat.Graveyard = append(gySeat.Graveyard, best)
		return
	}

	gs.LogEvent(gameengine.Event{
		Kind:   "coram_graveyard_cast",
		Seat:   controller,
		Source: coram.Card.DisplayName(),
		Details: map[string]interface{}{
			"cast_card": best.DisplayName(),
			"from_seat": bestSeatIdx,
			"rule":      "coram_graveyard_ability",
		},
	})
}

// ---------------------------------------------------------------------------
// 3. Fire Lord Azula — moved to fire_lord_azula.go (Batch #30 rewrite).
// Original handler used incorrect oracle text ("noncreature spell during
// combat → 1/1 token"); real text is firebending 2 + spell-copy while
// attacking. See fire_lord_azula.go.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 4. Kaust, Eyes of the Glade
//
// "Whenever a face-down creature you control is turned face up, put two
// +1/+1 counters on it."
//
// Implementation: listen on "permanent_etb" and check for face-up events.
// Since face-down/morph isn't fully wired, we register a stub that fires
// on a "face_up" event if the engine emits it.
// ---------------------------------------------------------------------------

func registerKaust(r *Registry) {
	r.OnTrigger("Kaust, Eyes of the Glade", "permanent_etb", kaustTrigger)
}

func kaustTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	// Check if the entering permanent is face-up from face-down.
	entryPerm, _ := ctx["perm"].(*gameengine.Permanent)
	if entryPerm == nil {
		return
	}
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat != perm.Controller {
		return
	}
	// Check for face-up flag (morph/manifest flip).
	if entryPerm.Flags == nil {
		return
	}
	if _, ok := entryPerm.Flags["turned_face_up"]; !ok {
		return
	}
	entryPerm.AddCounter("+1/+1", 2)
	emit(gs, "kaust_counters", perm.Card.DisplayName(), map[string]interface{}{
		"seat":   perm.Controller,
		"target": entryPerm.Card.DisplayName(),
	})
}

// ---------------------------------------------------------------------------
// 5. Lord of the Nazgûl — no handler (#1322). "Whenever you cast an instant
// or sorcery spell, create a 3/3 black Wraith creature token with menace"
// parses correctly; the old handler amassed Wraiths 1 instead.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 6. Lumra, Bellow of the Woods
//
// "When Lumra enters, mill four cards."
// "Lumra gets +1/+1 for each land card in your graveyard."
// ---------------------------------------------------------------------------

func registerLumra(r *Registry) {
	r.OnETB("Lumra, Bellow of the Woods", lumraETB)
}

func lumraETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	// Mill 4.
	milled := 0
	for i := 0; i < 4; i++ {
		if len(s.Library) == 0 {
			break
		}
		card := s.Library[0]
		gameengine.MoveCard(gs, card, seat, "library", "graveyard", "mill")
		milled++
	}
	gs.LogEvent(gameengine.Event{
		Kind:   "mill",
		Seat:   seat,
		Source: perm.Card.DisplayName(),
		Amount: milled,
	})
	// Count lands in graveyard for +1/+1 buff.
	landCount := 0
	for _, c := range s.Graveyard {
		if c != nil && cardHasType(c, "land") {
			landCount++
		}
	}
	if landCount > 0 {
		perm.Modifications = append(perm.Modifications, gameengine.Modification{
			Power:     landCount,
			Toughness: landCount,
			Duration:  "permanent",
		})
	}
	emit(gs, "lumra_etb", perm.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"milled":    milled,
		"land_buff": landCount,
	})
}

// ---------------------------------------------------------------------------
// 7. Maja, Bretagard Protector
//
// "Whenever a land enters the battlefield under your control, create a
// 1/1 white Human Warrior creature token."
// ---------------------------------------------------------------------------

func registerMaja(r *Registry) {
	r.OnTrigger("Maja, Bretagard Protector", "permanent_etb", majaTrigger)
}

func majaTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat != perm.Controller {
		return
	}
	entryPerm, _ := ctx["perm"].(*gameengine.Permanent)
	if entryPerm == nil || !entryPerm.IsLand() {
		return
	}
	seat := perm.Controller
	token := &gameengine.Card{
		Name:          "1/1 Human Warrior Token",
		Owner:         seat,
		BasePower:     1,
		BaseToughness: 1,
		Types:         []string{"token", "creature", "human", "warrior"},
	}
	mintTokens(gs, seat, 1, perm, false, func() *gameengine.Card { return token.DeepCopy() })
	gs.LogEvent(gameengine.Event{
		Kind:   "create_token",
		Seat:   seat,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"token":  "1/1 Human Warrior",
			"reason": "maja_landfall",
		},
	})
}

// ---------------------------------------------------------------------------
// 8. Moraug, Fury of Akoum
//
// "Landfall — Whenever a land enters the battlefield under your control,
// if it's your main phase, there's an additional combat phase after this
// phase."
// ---------------------------------------------------------------------------

func registerMoraug(r *Registry) {
	r.OnTrigger("Moraug, Fury of Akoum", "permanent_etb", moraugTrigger)
}

func moraugTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat != perm.Controller {
		return
	}
	entryPerm, _ := ctx["perm"].(*gameengine.Permanent)
	if entryPerm == nil || !entryPerm.IsLand() {
		return
	}
	// Must be during main phase and controller's turn.
	if gs.Active != perm.Controller {
		return
	}
	if gs.Phase != "main" && gs.Phase != "precombat_main" && gs.Phase != "postcombat_main" {
		return
	}
	// Moraug's text: "there's an additional combat phase after this
	// phase. At the beginning of that combat, untap all creatures you
	// control." Queue the extra combat with an OnBegin hook that
	// untaps creatures controlled by THIS Moraug's owner at trigger
	// time (captured by closure — rider follows the original
	// controller even if Moraug changes hands later).
	moraugController := perm.Controller
	gs.AddExtraCombat(gameengine.PendingExtraCombat{
		SourceCard: perm.Card.DisplayName(),
		OnBegin: func(g *gameengine.GameState) {
			if g == nil || moraugController < 0 || moraugController >= len(g.Seats) {
				return
			}
			s := g.Seats[moraugController]
			if s == nil {
				return
			}
			for _, p := range s.Battlefield {
				if p != nil && p.IsCreature() && p.Tapped {
					p.Tapped = false
				}
			}
		},
	})
	gs.LogEvent(gameengine.Event{
		Kind:   "extra_combat",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Amount: 1,
		Details: map[string]interface{}{
			"reason": "moraug_landfall",
		},
	})
	emit(gs, "moraug_extra_combat", perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"extra_combats": len(gs.PendingExtraCombats),
	})
}

// ---------------------------------------------------------------------------
// 9. Muldrotha, the Gravetide
//
// Moved to muldrotha_the_gravetide.go — full implementation with ETB +
// upkeep per-type tracking reset. registerMuldrothaTheGravetide is called
// directly in registerDefaults(); this stub is kept as a no-op so
// batch-#9's registerMuldrotha(Global()) compiles without double-registering.
// ---------------------------------------------------------------------------

func registerMuldrotha(_ *Registry) {
	// No-op — see muldrotha_the_gravetide.go.
}

// ---------------------------------------------------------------------------
// 10. Narset, Enlightened Exile
//
// "Whenever you cast a noncreature spell, exile the top card of your
// library. You may cast it this turn."
// ---------------------------------------------------------------------------

func registerNarsetEnlightenedExile(r *Registry) {
	r.OnTrigger("Narset, Enlightened Exile", "noncreature_spell_cast", narsetExileTrigger)
}

func narsetExileTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	casterSeat, _ := ctx["caster_seat"].(int)
	if casterSeat != perm.Controller {
		return
	}
	seat := perm.Controller
	s := gs.Seats[seat]
	if len(s.Library) == 0 {
		return
	}
	card := s.Library[0]
	gameengine.MoveCard(gs, card, seat, "library", "exile", "impulse-draw")
	// Grant zone-cast permission for this card.
	if gs.ZoneCastGrants == nil {
		gs.ZoneCastGrants = map[*gameengine.Card]*gameengine.ZoneCastPermission{}
	}
	gs.ZoneCastGrants[card] = &gameengine.ZoneCastPermission{
		Zone:              "exile",
		Keyword:           "narset_exile_cast",
		ManaCost:          -1, // use card's normal cost
		RequireController: seat,
		SourceName:        perm.Card.DisplayName(),
		Duration:          "until_end_of_turn",
		GrantTurn:         gs.Turn,
	}
	gs.LogEvent(gameengine.Event{
		Kind:   "exile_from_library",
		Seat:   seat,
		Source: perm.Card.DisplayName(),
		Amount: 1,
		Details: map[string]interface{}{
			"card":   card.DisplayName(),
			"reason": "narset_exile_trigger",
		},
	})
	emit(gs, "narset_exile", perm.Card.DisplayName(), map[string]interface{}{
		"seat":   seat,
		"exiled": card.DisplayName(),
	})
}

// ---------------------------------------------------------------------------
// 11. Obeka, Splitter of Seconds
//
// "Menace
//  Whenever Obeka deals combat damage to a player, you get that many
//  additional upkeep steps after this phase."
// ---------------------------------------------------------------------------

func registerObeka(r *Registry) {
	r.OnTrigger("Obeka, Splitter of Seconds", "combat_damage_player", obekaCombatDamage)
}

func obekaCombatDamage(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || ctx == nil {
		return
	}
	srcCard, _ := ctx["source_card"].(string)
	if srcCard != perm.Card.DisplayName() {
		return
	}
	srcSeat, _ := ctx["source_seat"].(int)
	if srcSeat != perm.Controller {
		return
	}
	dmg, _ := ctx["amount"].(int)
	if dmg <= 0 {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	gs.Flags["obeka_extra_upkeeps"] += dmg
	emit(gs, "obeka_trigger", perm.Card.DisplayName(), map[string]interface{}{
		"seat":          perm.Controller,
		"damage":        dmg,
		"extra_upkeeps": gs.Flags["obeka_extra_upkeeps"],
	})
}

// ---------------------------------------------------------------------------
// 12. Oloro, Ageless Ascetic
//
// "At the beginning of your upkeep, you gain 2 life."
// "At the beginning of your upkeep, if Oloro is in the command zone,
// you gain 2 life."
// ---------------------------------------------------------------------------

func registerOloro(r *Registry) {
	r.OnTrigger("Oloro, Ageless Ascetic", "upkeep_controller", oloroUpkeep)
}

func oloroUpkeep(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	activeSeat, _ := ctx["active_seat"].(int)
	if activeSeat != perm.Controller {
		return
	}
	seat := perm.Controller
	gameengine.GainLife(gs, seat, 2, perm.Card.DisplayName())
}

// ---------------------------------------------------------------------------
// 13. Ragost, Deft Gastronaut — no per_card handler (#1292).
//
// The handler that stood here implemented "whenever you sacrifice a Food,
// Ragost deals damage equal to that Food's mana value", which is not on
// the card. Ragost's printed abilities ("{1}, {T}, Sacrifice a Food: 3
// damage to each opponent"; the end-step untap) run from its AST. The
// ability it grants to artifacts is exported as one of Ragost's own and
// is refused by the quoted-grant activation gate (#1298).
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 14. Ral, Monsoon Mage // Ral, Leyline Prodigy (DFC planeswalker)
//
// Front face: "Instant and sorcery spells you cast have
// 'When you cast this spell, copy it if you've cast 2+ spells this turn.'"
//
// Implementation: listen on instant_or_sorcery_cast, if controller has
// cast 2+ spells, log a copy event.
// ---------------------------------------------------------------------------

func registerRal(r *Registry) {
	r.OnTrigger("Ral, Monsoon Mage", "instant_or_sorcery_cast", ralTrigger)
}

func ralTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	casterSeat, _ := ctx["caster_seat"].(int)
	if casterSeat != perm.Controller {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	if gs.Seats[seat].SpellsCastThisTurn < 2 {
		return
	}
	spellName, _ := ctx["spell_name"].(string)
	gs.LogEvent(gameengine.Event{
		Kind:   "spell_copy",
		Seat:   seat,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"copied_spell": spellName,
			"reason":       "ral_storm_copy",
		},
	})
	emit(gs, "ral_copy", perm.Card.DisplayName(), map[string]interface{}{
		"seat":   seat,
		"copied": spellName,
	})
}

// ---------------------------------------------------------------------------
// 15. Riku of Many Paths
//
// "Whenever you cast a spell that targets two or more permanents and/or
// players, copy that spell. You may choose new targets for the copy."
//
// Implementation: listen on spell_cast, check if spell has 2+ targets
// (simplified: we just log the copy since target tracking is complex).
// ---------------------------------------------------------------------------

func registerRiku(r *Registry) {
	r.OnTrigger("Riku of Many Paths", "spell_cast", rikuTrigger)
}

func rikuTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	casterSeat, _ := ctx["caster_seat"].(int)
	if casterSeat != perm.Controller {
		return
	}
	// In the absence of full target tracking, log a potential copy
	// for spells that typically have multiple targets. This is a
	// heuristic stub — the full implementation needs stack target data.
	spellName, _ := ctx["spell_name"].(string)
	gs.LogEvent(gameengine.Event{
		Kind:   "spell_copy_potential",
		Seat:   perm.Controller,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"copied_spell": spellName,
			"reason":       "riku_multi_target",
		},
	})
	emitPartial(gs, "riku_copy", perm.Card.DisplayName(), "target_count_check_requires_stack_data")
}

// ---------------------------------------------------------------------------
// 16. Soraya the Falconer
//
// "Other Birds you control get +1/+1."
// "{1}{W}: Target Bird gains banding until end of turn."
//
// Implementation: ETB handler that applies +1/+1 anthem as modifications
// to all Birds. Activated handler for banding grant.
// ---------------------------------------------------------------------------

func registerSoraya(r *Registry) {
	r.OnETB("Soraya the Falconer", sorayaETB)
}

func sorayaETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	buffed := 0
	for _, p := range s.Battlefield {
		if p == nil || p == perm || p.Card == nil {
			continue
		}
		isBird := false
		for _, t := range p.Card.Types {
			if strings.EqualFold(t, "bird") {
				isBird = true
				break
			}
		}
		if isBird {
			p.Modifications = append(p.Modifications, gameengine.Modification{
				Power:     1,
				Toughness: 1,
				Duration:  "permanent",
			})
			buffed++
		}
	}
	emit(gs, "soraya_anthem", perm.Card.DisplayName(), map[string]interface{}{
		"seat":   seat,
		"buffed": buffed,
	})
}

// ---------------------------------------------------------------------------
// 17. Tergrid, God of Fright
//
// "Whenever an opponent discards a card or sacrifices a nontoken
// permanent, you may put that card from a graveyard onto the battlefield
// under your control."
//
// Implementation: listen on permanent_ltb for sacrifice events from
// opponents. We grab the card and put it onto our battlefield.
// ---------------------------------------------------------------------------

func registerTergrid(r *Registry) {
	r.OnTrigger("Tergrid, God of Fright", "permanent_sacrificed", tergridTrigger)
	r.OnTrigger("Tergrid, God of Fright // Tergrid's Lantern", "permanent_sacrificed", tergridTrigger)
	r.OnTrigger("Tergrid, God of Fright", "card_discarded", tergridDiscardTrigger)
	r.OnTrigger("Tergrid, God of Fright // Tergrid's Lantern", "card_discarded", tergridDiscardTrigger)
}

func tergridTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if gs.Flags["tergrid_resolving"] > 0 {
		return
	}
	dyingPerm, _ := ctx["perm"].(*gameengine.Permanent)
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat == perm.Controller {
		return
	}
	if dyingPerm == nil || dyingPerm.Card == nil || dyingPerm.IsToken() {
		return
	}
	gs.Flags["tergrid_resolving"]++
	defer func() { gs.Flags["tergrid_resolving"]-- }()
	// Steal the card: find it in the opponent's graveyard and move it.
	oppSeat := controllerSeat
	if oppSeat < 0 || oppSeat >= len(gs.Seats) {
		return
	}
	card := dyingPerm.Card
	opp := gs.Seats[oppSeat]
	// Remove from opponent's graveyard and put onto Tergrid controller's battlefield.
	found := false
	for i, c := range opp.Graveyard {
		if c == card {
			opp.Graveyard = append(opp.Graveyard[:i], opp.Graveyard[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return
	}
	seat := perm.Controller
	newPerm := enterBattlefieldWithETB(gs, seat, card, false)
	if newPerm == nil {
		return
	}
	gs.LogEvent(gameengine.Event{
		Kind:   "tergrid_steal",
		Seat:   seat,
		Target: oppSeat,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"stolen_card": card.DisplayName(),
			"from_seat":   oppSeat,
		},
	})
	emit(gs, "tergrid_steal", perm.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"stolen":    card.DisplayName(),
		"from_seat": oppSeat,
	})
}

// tergridDiscardTrigger fires when any player discards a card.
// Tergrid steals discarded permanents (puts on battlefield) and
// non-permanents (puts into hand) from opponents.
func tergridDiscardTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	if gs.Flags == nil {
		gs.Flags = map[string]int{}
	}
	if gs.Flags["tergrid_resolving"] > 0 {
		return
	}
	discarderSeat, _ := ctx["discarder_seat"].(int)
	if discarderSeat == perm.Controller {
		return
	}
	card, _ := ctx["card"].(*gameengine.Card)
	if card == nil {
		return
	}
	isPermanent, _ := ctx["is_permanent"].(bool)
	if !isPermanent {
		return
	}

	oppSeat := discarderSeat
	if oppSeat < 0 || oppSeat >= len(gs.Seats) {
		return
	}
	opp := gs.Seats[oppSeat]
	found := false
	for i, c := range opp.Graveyard {
		if c == card {
			opp.Graveyard = append(opp.Graveyard[:i], opp.Graveyard[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return
	}

	seat := perm.Controller
	newPerm := enterBattlefieldWithETB(gs, seat, card, false)
	if newPerm == nil {
		return
	}
	gs.LogEvent(gameengine.Event{
		Kind:   "tergrid_steal",
		Seat:   seat,
		Target: oppSeat,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"stolen_card":  card.DisplayName(),
			"from_seat":    oppSeat,
			"from_discard": true,
			"is_permanent": isPermanent,
		},
	})
	emit(gs, "tergrid_steal", perm.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"stolen":    card.DisplayName(),
		"from_seat": oppSeat,
		"source":    "discard",
	})
}

// ---------------------------------------------------------------------------
// 18. Ulrich of the Krallenhorde // Ulrich, Uncontested Alpha (DFC)
//
// Front: "Whenever this creature enters or transforms into Ulrich of
// the Krallenhorde, target creature gets +4/+4 until end of turn."
// Back: "Whenever this creature transforms into Ulrich, Uncontested
// Alpha, you may have it fight target non-Werewolf creature."
//
// Implementation: ETB handler for the front-face +4/+4 buff to best
// creature. DFC transform triggers would need the transform event.
// ---------------------------------------------------------------------------

func registerUlrich(r *Registry) {
	r.OnETB("Ulrich of the Krallenhorde", ulrichETB)
	// The transform event fires after the card has turned over, so the
	// permanent carries whichever face it is on now: register under both
	// face names. OnTriggerIf keeps other permanents' transforms (the
	// Werewolves around it) off the stack (tape r6 g503).
	for _, name := range []string{"Ulrich of the Krallenhorde", "Ulrich, Uncontested Alpha",
		"Ulrich of the Krallenhorde // Ulrich, Uncontested Alpha"} {
		r.OnTriggerIf(name, "transform", ulrichTransformTrigger, ulrichOwnTransform)
	}
}

// ulrichOwnTransform: the transform event is this permanent's.
func ulrichOwnTransform(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if perm == nil || ctx == nil {
		return false
	}
	p, _ := ctx["perm"].(*gameengine.Permanent)
	return p == perm
}

func ulrichETB(gs *gameengine.GameState, perm *gameengine.Permanent) {
	if gs == nil || perm == nil {
		return
	}
	ulrichFrontBuff(gs, perm)
}

// ulrichFrontBuff — "target creature gets +4/+4 until end of turn."
func ulrichFrontBuff(gs *gameengine.GameState, perm *gameengine.Permanent) {
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	// Prefer another creature, but "target creature" includes Ulrich
	// himself: alone on the battlefield he buffs himself (tape r9 g803
	// #694, where skipping him left no target and nothing happened).
	var best *gameengine.Permanent
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p == perm || !p.IsCreature() || p.PhasedOut {
			continue
		}
		if best == nil || p.Power() > best.Power() {
			best = p
		}
	}
	if best == nil && perm.IsCreature() && !perm.PhasedOut {
		best = perm
	}
	if best == nil {
		return
	}
	best.Modifications = append(best.Modifications, gameengine.Modification{
		Power:     4,
		Toughness: 4,
		Duration:  "until_end_of_turn",
	})
	emit(gs, "ulrich_front_buff", perm.Card.DisplayName(), map[string]interface{}{
		"seat":   seat,
		"target": best.Card.DisplayName(),
		"buff":   "+4/+4",
	})
}

// ulrichTransformTrigger — fires on any transform event. Check if this
// is Ulrich transforming, then apply the correct face effect.
func ulrichTransformTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil || !ulrichOwnTransform(gs, perm, ctx) {
		return
	}
	// Which face it turned INTO is the permanent's state now; the face
	// names can be the full "front // back" name, which named both faces
	// and made every transform a fight (tape r6 g503 #778).
	if perm.Transformed {
		// Back face: fight the strongest non-Werewolf opponent creature.
		ulrichBackFight(gs, perm)
	} else {
		// Front face: +4/+4 to target creature.
		ulrichFrontBuff(gs, perm)
	}
}

// ulrichBackFight — "you may have it fight target non-Werewolf creature
// you don't control." Pick the strongest non-Werewolf opponent creature.
func ulrichBackFight(gs *gameengine.GameState, perm *gameengine.Permanent) {
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	var target *gameengine.Permanent
	for _, opp := range gs.Opponents(seat) {
		if opp < 0 || opp >= len(gs.Seats) {
			continue
		}
		for _, p := range gs.Seats[opp].Battlefield {
			if p == nil || !p.IsCreature() {
				continue
			}
			// Skip Werewolves.
			isWerewolf := false
			if p.Card != nil {
				for _, t := range p.Card.Types {
					if strings.EqualFold(t, "werewolf") {
						isWerewolf = true
						break
					}
				}
			}
			if isWerewolf {
				continue
			}
			if target == nil || p.Power() > target.Power() {
				target = p
			}
		}
	}
	if target == nil {
		return
	}
	// Fight: Ulrich deals damage equal to its power to target, target
	// deals damage equal to its power back.
	ulrichPower := gs.PowerOf(perm)
	targetPower := gs.PowerOf(target)
	// #1136 — real fight damage (was an unread "damage_marked" counter).
	gameengine.FightPermanents(gs, perm, target, perm)
	emit(gs, "ulrich_fight", perm.Card.DisplayName(), map[string]interface{}{
		"seat":         seat,
		"target":       target.Card.DisplayName(),
		"ulrich_power": ulrichPower,
		"target_power": targetPower,
	})
}

// ---------------------------------------------------------------------------
// 19. Varina, Lich Queen
//
// "Whenever you attack with one or more Zombies, draw that many cards,
// then discard that many cards. You gain that much life."
// ---------------------------------------------------------------------------

func registerVarina(r *Registry) {
	// "You attack with one or more Zombies" is the trigger condition: an
	// attack with no Zombie does not trigger it (tape r16 g1504 #502: S1
	// attacked with Tireless Provisioner alone).
	r.OnTriggerIf("Varina, Lich Queen", "creature_attacks", varinaTrigger, varinaTriggers)
}

func varinaTriggers(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) bool {
	if gs == nil || perm == nil || ctx == nil {
		return false
	}
	atk, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	if atk == nil || atk.Controller != perm.Controller {
		return false
	}
	return varinaAttackingZombies(gs, perm.Controller) > 0
}

// varinaAttackingZombies counts the attacking Zombies seat controls.
func varinaAttackingZombies(gs *gameengine.GameState, seat int) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p != nil && p.Card != nil && p.IsCreature() && p.IsAttacking() && gameengine.CardIsCreatureType(p.Card, "zombie") {
			n++
		}
	}
	return n
}

func varinaTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	attackerPerm, _ := ctx["attacker_perm"].(*gameengine.Permanent)
	if attackerPerm == nil || attackerPerm.Controller != perm.Controller {
		return
	}
	seat := perm.Controller
	if seat < 0 || seat >= len(gs.Seats) {
		return
	}
	s := gs.Seats[seat]
	// De-dupe: oracle says "one or more Zombies" — fires once per combat.
	if s.Flags != nil && s.Flags["varina_triggered_this_combat"] > 0 {
		return
	}
	if s.Flags == nil {
		s.Flags = map[string]int{}
	}
	s.Flags["varina_triggered_this_combat"] = 1
	// "draw that many cards" — the Zombies you attacked with, not every
	// Zombie you control (#1399: two attacking out of four drew four).
	zombieCount := varinaAttackingZombies(gs, seat)
	if zombieCount == 0 {
		return
	}
	// Draw that many cards.
	for i := 0; i < zombieCount; i++ {
		drawOne(gs, seat, perm.Card.DisplayName())
	}
	// Discard that many cards (from hand, put in graveyard).
	discarded := 0
	for i := 0; i < zombieCount && len(s.Hand) > 0; i++ {
		// Discard last card in hand (simple heuristic).
		card := s.Hand[len(s.Hand)-1]
		gameengine.DiscardCard(gs, card, seat)
		discarded++
	}
	// Gain that much life.
	gameengine.GainLife(gs, seat, zombieCount, perm.Card.DisplayName())
	emit(gs, "varina_attack", perm.Card.DisplayName(), map[string]interface{}{
		"seat":      seat,
		"zombies":   zombieCount,
		"drawn":     zombieCount,
		"discarded": discarded,
		"life":      zombieCount,
	})
}

// ---------------------------------------------------------------------------
// 20. Voja, Jaws of the Conclave
//
// "Whenever Voja attacks, choose one:
// - Put a +1/+1 counter on each Elf you control.
// - Voja deals damage equal to its power to any target."
//
// Implementation: listen on combat_damage_player (proxy for attack).
// Heuristic: if we have Elves, buff them; otherwise, deal damage.
// ---------------------------------------------------------------------------

func registerVoja(r *Registry) {
	r.OnTrigger("Voja, Jaws of the Conclave", "combat_damage_player", vojaTrigger)
}

func vojaTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	sourceSeat, _ := ctx["source_seat"].(int)
	sourceName, _ := ctx["source_card"].(string)
	if sourceSeat != perm.Controller || !strings.EqualFold(sourceName, perm.Card.DisplayName()) {
		return
	}
	seat := perm.Controller
	s := gs.Seats[seat]
	// Count Elves.
	elfCount := 0
	for _, p := range s.Battlefield {
		if p == nil || p.Card == nil || !p.IsCreature() {
			continue
		}
		for _, t := range p.Card.Types {
			if strings.EqualFold(t, "elf") {
				elfCount++
				break
			}
		}
	}
	if elfCount > 0 {
		// Mode 1: put +1/+1 on each Elf.
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || !p.IsCreature() {
				continue
			}
			for _, t := range p.Card.Types {
				if strings.EqualFold(t, "elf") {
					p.AddCounter("+1/+1", 1)
					break
				}
			}
		}
		emit(gs, "voja_elf_buff", perm.Card.DisplayName(), map[string]interface{}{
			"seat":  seat,
			"elves": elfCount,
		})
	} else {
		// Mode 2: deal damage equal to power to random opponent.
		opps := gs.Opponents(seat)
		if len(opps) > 0 {
			target := opps[0]
			if gs.Rng != nil {
				target = opps[gs.Rng.Intn(len(opps))]
			}
			dmg := perm.Power()
			gameengine.DealDamage(gs, target, dmg, perm.Card.DisplayName())
			_ = gs.CheckEnd()
		}
		emit(gs, "voja_damage", perm.Card.DisplayName(), map[string]interface{}{
			"seat":   seat,
			"damage": perm.Power(),
		})
	}
}

// ---------------------------------------------------------------------------
// 21. Y'shtola, Night's Blessed — moved to yshtola_nights_blessed.go
// (Batch #30 rewrite). Original handler used incorrect oracle text
// ("ETB draw cards = power"); real text is end-step 4-life-loss draw +
// noncreature MV3+ ping/lifegain. See yshtola_nights_blessed.go.
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// 22. Yarus, Roar of the Old Gods
//
// "Whenever a face-down permanent you control dies, reveal it. If it's a
// creature card, return it to the battlefield face up."
//
// Implementation: listen on creature_dies, check for face-down flag.
// If the dying permanent was face-down and is a creature card, return
// it to battlefield.
// ---------------------------------------------------------------------------

func registerYarus(r *Registry) {
	r.OnTrigger("Yarus, Roar of the Old Gods", "creature_dies", yarusTrigger)
}

func yarusTrigger(gs *gameengine.GameState, perm *gameengine.Permanent, ctx map[string]interface{}) {
	if gs == nil || perm == nil {
		return
	}
	dyingPerm, _ := ctx["perm"].(*gameengine.Permanent)
	controllerSeat, _ := ctx["controller_seat"].(int)
	if controllerSeat != perm.Controller {
		return
	}
	if dyingPerm == nil || dyingPerm.Card == nil {
		return
	}
	// Check for face-down flag.
	if dyingPerm.Flags == nil {
		return
	}
	if _, ok := dyingPerm.Flags["face_down"]; !ok {
		return
	}
	// If it's a creature card, return it to battlefield face up.
	if !cardHasType(dyingPerm.Card, "creature") {
		return
	}
	// Remove from graveyard and return to battlefield.
	seat := perm.Controller
	s := gs.Seats[seat]
	card := dyingPerm.Card
	// §800.4a (r63 CONSERVATION residual class, Gisa sibling sweep): the
	// death that fired this trigger can also eliminate the card's owner
	// in the same batch — the card has left the game (ID ceased, dead
	// zones census-skipped); reanimating the pointer resurrects a ceased
	// card into a walked zone.
	if card.Owner >= 0 && card.Owner < len(gs.Seats) &&
		(gs.Seats[card.Owner] == nil || gs.Seats[card.Owner].LeftGame) {
		return
	}
	for i, c := range s.Graveyard {
		if c == card {
			s.Graveyard = append(s.Graveyard[:i], s.Graveyard[i+1:]...)
			break
		}
	}
	newPerm := enterBattlefieldWithETB(gs, seat, card, false)
	if newPerm == nil {
		return
	}
	gs.LogEvent(gameengine.Event{
		Kind:   "yarus_return",
		Seat:   seat,
		Source: perm.Card.DisplayName(),
		Details: map[string]interface{}{
			"returned_card": card.DisplayName(),
		},
	})
	emit(gs, "yarus_return", perm.Card.DisplayName(), map[string]interface{}{
		"seat":     seat,
		"returned": card.DisplayName(),
	})
}

// ---------------------------------------------------------------------------
// 23. Ashling the Pilgrim // Ashling the Extinguisher (multiple Ashlings)
//
// Ashling the Pilgrim: "{1}{R}: Put a +1/+1 counter on Ashling.
// If this is the third time this ability has resolved this turn, remove
// all +1/+1 counters. It deals that much damage to each creature and
// each player."
//
// Implementation: OnActivated for the +1/+1 counter ability with
// the third-activation boardwipe.
// ---------------------------------------------------------------------------

func registerAshling(r *Registry) {
	r.OnActivated("Ashling the Pilgrim", ashlingActivate)
}

func ashlingActivate(gs *gameengine.GameState, src *gameengine.Permanent, abilityIdx int, ctx map[string]interface{}) {
	if gs == nil || src == nil {
		return
	}
	src.AddCounter("+1/+1", 1)
	// Track activations this turn via flags.
	if src.Flags == nil {
		src.Flags = map[string]int{}
	}
	src.Flags["ashling_activations"]++
	activations := src.Flags["ashling_activations"]
	if activations >= 3 {
		// Remove all +1/+1 counters and deal that much damage to each
		// creature and each player.
		dmg := src.Counters["+1/+1"]
		src.Counters["+1/+1"] = 0
		src.Flags["ashling_activations"] = 0
		// Damage all players.
		for i, s := range gs.Seats {
			if s == nil || s.Lost {
				continue
			}
			gameengine.DealDamage(gs, i, dmg, src.Card.DisplayName())
		}
		_ = gs.CheckEnd()
		// Damage all creatures (mark damage for SBA).
		for _, s := range gs.Seats {
			if s == nil {
				continue
			}
			for _, p := range s.Battlefield {
				if p == nil || !p.IsCreature() {
					continue
				}
				p.MarkedDamage += dmg
			}
		}
		gs.LogEvent(gameengine.Event{
			Kind:   "ashling_explosion",
			Seat:   src.Controller,
			Source: src.Card.DisplayName(),
			Amount: dmg,
		})
	}
	emit(gs, "ashling_activate", src.Card.DisplayName(), map[string]interface{}{
		"seat":        src.Controller,
		"activations": activations,
		"counters":    src.Counters["+1/+1"],
	})
}
