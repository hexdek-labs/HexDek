package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// fireObserverETBTriggers scans all permanents on the battlefield for
// triggered abilities that fire when another permanent enters. Handles
// parser events like "another_typed_enters", "tribe_you_control_etb",
// "ally_etb", "creature_etb_any", etc. — all of which normalize to "etb"
// via the alias table.
//
// Per CR §603.6a, observer ETB triggers use the entering permanent's
// characteristics as it exists on the battlefield.
// FireObserverETBTriggers is the exported wrapper so per_card handlers
// (token creation, flicker, etc.) can invoke observer ETB dispatch.
func FireObserverETBTriggers(gs *GameState, entering *Permanent) {
	fireObserverETBTriggers(gs, entering)
}

// observerTriggeredFromAbility yields the effective observer-ETB Triggered
// for an AST ability, transparently unwrapping the landfall ability-word
// shape. Thor parses "Landfall — Whenever a land you control enters, …" as a
// Static{Modification.ModKind=="ability_word", Args=["landfall","triggered",
// *Triggered]} wrapper rather than a top-level *Triggered, so the observer
// scan (which type-asserts *Triggered) never reached it. Returns
// (trigger, isLandfall): isLandfall routes the caller to the land-scoped
// match. Scoped to the "landfall" ability word specifically — other ability
// words (constellation, magecraft, …) own dedicated dispatchers and must not
// be double-fired here.
func observerTriggeredFromAbility(ab gameast.Ability) (*gameast.Triggered, bool) {
	if t, ok := ab.(*gameast.Triggered); ok {
		return t, false
	}
	st, ok := ab.(*gameast.Static)
	if !ok || st.Modification == nil || st.Modification.ModKind != "ability_word" {
		return nil, false
	}
	args := st.Modification.Args
	if len(args) < 3 {
		return nil, false
	}
	word, _ := args[0].(string)
	if word != "landfall" {
		// Any other ability word without a dedicated dispatcher
		// ("Alliance — Whenever another creature you control enters, …")
		// is an ordinary observer trigger: the subject in its raw text
		// decides who it watches (etb_subject_scope.go), and a self-ETB
		// wording ("Revolt — When this creature enters, …") is filtered
		// out there as before.
		return unwrapAbilityWordTriggered(ab), false
	}
	if t, ok := args[2].(*gameast.Triggered); ok {
		return t, true
	}
	return nil, false
}

// cardHasObserverETBCandidate reports whether ANY ability on this card's
// AST could ever reach the dispatch body of the observer scan below.
//
// Why this exists: fireObserverETBTriggers runs on EVERY permanent that
// enters, and walks every seat's entire battlefield. For each permanent
// it then walks the whole ability list, calling observerTriggeredFromAbility
// and EventEquals on each. Almost nothing on a board observes ETBs, and a
// token swarm is thousands of permanents that observe nothing at all, so
// the scan spends its time proving a negative it has already proved.
//
// The answer is a pure function of Card.AST — observerTriggeredFromAbility
// reads only the ability, and EventEquals only a static alias table — so it
// memoizes with NO invalidation hook required. The key is the AST POINTER,
// not a ready bool: a DFC transform reassigns Card.AST in place, and keying
// on the pointer makes that staleness impossible to reintroduce (the r157
// lesson, same shape as OracleTextCache and the r164 predicate bits).
//
// Contrast the soulbond/evolve scans, which cannot be memoized this way:
// their key would have to be charCacheEpoch, which is bumped by any
// characteristics mutation INCLUDING a permanent entering, so the memo
// would hit 0% exactly in the swarm that needs it. Card.AST does not change
// when a permanent enters. It changes when the card transforms, which is
// exactly when this answer should change.
//
// Equivalence: the loop below can only produce an effect for an ability
// that passes `trig != nil && trig.Effect != nil` AND then either takes the
// landfall branch or satisfies EventEquals(event, "etb"). Everything before
// those tests is pure. So a card for which no ability satisfies that
// disjunction makes the entire inner loop a no-op, and skipping it outright
// reaches the identical state. The later gates (isSelfTrigger, the actor
// matchers, the per_card hook guards) only filter FURTHER, so this
// candidate test is a strict superset of what can survive them.
func cardHasObserverETBCandidate(c *Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	if c.obsETBAST == c.AST {
		return c.obsETBCand
	}
	v := false
	for _, ab := range c.AST.Abilities {
		trig, landfall := observerTriggeredFromAbility(ab)
		if trig == nil || trig.Effect == nil {
			continue
		}
		if landfall || isObserverETBEvent(trig) {
			v = true
			break
		}
	}
	c.obsETBCand = v
	c.obsETBAST = c.AST
	return v
}

func fireObserverETBTriggers(gs *GameState, entering *Permanent) {
	if gs == nil || entering == nil || entering.Card == nil {
		return
	}
	// Graveyard cards that return themselves (Bloodghast; after the
	// battlefield observers, graveyard_enter_triggers.go).
	defer fireGraveyardEnterTriggers(gs, entering)

	apnapOrder := APNAPOrder(gs)
	for _, seatIdx := range apnapOrder {
		seat := gs.Seats[seatIdx]
		if seat == nil {
			continue
		}
		perms := make([]*Permanent, len(seat.Battlefield))
		copy(perms, seat.Battlefield)

		for _, observer := range perms {
			if observer == nil || observer.Card == nil || observer.Card.AST == nil {
				continue
			}
			if observer == entering {
				continue
			}
			// r180 — one memo hit instead of an ability walk for the
			// overwhelming majority of permanents, which observe nothing.
			if !cardHasObserverETBCandidate(observer.Card) {
				continue
			}

			for _, ab := range observer.Card.AST.Abilities {
				trig, landfall := observerTriggeredFromAbility(ab)
				if trig == nil || trig.Effect == nil {
					continue
				}

				if landfall {
					// CR landfall — "Whenever a land you control enters". Thor
					// parses this ability word as a Static[ability_word →
					// Triggered] wrapper, so the top-level *Triggered scan
					// never saw it and EVERY generic-AST landfall payoff
					// (Lotus Cobra, Scute Swarm, Tireless Provisioner, …) was
					// inert. The landfall ability word is by definition
					// you-control, so fire once per LAND entering under the
					// observer's control. Skip the observer's own ETB (a
					// landfall payoff watches OTHER lands; a land's own ETB is
					// the entering-self path's job) and skip when a per_card
					// handler already owns this card's land ETB (no double-fire,
					// same guard as the nil-actor branch below — Tireless
					// Tracker et al.).
					if observer == entering {
						continue
					}
					if HasTriggerHook != nil &&
						(HasTriggerHook(observer.Card.DisplayName(), "permanent_etb") ||
							HasTriggerHook(observer.Card.DisplayName(), "nonland_permanent_etb")) {
						continue
					}
					if !(entering.IsLand() && entering.Controller == observer.Controller) {
						continue
					}
				} else {
					if !isObserverETBEvent(trig) {
						continue
					}

					// Nil-actor triggers whose raw subject names who is watched
					// ("whenever another creature enters", "whenever an artifact
					// enters", "whenever a land enters under an opponent's
					// control") are matched by that subject, whatever event name
					// the parser chose (etb_subject_scope.go). Before this only
					// the "... you control enters" wordings ever reached here:
					// Essence Warden, Leonin Elder and Pandemonium never saw the
					// permanents they watch.
					subjectMatch, subjectHandled := false, false
					if trig.Trigger.Actor == nil {
						subjectMatch, subjectHandled = observerETBMatchesBySubject(trig, observer, entering)
					}
					if subjectHandled {
						if !subjectMatch {
							continue
						}
						if HasTriggerHook != nil &&
							(HasTriggerHook(observer.Card.DisplayName(), "permanent_etb") ||
								HasTriggerHook(observer.Card.DisplayName(), "nonland_permanent_etb") ||
								HasTriggerHook(observer.Card.DisplayName(), "creature_etb")) {
							continue
						}
					} else if isSelfTrigger(trig) && !dualSelfObserverEvents[strings.ToLower(strings.TrimSpace(trig.Trigger.Event))] {
						continue
					} else if trig.Trigger.Actor == nil {
						// Nil-actor observer triggers (the parser drops actor phrases):
						// match by event name + raw-recovered filter; non-nil actors keep
						// the structured matcher.
						// per_card handlers own the nuanced cards (Soul Warden
						// class): skip the raw-fallback dispatch when one is
						// registered for an ETB event — same no-double-fire guard
						// as the attack dispatch (HasTriggerHook).
						if HasTriggerHook != nil &&
							(HasTriggerHook(observer.Card.DisplayName(), "permanent_etb") ||
								HasTriggerHook(observer.Card.DisplayName(), "nonland_permanent_etb") ||
								HasTriggerHook(observer.Card.DisplayName(), "creature_etb")) {
							continue
						}
						if !observerETBMatchesByRaw(trig, observer, entering) {
							continue
						}
					} else if !observerETBMatches(trig, observer, entering) {
						continue
					}
				}

				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: observer.Controller,
					Source: observer.Card.DisplayName(),
					Details: map[string]interface{}{
						"event":    "observer_etb",
						"entering": entering.Card.DisplayName(),
						"rule":     "603.6a",
					},
				})

				// CR §614 — consult would_fire_etb_trigger so Panharmonicon
				// and friends double observer ETB triggers (e.g. Soul
				// Warden firing twice when Panharmonicon is in play and a
				// creature ETBs). ev.Source = observer per the handler
				// convention: the replacement is keyed on the permanent
				// whose ability is firing, not on the entering permanent.
				// "Whenever one or more <things> you control enter": one
				// trigger for permanents entering together, counting them
				// for "that many" (group_enter_triggers.go).
				if isGroupEnterTrigger(trig) {
					if accumulateHeldGroupEnter(gs, observer, trig) {
						continue
					}
					n, cancelled := FireETBTriggerEventFor(gs, observer, entering)
					if cancelled {
						continue
					}
					holdTriggerOnce(gs, observer, func(item *StackItem) bool { return item.Trigger == trig }, func() {
						for i := 0; i < n; i++ {
							withTriggerEventCtx(gs, -1, 1, func() {
								withoutSourceTriggerDoubling(gs, func() { PushTriggeredAbilityNode(gs, observer, trig) })
							})
						}
					})
					continue
				}
				n, cancelled := FireETBTriggerEventFor(gs, observer, entering)
				if cancelled {
					continue
				}
				for i := 0; i < n; i++ {
					// The entering permanent is the trigger's event object:
					// "whenever a creature an opponent controls enters, you
					// may have that player lose 1 life" means that
					// creature's controller (Blood Seeker, Suture Priest),
					// not the first opponent.
					withTriggerEventObject(gs, entering, func() {
						withoutSourceTriggerDoubling(gs, func() { PushTriggeredAbilityNode(gs, observer, trig) })
					})
					if gs.CheckEnd() {
						return
					}
				}
			}
		}
	}

	// CR §702.100 — Evolve is a keyword-driven observer-ETB trigger (not parsed
	// into a generic AST Triggered node), so it isn't reached by the AST scan
	// above. Fire it here, the single chokepoint every ETB (cast + non-cast)
	// funnels through. Scoped to the entering creature's controller — evolve
	// only watches creatures entering under ITS controller's control.
	FireEvolveTriggers(gs, entering.Controller, entering)

	// CR §702.95a — Soulbond is likewise a keyword-driven observer-ETB hook
	// (the pairing isn't a parsed AST Triggered node). Fire it at the same
	// chokepoint, scoped to the entering creature's controller — soulbond only
	// pairs creatures under one player's control. This runs AFTER the per-card
	// OnETB hook (InvokeETBHook precedes fireObserverETBTriggers in the ETB
	// dispatcher), so Deadeye Navigator — which self-pairs via PairSoulbond in
	// its own handler — is already IsPaired here and the (e) half no-ops; the
	// both-unpaired gate inside PairSoulbond makes any double-pair attempt a
	// no-op regardless.
	FireSoulbondTriggers(gs, entering.Controller, entering)
}

// observerETBMatches checks if the entering permanent matches an observer
// trigger's actor filter. Handles "a creature", "another creature you
// control", "a nontoken creature", type-based filters, etc.
func observerETBMatches(trig *gameast.Triggered, observer, entering *Permanent) bool {
	if trig.Trigger.Actor == nil {
		return false
	}

	base := strings.ToLower(trig.Trigger.Actor.Base)
	enteringCard := entering.Card

	isAnother := strings.Contains(base, "another")
	if isAnother && entering == observer {
		return false
	}

	cleanBase := strings.TrimPrefix(base, "another_")
	cleanBase = strings.TrimPrefix(cleanBase, "a_")

	switch {
	case cleanBase == "creature" || cleanBase == "nontoken_creature":
		// IsCreature, not the printed type line: a Theros god below its
		// devotion threshold or a bestowed Aura is not a creature.
		if !entering.IsCreature() {
			return false
		}
		if cleanBase == "nontoken_creature" && entering.IsToken() {
			return false
		}

	case cleanBase == "permanent" || cleanBase == "nontoken_permanent":
		if cleanBase == "nontoken_permanent" && entering.IsToken() {
			return false
		}

	case cleanBase == "artifact":
		if !entering.hasType("artifact") && (enteringCard == nil || !cardHasType(enteringCard, "artifact")) {
			return false
		}

	case cleanBase == "enchantment":
		if !entering.hasType("enchantment") && (enteringCard == nil || !cardHasType(enteringCard, "enchantment")) {
			return false
		}

	case cleanBase == "land":
		if !entering.hasType("land") && (enteringCard == nil || !cardHasType(enteringCard, "land")) {
			return false
		}

	case cleanBase == "planeswalker":
		if !entering.hasType("planeswalker") && (enteringCard == nil || !cardHasType(enteringCard, "planeswalker")) {
			return false
		}

	default:
		if enteringCard != nil && !cardHasType(enteringCard, cleanBase) &&
			!entering.hasType(cleanBase) && !cardHasSubtype(enteringCard, cleanBase) {
			return false
		}
	}

	ctrl := strings.ToLower(trig.Trigger.Actor.Quantifier)
	if ctrl == "" {
		ctrl = strings.ToLower(trig.Trigger.Controller)
	}
	if ctrl == "you" || ctrl == "you_control" {
		if entering.Controller != observer.Controller {
			return false
		}
	}
	if ctrl == "opponent" || ctrl == "an_opponent" {
		if entering.Controller == observer.Controller {
			return false
		}
	}

	if !actorQualifiersAllow(trig.Trigger.Actor, observer, entering) {
		return false
	}
	return etbHeadManaValueAllows(trig, entering)
}

// fireObserverCastTriggers scans all permanents for triggered abilities that
// fire when a spell is cast. Handles parser events like "cast_filtered",
// "cast_any", "opp_cast", etc. — all normalize to "cast" via the alias table.
//
// Called from fireCastTriggers in stack.go.
func fireObserverCastTriggers(gs *GameState, casterSeat int, card *Card) {
	if gs == nil || card == nil {
		return
	}

	for _, seatIdx := range APNAPOrder(gs) {
		seat := gs.Seats[seatIdx]
		if seat == nil {
			continue
		}
		perms := make([]*Permanent, len(seat.Battlefield))
		copy(perms, seat.Battlefield)

		for _, observer := range perms {
			if observer == nil || observer.Card == nil || observer.Card.AST == nil {
				continue
			}

			for _, ab := range observer.Card.AST.Abilities {
				trig, ok := ab.(*gameast.Triggered)
				if !ok {
					// An ability-word cast trigger on a permanent ("Opus —
					// Whenever you cast an instant or sorcery spell, ...",
					// "Repartee — ...", "Flurry — Whenever you cast your
					// second spell each turn, ..."): the inner trigger of
					// the Static{ability_word} wrapper. Heroic and
					// magecraft keep their own dispatch.
					trig = unwrapAbilityWordTriggered(ab)
				}
				if trig == nil || trig.Effect == nil {
					continue
				}

				if !EventEquals(trig.Trigger.Event, "cast") {
					continue
				}

				if isSelfTrigger(trig) {
					continue
				}

				origEvent := strings.ToLower(strings.TrimSpace(trig.Trigger.Event))

				if strings.Contains(origEvent, "opp") {
					if casterSeat == observer.Controller {
						continue
					}
				}

				if trig.Trigger.Actor != nil {
					base := strings.ToLower(trig.Trigger.Actor.Base)
					if base != "" && base != "spell" && base != "a_spell" {
						if card != nil && !matchesActorFilter(card, base) {
							continue
						}
					}
				} else {
					// per_card handlers own the nuanced cards (Young Pyromancer,
					// Monastery Mentor): skip the raw-fallback dispatch when one
					// is registered for a cast event — no-double-fire guard.
					if HasTriggerHook != nil &&
						(HasTriggerHook(observer.Card.DisplayName(), "spell_cast") ||
							HasTriggerHook(observer.Card.DisplayName(), "noncreature_spell_cast") ||
							HasTriggerHook(observer.Card.DisplayName(), "instant_or_sorcery_cast") ||
							HasTriggerHook(observer.Card.DisplayName(), "creature_spell_cast") ||
							HasTriggerHook(observer.Card.DisplayName(), "spell_cast_by_opponent")) {
						continue
					}
					if !observerCastMatchesByRaw(gs, trig, observer, casterSeat, card) {
						// Nil-actor cast triggers: who/filter recovered from the raw
						// oracle wording, fail-closed (r63 observer dispatch fix).
						continue
					}
				}
				// "a spell with mana value 4 or greater" (cast_mana_value_rider.go);
				// "equal to the number of charge counters on this artifact"
				// reads the observer.
				if !castManaValueRiderOKFor(gs, trig.Raw, card, observer) {
					continue
				}

				gs.LogEvent(Event{
					Kind: "trigger_fires", Seat: observer.Controller,
					Source: observer.Card.DisplayName(),
					Details: map[string]interface{}{
						"event":      "observer_cast",
						"spell_name": card.DisplayName(),
						"caster":     casterSeat,
						"rule":       "603.3a",
					},
				})

				// The caster is the trigger's event player: "whenever a
				// player casts a spell, that player draws a card" (Glademuse,
				// Forced Fruition, Spellshock) means the caster, not the
				// first opponent.
				withTriggerEventSpell(gs, casterSeat, castStackItem(gs, card), func() {
					PushTriggeredAbilityNode(gs, observer, trig)
				})
				if gs.CheckEnd() {
					return
				}
			}
		}
	}
}

// fireBlockTriggers fires AST-driven block triggers after blockers are declared.
// Handles: "whenever ~ blocks" (self), "whenever ~ becomes blocked" (self on
// attacker), and observer block triggers on other permanents.
func fireBlockTriggers(gs *GameState, attackers []*Permanent, blockerMap map[*Permanent][]*Permanent) {
	if gs == nil {
		return
	}

	// (1) Self-block triggers on blockers.
	for _, blockers := range blockerMap {
		for _, blocker := range blockers {
			if blocker == nil || blocker.Card == nil || blocker.Card.AST == nil {
				continue
			}
			for _, ab := range blocker.Card.AST.Abilities {
				trig, ok := ab.(*gameast.Triggered)
				if !ok || trig.Effect == nil {
					continue
				}
				if !EventEquals(trig.Trigger.Event, "block") {
					continue
				}
				if !isSelfTrigger(trig) {
					continue
				}
				PushTriggeredAbilityNode(gs, blocker, trig)
				if gs.CheckEnd() {
					return
				}
			}
		}
	}

	// (2) "Becomes blocked" triggers on attackers.
	for atk, blockers := range blockerMap {
		if len(blockers) == 0 {
			continue
		}
		for _, trig := range attackerBecomesBlockedTriggers(atk) {
			PushTriggeredAbilityNode(gs, atk, trig)
			if gs.CheckEnd() {
				return
			}
		}
	}

	// (3) "Attacks and isn't blocked" triggers (CR 509.3g).
	fireUnblockedAttackTriggers(gs, attackers, blockerMap)
}

// isBecomesBlockedEvent reports whether an AST trigger event name is one
// of the "whenever ~ becomes blocked" spellings.
func isBecomesBlockedEvent(ev string) bool {
	ev = strings.ToLower(strings.TrimSpace(ev))
	return EventEquals(ev, "blocked") || ev == "becomes_blocked" || ev == "becomes_blocked_by"
}

// attackerBecomesBlockedTriggers returns the "becomes blocked" triggered
// abilities printed on an attacker (self-wordings — the attacker IS the
// bearer). Single-sourced so the combat flow (fireBlockTriggers) and the
// PROGRESSION checker driver (FireBecomesBlockedTriggers) share the exact
// same match predicate.
func attackerBecomesBlockedTriggers(atk *Permanent) []*gameast.Triggered {
	if atk == nil || atk.Card == nil || atk.Card.AST == nil {
		return nil
	}
	var out []*gameast.Triggered
	for _, ab := range atk.Card.AST.Abilities {
		trig, ok := ab.(*gameast.Triggered)
		if !ok || trig.Effect == nil {
			continue
		}
		if !isBecomesBlockedEvent(trig.Trigger.Event) {
			continue
		}
		out = append(out, trig)
	}
	return out
}

// FireBecomesBlockedTriggers drives the "whenever ~ becomes blocked"
// dispatch for a single attacker as a self-contained, batch-wrapped
// stimulus (CR §509.4 — these fire as blockers are declared). The combat
// flow fires the same triggers inline in fireBlockTriggers under the
// declare-blockers priority batch; this entry point opens its own batch so
// the effect resolves immediately, for the PROGRESSION trigger-correctness
// harness and for any caller needing the isolated dispatch.
func FireBecomesBlockedTriggers(gs *GameState, atk *Permanent) {
	if gs == nil || atk == nil {
		return
	}
	trigs := attackerBecomesBlockedTriggers(atk)
	if len(trigs) == 0 {
		return
	}
	defer EndTriggerBatch(gs, BeginTriggerBatch(gs))
	for _, trig := range trigs {
		PushTriggeredAbilityNode(gs, atk, trig)
		if gs.CheckEnd() {
			return
		}
	}
}

// matchesActorFilter handles compound AST actor filter bases like
// "instant_or_sorcery_spell", "noncreature_spell", etc.
func matchesActorFilter(card *Card, base string) bool {
	clean := strings.TrimSuffix(base, "_spell")
	clean = strings.TrimSuffix(clean, " spell")

	if strings.HasPrefix(clean, "non") {
		negType := strings.TrimPrefix(clean, "non")
		return !cardHasType(card, negType)
	}

	if strings.Contains(clean, "_or_") {
		parts := strings.Split(clean, "_or_")
		for _, p := range parts {
			if cardHasType(card, strings.TrimSpace(p)) {
				return true
			}
		}
		return false
	}

	return cardHasType(card, clean)
}

// isObserverETBEvent: the trigger watches permanents entering. Besides the
// etb family this is "whenever a token you control enters", which the
// exporter files under token_event (Junk Winder; tape r7 g605: it never
// triggered across Clue, Treasure, Food and Gremlin tokens). The
// token_event wordings about tokens leaving stay out. The subject matcher
// (etb_subject_scope.go) then checks "a token you control".
func isObserverETBEvent(trig *gameast.Triggered) bool {
	if trig == nil {
		return false
	}
	if EventEquals(trig.Trigger.Event, "etb") {
		return true
	}
	if !strings.EqualFold(strings.TrimSpace(trig.Trigger.Event), "token_event") {
		return false
	}
	raw := strings.ToLower(trig.Raw)
	return strings.Contains(raw, "you control enters") || strings.Contains(raw, "you control enter,")
}
