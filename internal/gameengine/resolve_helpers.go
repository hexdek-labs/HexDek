package gameengine

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// manifestTopOfLibrary implements one CR §701.40 manifest: pops the top
// card of seatIdx's library and puts it onto the battlefield face down as
// the permanent of record (real-card overlay model — the 2/2 vanilla
// shape comes from the "manifest" FaceDownTemplate), then fires the
// standard ETB cascade. Returns true if a card was manifested. Shared by
// the "manifest" and "manifest_dread" resolveModificationEffect arms —
// the only difference between them is iteration count.
func manifestTopOfLibrary(gs *GameState, seatIdx int) bool {
	if gs == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) {
		return false
	}
	s := gs.Seats[seatIdx]
	if s == nil || len(s.Library) == 0 {
		return false
	}
	card := s.Library[0]
	s.Library = s.Library[1:]
	// Real-card overlay model (CR §701.34a): the real card stays the
	// permanent of record; the 2/2-vanilla face-down characteristics come
	// from the "manifest" FaceDownTemplate via the layers system. No
	// synthetic wrapper, no OriginalCard orphan on leave.
	perm := &Permanent{
		Card:          card,
		Controller:    seatIdx,
		Owner:         card.Owner,
		Timestamp:     gs.NextTimestamp(),
		Counters:      map[string]int{},
		SummoningSick: true,
	}
	makeFaceDown(gs, perm, "manifest", faceDownOpts{Markers: []string{"manifested", "face_down"}})
	s.Battlefield = append(s.Battlefield, perm)
	RegisterReplacementsForPermanent(gs, perm)
	FirePermanentETBTriggers(gs, perm)
	return true
}

func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// lifeChangeRe matches "lose N life" / "gain N life" patterns inside a
// raw clause. Used by resolveModificationEffect's life_effect fallback
// when the parser left the predicate unstructured (typically because of
// trailing "unless/if/when" qualifiers it couldn't lift). The sign of
// the returned delta encodes direction: positive = gain, negative = lose.
var lifeChangeRe = regexp.MustCompile(`\b(lose|gain)s?\s+(\d+)\s+life\b`)

func parseLifeChange(raw string) (int, bool) {
	m := lifeChangeRe.FindStringSubmatch(strings.ToLower(raw))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n <= 0 {
		return 0, false
	}
	if m[1] == "lose" {
		return -n, true
	}
	return n, true
}

// resolveModificationEffect handles ModificationEffect nodes — Wave 1a
// promoted labels that didn't get their own typed AST node. The Python
// parser emits these as Modification(kind="...", args=(...)) at effect
// positions; the loader decodes them into gameast.ModificationEffect.
//
// Philosophy: handle the top-frequency kinds with real game mutations
// (phase-out, stun, goad, investigate, keyword grants, etc.) and log
// the long tail as "modification_effect" events (which are NOT unknown_
// effect — they carry the structured kind label for downstream analysis).
func resolveModificationEffect(gs *GameState, src *Permanent, e *gameast.ModificationEffect) {
	switch e.ModKind {

	// #1322: "That creature's controller creates a 3/3 Frog Lizard" /
	// "... gains life equal to its power" (chain_possessive_controller.go).
	case "its_controller_life":
		if !resolveItsControllerLife(gs, src, e) {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}
	case "chain_controller_may":
		if !resolveChainControllerBasicSearch(gs, src, e) {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}
	case revealLandPickKind:
		if !resolveRevealLandPick(gs, src, modArgString(e.Args, 0)) {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}
	case "winnowing":
		resolveWinnowing(gs, src)
	case chainControllerClauseKind, "chain_controller_creates", "chain_controller_verb", "chain_controller_loses_var",
		"chain_that_player_loses", "chain_that_player_draws":
		ok := resolveChainControllerText(gs, src, modArgString(e.Args, 0)) || resolveThatPlayerText(gs, src, modArgString(e.Args, 0))
		reportEffectOutcome(gs, ok)
		if !ok {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}
	case "chain_possessive_controller":
		if !resolveChainPossessiveController(gs, src, e) && !resolveChainControllerText(gs, src, modArgString(e.Args, 0)) {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}

	// -----------------------------------------------------------------
	// Phase-out (CR §702.26). "this creature phases out" / "target
	// creature phases out" (Slip Out the Back's "It phases out"). These
	// used to stamp Flags["phased_out"], which nothing reads, so the
	// permanent never phased (tape r5 g402). PhaseOut is the real thing;
	// PhaseInAll brings it back at its controller's next untap step.
	// -----------------------------------------------------------------
	// "<subject> gets +N/+M and gains <keywords> and \"<ability>\" until
	// end of turn" (granted_abilities_eot.go).
	case grantAbilitiesKind:
		if !resolveGrantAbilities(gs, src, e) {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}
	// "It has '<ability>'" after a token maker (pronoun_quoted_grant.go).
	case pronounQuotedGrantKind:
		if !resolvePronounQuotedGrant(gs, src, e) {
			gs.LogEvent(Event{Kind: e.ModKind, Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"handled": false}})
		}
	case "phase_out_self":
		if src != nil && permanentOnBattlefield(gs, src) {
			PhaseOut(gs, src)
		}
	case "phase_out_typed":
		for _, p := range phaseOutReferents(gs, src, e.Args) {
			PhaseOut(gs, p)
		}

	// -----------------------------------------------------------------
	// Stun (CR §701.51). "it doesn't untap during its controller's
	// next untap step." Sets a flag; the untap-step handler skips
	// permanents with stun > 0 and decrements after.
	// -----------------------------------------------------------------
	case pronounCombatPreventKind:
		resolvePronounCombatPrevention(gs, src, e)
	case "pronoun_stun":
		// "It doesn't untap during its controller's next untap step": the
		// permanent the ability just targeted (pronoun_referent.go).
		if p := pronounReferent(gs, gameast.Filter{Base: "it"}); p != nil {
			if p.Flags == nil {
				p.Flags = map[string]int{}
			}
			p.Flags["stun"] = 1
			gs.LogEvent(Event{
				Kind:   "stun",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"target_card": p.Card.DisplayName(),
				},
			})
		}
	case "opp_cant_cast":
		// "Your opponents can't cast [noncreature] spells this turn"
		// (Silence, Permission Denied; cast_ban.go). Static wordings
		// without a duration are not one-shots and stay unhandled here.
		if !applyCastBanText(gs, src, "your opponents can't cast "+modArgString(e.Args, 0)) {
			resolveModificationGap(gs, src, e)
		}
	case "cant_cast_typed":
		// Ranger-Captain of Eos: the args drop the spell types; read the
		// ability's own sentence.
		if !castBanFromAbilityText(gs, src) {
			resolveModificationGap(gs, src, e)
		}
	case "stun_target_next_untap":
		targets := pickTargetFromModArgs(gs, src, e.Args)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				if t.Permanent.Flags == nil {
					t.Permanent.Flags = map[string]int{}
				}
				t.Permanent.Flags["stun"] = 1
				gs.LogEvent(Event{
					Kind:   "stun",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Details: map[string]interface{}{
						"target_card": t.Permanent.Card.DisplayName(),
					},
				})
			}
		}

	// -----------------------------------------------------------------
	// Goad (CR §701.38). "goad target creature" — the goaded creature
	// must attack and can't attack its goader. MVP: set flag so combat
	// AI knows to attack with it. Args carry the target filter hint.
	// -----------------------------------------------------------------
	case "goad":
		targets, scoped := goadScopedTargets(gs, src, e.Args)
		if !scoped {
			targets = goadAllTargets(gs, src, e.Args)
		}
		if targets == nil && !scoped {
			targets = pickTargetFromModArgs(gs, src, e.Args)
		}
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				// CR §701.15 — route through GoadCreature so the goad carries
				// the goader's seat (the "attack a player other than you"
				// restriction) AND the "until your next turn" expiry. A bare
				// Flags["goaded"]=1 left the goad permanent and goader-less,
				// breaking both clauses.
				GoadCreature(gs, controllerSeat(src), t.Permanent)
				gs.LogEvent(Event{
					Kind:   "goad",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Details: map[string]interface{}{
						"target_card": t.Permanent.Card.DisplayName(),
					},
				})
			}
		}

	// -----------------------------------------------------------------
	// Investigate (CR §701.16). "investigate" — create a Clue token.
	// Args carry the count (int or "var").
	// -----------------------------------------------------------------
	case "investigate":
		count := 1
		if len(e.Args) > 0 {
			if n, ok := asInt(e.Args[0]); ok && n > 0 {
				count = n
			}
		}
		seat := controllerSeat(src)
		if seat < 0 {
			seat = 0
		}
		for i := 0; i < count; i++ {
			CreateClueToken(gs, seat)
		}
		gs.LogEvent(Event{
			Kind:   "investigate",
			Seat:   seat,
			Source: sourceName(src),
			Amount: count,
		})

	// -----------------------------------------------------------------
	// Suspect (CR §701.60). Delegated to SuspectCreature
	// (keywords_suspect.go) so the designation is stamped via the
	// persistent Flags channel (kw:menace + suspected) rather than
	// the until-EOT GrantedAbilities slice — §701.62 the designation
	// persists across turns until investigated.
	//
	// The arg names WHICH creature is suspected (the old handler always
	// suspected src, so "suspect enchanted creature" no-op'd on the Aura
	// and suspect_it fell through to the parser-gap default):
	//   - "enchanted_creature" → the Aura's attached creature (src.AttachedTo)
	//   - "pronoun" / empty (suspect_it) → the source itself (self-suspect)
	// -----------------------------------------------------------------
	case "suspect", "suspect_it":
		if src != nil {
			target := src
			if modArgString(e.Args, 0) == "enchanted_creature" {
				target = src.AttachedTo // nil-safe: SuspectCreature no-ops on nil
			}
			SuspectCreature(gs, target)
		}

	// -----------------------------------------------------------------
	// suspect_typed — "suspect target creature" (Nelly Borca, …). The
	// suspected creature is a TARGET, not the source; the old _typed alias
	// re-dispatched to "suspect" and wrongly suspected the source. Auto-
	// pick an opponent's creature (the aggressive line every suspect-target
	// card wants: strip a blocker + set up goad). No-op if none.
	// -----------------------------------------------------------------
	case "suspect_typed":
		if src != nil {
			for _, t := range pickCreatureTargets(gs, src, true) {
				if t.Kind == TargetKindPermanent && t.Permanent != nil {
					SuspectCreature(gs, t.Permanent)
					break
				}
			}
		}

	// -----------------------------------------------------------------
	// Plot (CR §701.55). "it becomes plotted" — a card in exile gets
	// the "plotted" marker; it can be cast later without paying mana
	// cost. MVP: flag only.
	// -----------------------------------------------------------------
	case "plot":
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["plotted"] = 1
			gs.LogEvent(Event{
				Kind:   "plot",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
			})
		}

	// -----------------------------------------------------------------
	// No life gained — static replacement marker. "Opponents can't
	// gain life." Sets a game-wide flag checked by resolveGainLife's
	// replacement chain.
	// -----------------------------------------------------------------
	case "no_life_gained":
		gs.Flags["no_life_gained"] = 1
		gs.LogEvent(Event{
			Kind:   "no_life_gained",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	// -----------------------------------------------------------------
	// Suppress prevention — "Damage can't be prevented." Sets flag.
	// -----------------------------------------------------------------
	case "suppress_prevention":
		gs.Flags["suppress_prevention"] = 1
		gs.LogEvent(Event{
			Kind:   "suppress_prevention",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	// -----------------------------------------------------------------
	// Lose ability EOT — "this creature loses defender until end of
	// turn." Remove the named keyword from the creature's abilities.
	// -----------------------------------------------------------------
	case "lose_ability_eot":
		if src != nil && len(e.Args) > 0 {
			keyword, _ := e.Args[0].(string)
			if keyword != "" {
				if src.Flags == nil {
					src.Flags = map[string]int{}
				}
				src.Flags["lost_"+keyword] = 1
				gs.LogEvent(Event{
					Kind:   "lose_ability",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Details: map[string]interface{}{
						"ability":  keyword,
						"duration": "until_end_of_turn",
					},
				})
			}
		}

	// -----------------------------------------------------------------
	// Attack without defender EOT — "this creature can attack this
	// turn as though it didn't have defender." Flag it.
	// -----------------------------------------------------------------
	case "attack_without_defender_eot":
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["attack_without_defender"] = 1
			gs.LogEvent(Event{
				Kind:   "attack_without_defender",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
			})
		}

	// -----------------------------------------------------------------
	// Becomes prepared — MKM mechanic. Flag only.
	// -----------------------------------------------------------------
	case "becomes_prepared":
		if src != nil {
			src.Prepared = true
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["prepared"] = 1
			gs.LogEvent(Event{
				Kind:   "becomes_prepared",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
			})
		}

	// -----------------------------------------------------------------
	// Generic anthem — "creatures [you control | opponents | all] get
	// +X/+Y [until end of turn]" as a SPELL/triggered one-shot. Static
	// anthem abilities on permanents are handled by registerASTStaticEffects
	// (layers.go); this path covers the resolved-effect form. See
	// mod_kind_anthem.go.
	// -----------------------------------------------------------------
	case "draw_greatest_non_subtype_power":
		drawGreatestNonSubtypePower(gs, src, e)
	case "anthem":
		applyAnthemSpellEffect(gs, src, e.Args)

	// -----------------------------------------------------------------
	// Double target power EOT. MVP: apply a buff equal to the
	// creature's current power.
	// -----------------------------------------------------------------
	case "double_power_eot":
		targets := pickCreatureTargets(gs, src, true)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				pow := t.Permanent.Power()
				t.Permanent.Modifications = append(t.Permanent.Modifications, Modification{
					Power:     pow,
					Toughness: 0,
					Duration:  "until_end_of_turn",
					Timestamp: gs.NextTimestamp(),
				})
				gs.InvalidateCharacteristicsCache()
				gs.LogEvent(Event{
					Kind:   "double_power",
					Source: sourceName(src),
					Details: map[string]interface{}{
						"target_card": t.Permanent.Card.DisplayName(),
						"added_power": pow,
					},
				})
			}
		}

	// -----------------------------------------------------------------
	// Copy ability — "copy that ability." Rings of Brighthearth etc.
	// Phase 5+ territory for full resolution; log as structured event.
	// -----------------------------------------------------------------
	case "copy_ability":
		// CR §707 — "copy that ability." Rings of Brighthearth, Strionic
		// Resonator, etc. The ability stack isn't fully modeled in the
		// current engine, so log-only is acceptable. A future Phase 5+
		// will model triggered/activated ability objects on the stack.
		gs.LogEvent(Event{
			Kind:   "copy_ability",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	// -----------------------------------------------------------------
	// Copy per commander cast — commander-storm (Replication Technique,
	// etc.). Copy the spell N times where N = total commander cast count
	// for this seat. Uses CommanderCastCounts which tracks per-commander
	// cast history.
	// -----------------------------------------------------------------
	case "copy_per_commander_cast":
		seat := controllerSeat(src)
		copies := 0
		if seat >= 0 && seat < len(gs.Seats) {
			for _, n := range gs.Seats[seat].CommanderCastCounts {
				copies += n
			}
			for i := 0; i < copies; i++ {
				ResolveEffect(gs, src, &gameast.CopySpell{})
			}
		}
		gs.LogEvent(Event{
			Kind:   "copy_per_commander_cast",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: copies,
		})

	// -----------------------------------------------------------------
	// Fight each other — "those creatures fight each other." Delegate
	// to the Fight effect handler which performs mutual damage exchange
	// between two creatures (CR §701.14).
	// -----------------------------------------------------------------
	case "fight_each_other":
		ResolveEffect(gs, src, &gameast.Fight{})
		gs.LogEvent(Event{
			Kind:   "fight_each_other",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	// -----------------------------------------------------------------
	// Heist — "heist target opponent." Pick a random opponent, exile the
	// top card of their library face-down, and grant cast permission to
	// the controller. CR §701.XX (heist keyword action).
	// -----------------------------------------------------------------
	case "heist":
		seat := controllerSeat(src)
		heisted := false
		if seat >= 0 && seat < len(gs.Seats) {
			opps := gs.LivingOpponents(seat)
			if len(opps) > 0 {
				oppIdx := 0
				if gs.Rng != nil && len(opps) > 1 {
					oppIdx = gs.Rng.Intn(len(opps))
				}
				opp := opps[oppIdx]
				oppSeat := gs.Seats[opp]
				if len(oppSeat.Library) > 0 {
					card := oppSeat.Library[0]
					MoveCard(gs, card, opp, "library", "exile", "heist")
					// Grant the controller permission to cast it for free.
					// Heist oracle text: "Until end of turn, you may play
					// that card." Bind the grant to EOT so
					// ExpireZoneCastGrants reclaims it during cleanup.
					perm := NewFreeCastFromExilePermission(seat, sourceName(src))
					perm.Duration = "until_end_of_turn"
					perm.GrantTurn = gs.Turn
					// r60 ZoneCastGrantExpiry fix: stamp SourceTimestamp
					// so ExpireSourceGrants can reap on source-LTB before
					// EOT. Mirrors the structured impulse_play arms at
					// lines 1571 + 4857. Without this the grant has
					// SourceTimestamp=0 and ExpireSourceGrants short-
					// circuits, leaving the only cleanup path as EOT —
					// which is skipped on mandatory-loop draw, mid-combat
					// game-end, and the SBA-cap path.
					if src != nil {
						perm.SourceTimestamp = src.Timestamp
					}
					RegisterZoneCastGrant(gs, card, perm)
					heisted = true
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "heist",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"heisted": heisted,
			},
		})

	// -----------------------------------------------------------------
	// Put card into hand — "put that card into your hand" / "put it
	// into your hand." These are pronoun-based zone changes typically
	// following a reveal or look-at. MVP: log structured event.
	// -----------------------------------------------------------------
	case "put_card_into_hand":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			exile := gs.Seats[seat].Exile
			if len(exile) > 0 {
				// Move last exiled card to hand (pronoun-based "put it
				// into your hand" typically refers to the most recently
				// exiled/revealed card).
				card := exile[len(exile)-1]
				MoveCard(gs, card, seat, "exile", "hand", "put_card_into_hand")
			} else {
				// No exile context — draw a card as fallback.
				gs.drawOne(seat)
			}
		}
		gs.LogEvent(Event{
			Kind:   "put_card_into_hand",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"referent": modArgString(e.Args, 0),
			},
		})

	// -----------------------------------------------------------------
	// Put onto battlefield — "put it onto the battlefield."
	// -----------------------------------------------------------------
	case "put_onto_battlefield":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			s := gs.Seats[seat]
			var card *Card
			fromZone := ""
			// Prefer exile (pronoun "put it onto the battlefield" after
			// exile), then hand, then top of library.
			if len(s.Exile) > 0 {
				card = s.Exile[len(s.Exile)-1]
				fromZone = "exile"
			} else if len(s.Hand) > 0 {
				card = s.Hand[len(s.Hand)-1]
				fromZone = "hand"
			} else if len(s.Library) > 0 {
				card = s.Library[0]
				fromZone = "library"
			}
			if card != nil {
				removeCardFromZone(gs, seat, card, fromZone)
				EnsureBattlefieldFrontFace(card)
				// CR 304.4 / 307.1: instants/sorceries can't enter the
				// battlefield. Restore to source zone and skip the
				// Permanent construction.
				if !CardCanEnterBattlefield(card) {
					gs.moveToZone(seat, card, fromZone)
				} else {
					p := &Permanent{
						Card:          card,
						Owner:         card.Owner,
						Controller:    seat,
						Tapped:        false,
						SummoningSick: true,
						Timestamp:     gs.NextTimestamp(),
						Counters:      map[string]int{},
						Flags:         map[string]int{},
					}
					s.Battlefield = append(s.Battlefield, p)
					RegisterReplacementsForPermanent(gs, p)
					FirePermanentETBTriggers(gs, p)
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "put_onto_battlefield",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"referent": modArgString(e.Args, 0),
			},
		})

	// -----------------------------------------------------------------
	// Attach aura to target creature — Aura-snap effect.
	// -----------------------------------------------------------------
	case "attach_aura_target_creature":
		// CR §303.4 — attach an Aura to a target creature. The source
		// permanent (the Aura) sets its AttachedTo pointer to the target
		// creature. Pick a friendly creature as the target (GreedyHat
		// policy: buff our own creatures).
		auraTargetName := ""
		if src != nil {
			targets := pickCreatureTargets(gs, src, false) // prefer our own creatures
			if len(targets) == 0 {
				targets = pickCreatureTargets(gs, src, true) // fall back to opponent
			}
			for _, t := range targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src {
					src.AttachedTo = t.Permanent
					if t.Permanent.Card != nil {
						auraTargetName = t.Permanent.Card.DisplayName()
					}
					break
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "attach_aura",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"attached_to": auraTargetName,
			},
		})

	// -----------------------------------------------------------------
	// Coin flips — MVP: simulate the flip as a random boolean.
	// -----------------------------------------------------------------
	case "flip_coin_until_lose":
		wins := 0
		if gs.Rng != nil {
			for gs.Rng.Intn(2) == 1 {
				wins++
				if wins > 100 { // safety cap
					break
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "flip_coin",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: wins,
			Details: map[string]interface{}{
				"mode": "until_lose",
			},
		})

	case "may_flip_coin":
		result := 0
		if gs.Rng != nil {
			result = gs.Rng.Intn(2) // 0 or 1
		}
		gs.LogEvent(Event{
			Kind:   "flip_coin",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: result,
			Details: map[string]interface{}{
				"mode": "single",
			},
		})

	// -----------------------------------------------------------------
	// Pay any amount of life — "pay any amount of life." Simulation
	// heuristic: pay half (aggressive posture maximizes the effect while
	// keeping the player in the game). A Phase 10 policy agent will
	// choose optimally.
	// -----------------------------------------------------------------
	case "pay_any_amount_life":
		// The player chooses how much (amount_choice.go); a following
		// "that many" reads it.
		payAnyAmountOfLife(gs, src)

	// -----------------------------------------------------------------
	// May play exiled card free / may cast copy free — permission
	// markers for future-cast effects.
	// -----------------------------------------------------------------
	case "may_play_exiled_free":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			exile := gs.Seats[seat].Exile
			if len(exile) > 0 {
				top := exile[len(exile)-1]
				// Oracle wording matched by this modification kind is the
				// "this turn" / "until end of turn" family (the
				// "as long as it remains exiled" wording flows through
				// resolveResidualByText's separate branch). Bind the
				// grant to EOT so ExpireZoneCastGrants reclaims it.
				perm := NewFreeCastFromExilePermission(seat, sourceName(src))
				perm.Duration = "until_end_of_turn"
				perm.GrantTurn = gs.Turn
				// r60 ZoneCastGrantExpiry fix: stamp SourceTimestamp
				// so ExpireSourceGrants can reap on source-LTB before
				// EOT. Sister fix to the heist arm above.
				if src != nil {
					perm.SourceTimestamp = src.Timestamp
				}
				RegisterZoneCastGrant(gs, top, perm)
			}
		}
		gs.LogEvent(Event{
			Kind:   "permission_granted",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"permission": "play_exiled_free",
			},
		})

	case "may_cast_copy_free":
		ResolveEffect(gs, src, &gameast.CopySpell{})
		gs.LogEvent(Event{
			Kind:   "permission_granted",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"permission": "cast_copy_free",
			},
		})

	// -----------------------------------------------------------------
	// Discard two unless typed — "discard two cards unless you discard
	// an artifact card." MVP: discard 1 (optimistic — you had the
	// typed card).
	// -----------------------------------------------------------------
	case "discard_two_unless_typed":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			discardN(gs, seat, 1, "")
		}
		gs.LogEvent(Event{
			Kind:   "discard",
			Seat:   seat,
			Source: sourceName(src),
			Amount: 1,
			Details: map[string]interface{}{
				"mode":      "unless_typed",
				"card_type": modArgString(e.Args, 0),
			},
		})

	// -----------------------------------------------------------------
	// Heroic riders — "whenever a spell targets this creature, put
	// a +1/+1 counter on it." These fire as triggered-ability effects.
	// Apply the counter directly.
	// -----------------------------------------------------------------
	case "heroic_rider_p1p1_pronoun", "heroic_rider_p1p1_self":
		if src != nil {
			src.AddCounter("+1/+1", 1)
			gs.InvalidateCharacteristicsCache()
			gs.LogEvent(Event{
				Kind:   "counter_mod",
				Source: sourceName(src),
				Amount: 1,
				Details: map[string]interface{}{
					"target_card":  sourceName(src),
					"op":           "put",
					"counter_kind": "+1/+1",
					"trigger":      "heroic",
				},
			})
		}

	case "heroic_rider_two_p1p1_self":
		if src != nil {
			src.AddCounter("+1/+1", 2)
			gs.InvalidateCharacteristicsCache()
			gs.LogEvent(Event{
				Kind:   "counter_mod",
				Source: sourceName(src),
				Amount: 2,
				Details: map[string]interface{}{
					"target_card":  sourceName(src),
					"op":           "put",
					"counter_kind": "+1/+1",
					"trigger":      "heroic",
				},
			})
		}

	// -----------------------------------------------------------------
	// Heroic anthem EOT — "creatures you control get +N/+N until end
	// of turn." Args = (power, toughness).
	// -----------------------------------------------------------------
	case "heroic_rider_anthem_eot":
		pow, tough := 1, 0
		if len(e.Args) >= 2 {
			if p, ok := asInt(e.Args[0]); ok {
				pow = p
			}
			if t, ok := asInt(e.Args[1]); ok {
				tough = t
			}
		}
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			ts := gs.NextTimestamp()
			applied := false
			for _, p := range gs.Seats[seat].Battlefield {
				if p.IsCreature() {
					p.Modifications = append(p.Modifications, Modification{
						Power:     pow,
						Toughness: tough,
						Duration:  "until_end_of_turn",
						Timestamp: ts,
					})
					applied = true
				}
			}
			if applied {
				gs.InvalidateCharacteristicsCache()
			}
		}
		gs.LogEvent(Event{
			Kind:   "buff",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"power":     pow,
				"toughness": tough,
				"scope":     "your_creatures",
				"duration":  "until_end_of_turn",
				"trigger":   "heroic",
			},
		})

	// -----------------------------------------------------------------
	// Counter that spell unless pay — "counter that spell or ability
	// unless its controller pays {N}" (Frost Titan, Diffusion Sliver).
	// That spell's controller decides (unless_pay_offer.go).
	// -----------------------------------------------------------------
	case "counter_that_spell_unless_pay":
		top := resolvingTriggerEventSpell(gs)
		if top == nil && len(gs.Stack) > 0 {
			top = gs.Stack[len(gs.Stack)-1]
		}
		if top == nil || top.Countered {
			gs.LogEvent(Event{
				Kind:   "counter_spell_fizzle",
				Source: sourceName(src),
			})
			break
		}
		cost := modArgInt(e.Args, 0)
		if OfferUnlessPayment(gs, top.Controller, UnlessPayOffer{
			Source:     sourceName(src),
			SourceSeat: controllerSeat(src),
			Amount:     cost,
			Stake:      StakeCounterSpell,
			Spell:      top,
		}) {
			gs.LogEvent(Event{
				Kind:   "counter_spell_paid",
				Seat:   top.Controller,
				Source: sourceName(src),
				Details: map[string]interface{}{
					"paid_amount": cost,
					"target_card": stackItemName(top),
				},
			})
			break
		}
		top.Countered = true
		gs.LogEvent(Event{
			Kind:   "counter_spell",
			Source: sourceName(src),
			Target: top.Controller,
			Details: map[string]interface{}{
				"target_id": top.ID,
				"mode":      "unless_pay",
				"cost":      cost,
			},
		})

	// -----------------------------------------------------------------
	// Draw unless pay — "you may draw a card unless that player pays
	// {N}" (Rhystic Study, Mystic Remora). That player decides
	// (unless_pay_offer.go); with no event player recorded, the draw
	// happens.
	// -----------------------------------------------------------------
	case "draw_unless_pay":
		seat := controllerSeat(src)
		cost := modArgInt(e.Args, 0)
		if payer, ok := thatPlayerEventSeat(gs); ok && payer != seat {
			if OfferUnlessPayment(gs, payer, UnlessPayOffer{
				Source:     sourceName(src),
				SourceSeat: seat,
				Amount:     cost,
				Stake:      StakeOpponentDraws,
			}) {
				break
			}
		}
		if seat >= 0 {
			if _, ok := gs.drawOne(seat); ok {
				gs.LogEvent(Event{
					Kind:   "draw",
					Seat:   seat,
					Target: seat,
					Source: sourceName(src),
					Amount: 1,
					Details: map[string]interface{}{
						"mode": "unless_pay",
						"cost": cost,
					},
				})
			}
		}

	// -----------------------------------------------------------------
	// Land becomes creature with haste — "that land becomes a N/N
	// Elemental creature with haste that's still a land."
	// Args = (power, toughness, creature_type).
	// -----------------------------------------------------------------
	case "land_becomes_creature_haste":
		pow, tough := 0, 0
		creatureType := "elemental"
		if len(e.Args) >= 2 {
			if p, ok := asInt(e.Args[0]); ok {
				pow = p
			}
			if t, ok := asInt(e.Args[1]); ok {
				tough = t
			}
		}
		if len(e.Args) >= 3 {
			if ct, ok := e.Args[2].(string); ok {
				creatureType = ct
			}
		}
		// Apply as a modification on the source (the land).
		if src != nil {
			src.Modifications = append(src.Modifications, Modification{
				Power:     pow - src.Card.BasePower,
				Toughness: tough - src.Card.BaseToughness,
				Duration:  "until_end_of_turn",
				Timestamp: gs.NextTimestamp(),
			})
			gs.InvalidateCharacteristicsCache()
			src.GrantedAbilities = append(src.GrantedAbilities, "haste")
			// Add creature type if not already present.
			hasCreature := false
			for _, tp := range src.Card.Types {
				if tp == "creature" {
					hasCreature = true
					break
				}
			}
			if !hasCreature {
				src.Card.Types = append(src.Card.Types, "creature", creatureType)
			}
		}
		gs.LogEvent(Event{
			Kind:   "land_becomes_creature",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"power":         pow,
				"toughness":     tough,
				"creature_type": creatureType,
			},
		})

	// -----------------------------------------------------------------
	// Choose color — "choose color." A declarative action for color-
	// matters effects. MVP: choose a random color.
	// -----------------------------------------------------------------
	case "choose_color":
		colors := []string{"white", "blue", "black", "red", "green"}
		chosen := colors[0]
		if gs.Rng != nil {
			chosen = colors[gs.Rng.Intn(len(colors))]
		}
		gs.LogEvent(Event{
			Kind:   "choose_color",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"color": chosen,
			},
		})

	// -----------------------------------------------------------------
	// Split one hand one graveyard — "put one into your hand and the
	// other into your graveyard." Pronoun-based; log structured.
	// -----------------------------------------------------------------
	case "split_one_hand_one_gy":
		// "Put one into your hand and the other into your graveyard."
		// Approximate: draw one card (to hand), mill one card (to graveyard).
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			gs.drawOne(seat)
			gs.millOne(seat)
		}
		gs.LogEvent(Event{
			Kind:   "split_cards",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"destinations": []string{"hand", "graveyard"},
			},
		})

	// -----------------------------------------------------------------
	// Any opponent may sacrifice a creature — Savra-style.
	// -----------------------------------------------------------------
	case "any_opp_may_sac_creature":
		// CR §701.21a — "Each opponent may sacrifice a creature." Optional
		// effect for opponents. Simulation heuristic: opponents decline to
		// sacrifice (conservative — opponents wouldn't voluntarily give up
		// resources unless specifically advantageous). No state mutation.
		gs.LogEvent(Event{
			Kind:   "may_sacrifice",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"who":      "any_opponent",
				"target":   "creature",
				"decision": "declined",
			},
		})

	// -----------------------------------------------------------------
	// Long-tail kinds from aa_unknown_hunt.py — log as structured
	// events with the kind label preserved.
	// -----------------------------------------------------------------
	case "regenerate":
		if src != nil {
			GrantRegenerationShield(gs, src)
		}

	// regenerate_typed — "{cost}: Regenerate <filter>" (CR §701.19a).
	// 172/200 corpus uses are base="self" ("Regenerate this creature");
	// the rest are "regenerate target creature" / "regenerate each …".
	// Grant a regeneration shield (consumed by DestroyPermanent / the SBA
	// lethal-damage path) to each subject. `regenerate_target_typed` is the
	// same effect with an explicit target filter (the lone "regenerate
	// target creature" instant/sorcery in the corpus); route it identically
	// — regenerateTypedSubjects already resolves the target-shaped filter.
	case "regenerate_typed", "regenerate_target_typed":
		for _, sub := range regenerateTypedSubjects(gs, src, e) {
			GrantRegenerationShield(gs, sub)
		}

	case "proliferate":
		// CR §701.23 — "Choose any number of permanents and/or players
		// that have a counter, then give each another counter of a kind
		// already there." Counter DB Phase 4: GreedyHat target builder
		// + canonical Proliferate primitive. Wires every AST-detected
		// proliferate effect (Inexorable Tide, Contagion Engine /
		// Clasp, Throne of Geth, Steady Progress, Karn's Bastion,
		// Tezzeret Cruel Machinist emblem, Tekuthal Inquiry Dominus,
		// Vraska Betrayal's Sting -3, Tamiyo Compleated Sage -3,
		// Plague Myr ETB, etc.) through the §122 registry and the
		// InstanceID lineage path. Energy is excluded per §106.11.
		seat := controllerSeat(src)
		_, _ = Proliferate(gs, seat, BuildGreedyProliferateTargets(gs, seat))

	case "populate":
		// CR §701.36 — "Create a token that's a copy of a creature
		// token you control."
		// Find a creature token we control, then create a copy.
		seat := controllerSeat(src)
		populated := false
		if seat >= 0 && seat < len(gs.Seats) {
			var bestToken *Permanent
			bestPower := -1
			for _, p := range gs.Seats[seat].Battlefield {
				if p == nil || !p.IsToken() || !p.IsCreature() {
					continue
				}
				// GreedyHat: copy the strongest creature token.
				pow := p.Power()
				if pow > bestPower {
					bestPower = pow
					bestToken = p
				}
			}
			if bestToken != nil && bestToken.Card != nil {
				// Create a copy of the chosen creature token. Route through
				// CreateDoubledTokens so the §616 would_create_token chain
				// fires — Doubling Season / Parallel Lives / Anointed
				// Procession double the populated copy (the prior path built
				// one permanent inline, bypassing every token doubler). Each
				// copy is minted via MintTokenAsCopyOf (fresh TK-provenance ID;
				// faithful full-characteristic copy of the token's copiable
				// values — counters / auras / modifications are NOT copied).
				created := CreateDoubledTokens(gs, seat, 1, src, func() *Permanent {
					tokenCard := MintTokenAsCopyOf(gs, bestToken.Card, seat, currentMintEnablerID(gs))
					if tokenCard == nil {
						tokenCard = bestToken.Card.DeepCopy()
						tokenCard.Owner = seat
					}
					newPerm := &Permanent{
						Card:          tokenCard,
						Controller:    seat,
						Owner:         seat,
						Tapped:        false,
						SummoningSick: true,
						Timestamp:     gs.NextTimestamp(),
						Counters:      map[string]int{},
						Flags:         map[string]int{},
					}
					gs.Seats[seat].Battlefield = append(gs.Seats[seat].Battlefield, newPerm)
					RegisterReplacementsForPermanent(gs, newPerm)
					FirePermanentETBTriggers(gs, newPerm)
					return newPerm
				})
				gs.PendingTokenMintChain = nil // consumed; don't leak to the next mint
				if len(created) > 0 {
					populated = true
					gs.LogEvent(Event{
						Kind:   "create_token",
						Seat:   seat,
						Source: sourceName(src),
						Amount: len(created),
						Details: map[string]interface{}{
							"token":     bestToken.Card.Name,
							"power":     bestToken.Card.BasePower,
							"toughness": bestToken.Card.BaseToughness,
							"count":     len(created),
							"reason":    "populate",
							"rule":      "701.7",
						},
					})
					// token_created trigger ("whenever you create a token" /
					// token-matters), re-entrancy guarded like CreateCreatureToken.
					if gs.Flags == nil || gs.Flags["in_token_trigger"] == 0 {
						if gs.Flags == nil {
							gs.Flags = map[string]int{}
						}
						gs.Flags["in_token_trigger"] = 1
						FireCardTrigger(gs, "token_created", map[string]interface{}{
							"controller_seat": seat,
							"count":           len(created),
							"types":           bestToken.Card.Types,
							"source":          sourceName(src),
						})
						gs.Flags["in_token_trigger"] = 0
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "populate",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"created_copy": populated,
				"rule":         "701.36",
			},
		})

	case "amass":
		// CR §701.44 — "Amass N" (with optional creature type). If you
		// control an Army creature, put N +1/+1 counters on it. Otherwise,
		// create a 0/0 black Zombie Army creature token, then put N +1/+1
		// counters on it.
		amassN := 1
		amassType := "zombie"
		if len(e.Args) > 0 {
			if n, ok := asInt(e.Args[0]); ok && n > 0 {
				amassN = n
			}
		}
		if len(e.Args) > 1 {
			if t, ok := e.Args[1].(string); ok && t != "" {
				amassType = strings.ToLower(t)
			}
		}
		// CR §701.43 — canonical Amass primitive: black 0/0 [subtype] Army
		// token if none, grow the same Army, counters through the +1/+1
		// doubler chain.
		Amass(gs, controllerSeat(src), amassN, amassType)
		gs.LogEvent(Event{
			Kind:   "amass",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: amassN,
			Details: map[string]interface{}{
				"creature_type": amassType,
				"rule":          "701.47",
			},
		})

	case "transform_self":
		// CR §712 — transform the source permanent. Delegate to
		// TransformPermanent for DFC cards; toggle flag for non-DFC.
		if src != nil {
			if transformNamesAnotherObject(resolvingAbilityRaw(gs)) {
				gs.LogEvent(Event{Kind: "transform_skipped", Seat: controllerSeat(src), Source: sourceName(src),
					Details: map[string]interface{}{"reason": "transforms_another_object"}})
			} else if src.FrontFaceAST != nil && src.BackFaceAST != nil {
				TransformPermanent(gs, src, "transform_self")
			} else {
				if src.Flags == nil {
					src.Flags = map[string]int{}
				}
				if src.Flags["transformed"] != 0 {
					src.Flags["transformed"] = 0
				} else {
					src.Flags["transformed"] = 1
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "transform",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "ring_tempts":
		// CR §701.52 — "The Ring tempts you." Route through the canonical
		// TheRingTemptsYou primitive: it advances the cumulative ring level
		// (read by Frodo/Smeagol/Sauron via GetRingLevel), (re-)designates a
		// Ring-bearer, and fires the ring_tempt trigger. The prior body only
		// bumped a dead `ring_temptation` counter (no readers), so an
		// AST-routed "the Ring tempts you" did nothing observable.
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			TheRingTemptsYou(gs, seat) // logs "ring_tempts" + fires ring_tempt
		}

	case "venture_dungeon":
		// CR §701.46 — "venture into the dungeon." Track dungeon progress
		// via a per-seat flag. Each venture increments the dungeon level.
		// Dungeon rooms have effects at each level; MVP: grant a small
		// bonus at each level (scry/draw/life gain as approximation).
		vdSeat := controllerSeat(src)
		if vdSeat >= 0 && vdSeat < len(gs.Seats) {
			s := gs.Seats[vdSeat]
			if s.Flags == nil {
				s.Flags = make(map[string]int)
			}
			s.Flags["dungeon_level"]++
			level := s.Flags["dungeon_level"]
			// Apply a level-based bonus as an approximation of dungeon rooms.
			switch {
			case level <= 1:
				// Room 1: scry-like effect — no visible mutation, just log.
			case level == 2:
				// Room 2: draw a card.
				gs.drawOne(vdSeat)
			case level == 3:
				// Room 3: gain 3 life.
				GainLife(gs, vdSeat, 3, sourceName(src))
			default:
				// Deeper rooms: draw a card (completed dungeon bonus).
				gs.drawOne(vdSeat)
			}
		}
		gs.LogEvent(Event{
			Kind:   "venture_dungeon",
			Seat:   vdSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"dungeon_level": func() int {
					if vdSeat >= 0 && vdSeat < len(gs.Seats) && gs.Seats[vdSeat].Flags != nil {
						return gs.Seats[vdSeat].Flags["dungeon_level"]
					}
					return 0
				}(),
				"rule": "701.49",
			},
		})

	case "take_initiative":
		// CR §722 — "You take the initiative." Clear initiative from all
		// other players, then grant it to the controller.
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			for i, s := range gs.Seats {
				if s == nil {
					continue
				}
				if s.Flags == nil {
					s.Flags = map[string]int{}
				}
				if i == seat {
					s.Flags["has_initiative"] = 1
				} else {
					delete(s.Flags, "has_initiative")
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "take_initiative",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "roll_d20":
		result := 1
		if gs.Rng != nil {
			result = gs.Rng.Intn(20) + 1
		}
		// Determine tier based on result: 1-9 low, 10-19 mid, 20 high.
		tier := "low"
		if result >= 10 && result <= 19 {
			tier = "mid"
		} else if result >= 20 {
			tier = "high"
		}
		// Apply tier-based bonus to controller.
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			switch tier {
			case "mid":
				// Mid tier: draw a card as a moderate bonus.
				gs.drawOne(seat)
			case "high":
				// High tier (nat 20): draw two cards as a strong bonus.
				gs.drawOne(seat)
				gs.drawOne(seat)
			}
		}
		gs.LogEvent(Event{
			Kind:   "roll_d20",
			Seat:   seat,
			Source: sourceName(src),
			Amount: result,
			Details: map[string]interface{}{
				"tier": tier,
			},
		})

		// Dispatch per-card trigger so cards like Mr. House, President
		// and CEO and Vrondiss, Rage of Ancients can react to dice rolls.
		FireCardTrigger(gs, "roll_dice", map[string]interface{}{
			"seat":   seat,
			"result": result,
			"sides":  20,
		})

	case "seek":
		// CR §701.42 — "Seek a card with [quality]": look at cards in library
		// matching criteria, pick one at random, put into hand. Library is NOT
		// shuffled afterwards (that's the key difference from tutor).
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			lib := gs.Seats[seat].Library
			if len(lib) > 0 {
				idx := 0
				if gs.Rng != nil {
					idx = gs.Rng.Intn(len(lib))
				}
				card := lib[idx]
				MoveCard(gs, card, seat, "library", "hand", "seek")
			}
		}
		gs.LogEvent(Event{
			Kind:   "seek",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "exile_top_library":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			// millOne moves to graveyard; for exile_top we'd want exile.
			// Phase 5+ will do proper exile. For now the mill-one approximation
			// is acceptable: it removes a card from the top of library.
			gs.millOne(seat)
		}
		gs.LogEvent(Event{
			Kind:   "exile_top_library",
			Seat:   seat,
			Source: sourceName(src),
		})

	// -----------------------------------------------------------------
	// Explore (CR §701.40). "this creature explores" / "it explores."
	// Calls PerformExplore from keywords_misc.go. The exploring
	// creature is the source permanent. If no source is available,
	// no-op (the explore keyword requires a creature on the
	// battlefield to function).
	// -----------------------------------------------------------------
	case "explore":
		if src != nil && src.IsCreature() {
			PerformExplore(gs, src)
		} else {
			gs.LogEvent(Event{
				Kind:   "explore_no_creature",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
			})
		}

	case "ability_word":
		// Ability words with conditional effects (fateful hour, morbid,
		// threshold, etc.). The condition is checked and the secondary
		// effect is executed if met.
		if len(e.Args) >= 3 {
			wordName, _ := e.Args[0].(string)
			controller := controllerSeat(src)
			if controller < 0 || controller >= len(gs.Seats) {
				break
			}
			conditionMet := false
			switch wordName {
			case "fateful hour":
				conditionMet = gs.Seats[controller].Life <= 5
			case "morbid":
				conditionMet = gs.TurnDeaths > 0
			case "threshold":
				conditionMet = len(gs.Seats[controller].Graveyard) >= 7
			default:
				conditionMet = true
			}
			if conditionMet {
				// Parse the effect text for tap-all-attackers pattern.
				rawEffect, _ := e.Args[2].(string)
				if rawEffect != "" && containsIgnoreCase(rawEffect, "tap all attacking creatures") {
					for _, seat := range gs.Seats {
						if seat == nil {
							continue
						}
						for _, p := range seat.Battlefield {
							if p == nil || !p.IsCreature() {
								continue
							}
							if p.Flags != nil && p.Flags["attacking"] > 0 {
								p.Tapped = true
								p.DoesNotUntap = true
							}
						}
					}
				}
				gs.LogEvent(Event{
					Kind:   "ability_word_triggered",
					Seat:   controller,
					Source: sourceName(src),
					Details: map[string]interface{}{
						"word":      wordName,
						"condition": conditionMet,
					},
				})
			}
		}

	case "no_untap":
		// "Those creatures don't untap during their controller's next
		// untap step." Sets DoesNotUntap on targeted/affected creatures.
		// Typically chained after a tap effect (Clinging Mists, Frost
		// Breath, etc.). Target the creatures that were just tapped.
		controller := controllerSeat(src)
		for _, seat := range gs.Seats {
			if seat == nil {
				continue
			}
			for _, p := range seat.Battlefield {
				if p == nil || !p.IsCreature() {
					continue
				}
				// Apply to tapped opponent creatures (the ones just tapped
				// by the preceding effect in the spell's resolution).
				if p.Tapped && p.Controller != controller {
					p.DoesNotUntap = true
					gs.LogEvent(Event{
						Kind:   "no_untap_applied",
						Seat:   p.Controller,
						Source: sourceName(src),
						Details: map[string]interface{}{
							"target": p.Card.DisplayName(),
						},
					})
				}
			}
		}

	case "gain_energy":
		seat := controllerSeat(src)
		n := 1
		if len(e.Args) > 0 {
			if v, ok := e.Args[0].(float64); ok {
				n = int(v)
			} else if v, ok := e.Args[0].(int); ok {
				n = v
			}
		}
		if seat >= 0 && seat < len(gs.Seats) {
			if gs.Seats[seat].Flags == nil {
				gs.Seats[seat].Flags = make(map[string]int)
			}
			gs.Seats[seat].Flags["energy_counters"] += n
		}
		gs.LogEvent(Event{
			Kind:   "gain_energy",
			Seat:   seat,
			Source: sourceName(src),
			Amount: n,
		})

	case "become_monarch":
		BecomeMonarch(gs, controllerSeat(src))

	// -----------------------------------------------------------------
	// become_monarch_typed (r63 scaffold-kind coverage, hex-dev-3) — the
	// typed-template variant of become_monarch emitted for "you become
	// the monarch" ETB/cast clauses (Custodi Lich, Palace Jailer, the
	// Court enchantments, …). Same effect as become_monarch: the source's
	// controller becomes the monarch (CR §720). 37 cards were inert.
	case "become_monarch_typed":
		BecomeMonarch(gs, controllerSeat(src))

	// -----------------------------------------------------------------
	// self_damage (r63 scaffold-kind coverage, hex-dev-3) — "this <source>
	// deals N damage to you" riders, dominantly the painlands (Shivan
	// Reef, Ancient Tomb, Grand Coliseum, …). Args[0] is the amount. The
	// damage is dealt to the source's controller ("you"). 30 cards were
	// inert (the painland downside was being skipped).
	case "self_damage":
		amt := 1
		if len(e.Args) > 0 {
			if n, ok := asInt(e.Args[0]); ok {
				amt = n
			}
		}
		if amt > 0 {
			DealDamage(gs, controllerSeat(src), amt, sourceName(src))
		}

	// temp_control (r63 scaffold-kind, hex-dev-3) — the Threaten /
	// Act of Treason template ("gain control of target creature until end
	// of turn, untap it, it gains haste"). Logic in temp_control_mod_r63.go.
	case "temp_control":
		resolveTempControlMod(gs, src)

	// "Tempting offer — <base>" (astload placeholder_sentences.go): the
	// base for the caster, each accepting opponent, and the caster again
	// per accepting opponent (keywords_tempting_offer.go). Each opponent
	// decides by DefaultTemptingOfferAccept (tempting_offer_accept.go).
	// Friend-or-foe "each foe" choices (each_opponent_choices.go).
	case "each_opponent_taps_all_but_one":
		resolveEachOpponentTapsAllButOne(gs, src)
	case "each_opponent_returns_own_creature":
		resolveEachOpponentReturnsOwnCreature(gs, src)

	case "tempting_offer":
		if base, ok := modArgEffect(e.Args, 0); ok {
			ResolveTemptingOffer(gs, controllerSeat(src), base, DefaultTemptingOfferAccept(gs, base))
		}

	case "connives":
		n := 1
		if len(e.Args) > 0 {
			if v, ok := e.Args[0].(float64); ok {
				n = int(v)
			} else if v, ok := e.Args[0].(int); ok {
				n = v
			}
		}
		if src != nil {
			Connive(gs, src, n)
		}

	case "explores":
		if src != nil && src.IsCreature() {
			PerformExplore(gs, src)
		}

	case "incubate":
		seat := controllerSeat(src)
		n := 2
		if len(e.Args) > 0 {
			if v, ok := e.Args[0].(float64); ok {
				n = int(v)
			} else if v, ok := e.Args[0].(int); ok {
				n = v
			}
		}
		tokenEff := &gameast.CreateToken{
			Count: *gameast.NumInt(1),
			Types: []string{"incubator", "artifact"},
		}
		ResolveEffect(gs, src, tokenEff)
		if seat >= 0 && seat < len(gs.Seats) && len(gs.Seats[seat].Battlefield) > 0 {
			last := gs.Seats[seat].Battlefield[len(gs.Seats[seat].Battlefield)-1]
			if last != nil && last.IsToken() {
				PutCountersTriggered(gs, last, "+1/+1", n, src)
			}
		}
		gs.LogEvent(Event{
			Kind:   "incubate",
			Seat:   seat,
			Source: sourceName(src),
			Amount: n,
		})

	case "pay_life":
		seat := controllerSeat(src)
		n := 1
		if len(e.Args) > 0 {
			if v, ok := e.Args[0].(float64); ok {
				n = int(v)
			} else if v, ok := e.Args[0].(int); ok {
				n = v
			}
		}
		if seat >= 0 && seat < len(gs.Seats) {
			LoseLife(gs, seat, n, sourceName(src))
			gs.Seats[seat].Turn.LifePaid += n
		}

	case "flip_coin":
		result := 0 // 0 = heads (win), 1 = tails (lose)
		if gs.Rng != nil {
			result = gs.Rng.Intn(2)
		}
		seat := controllerSeat(src)
		won := result == 0
		if won && seat >= 0 && seat < len(gs.Seats) {
			// On heads (win), apply bonus from args if available.
			// Default bonus: draw a card.
			bonusApplied := false
			if len(e.Args) > 0 {
				for _, arg := range e.Args {
					if eff, ok := arg.(gameast.Effect); ok {
						ResolveEffect(gs, src, eff)
						bonusApplied = true
					}
				}
			}
			if !bonusApplied {
				gs.drawOne(seat)
			}
		}
		gs.LogEvent(Event{
			Kind:   "flip_coin",
			Seat:   seat,
			Source: sourceName(src),
			Amount: result,
			Details: map[string]interface{}{
				"won": won,
			},
		})

	case "draw_discard_effect":
		// CR loot: "draw a card, then discard a card." The discard comes
		// from HAND — NOT a mill of the library top. The old gs.millOne
		// here removed the library's top card instead of discarding from
		// hand, which is the wrong zone and the wrong card-economy (hand
		// grew by 1 net instead of staying flat). Affects the 25 corpus
		// cards carrying this modkind (Steamcore Scholar, Insidious Fungus,
		// Chakra Meditation, …).
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			gs.drawOne(seat)
			discardN(gs, seat, 1, "")
		}

	case "add_mana_effect":
		// Filter lands and other shapes whose colored-mana output is
		// recoverable from the args text resolve via the structured
		// handler; symbol-free / variable-quantity text falls back to
		// the conservative one-generic add below.
		if !resolveAddManaEffect(gs, src, e) {
			// Through the AddMana chokepoint (it logs add_mana): a raw
			// ManaPool++ bypassed the typed pool and the legality
			// validator's mana-added-in-window accounting, so the next
			// cost check read the extra mana as an under-payment.
			if seat := controllerSeat(src); seat >= 0 && seat < len(gs.Seats) {
				AddMana(gs, gs.Seats[seat], "any", 1, sourceName(src))
			}
		}

	// add_mana_per — mana scaled by a count basis ("Add {G} for each
	// creature you control"). Generic handler in modkind_add_mana_per.go.
	case "add_mana_per":
		resolveAddManaPer(gs, src, e)

	case "impulse_play":
		// R60: the parser over-applies the impulse_play modkind to ~18
		// cards whose printed text actually means "cast from your hand"
		// (Maelstrom Archangel / Wildfire Eternal / Twinning Glass /
		// Glamdring / Surtland Elementalist family — 8 cards), "cast from
		// your graveyard" (Oskar / Ichor Aberration / Mosswood Dreadknight
		// / Walk-In Closet — 8 cards), "face down from your hand"
		// (Illusionary Mask — needs a per_card handler), or "play the
		// card exiled as cost from graveyard" (Chitinous Crawler — needs
		// a per_card handler). For all four of these the canonical
		// library-top exile is wrong and creates a stray grant against
		// some random library card that survives EOT cleanup with
		// SourceTimestamp=0. Inspect args[0] and skip the library-top
		// exile when it matches one of the non-library zone hints —
		// per_card handlers own those semantics. See loki-r60-round2-report.md
		// for the Chitinous Crawler + Illusionary Mask cluster that
		// surfaced this.
		argText := ""
		if len(e.Args) > 0 {
			if s, ok := e.Args[0].(string); ok {
				argText = strings.ToLower(s)
			}
		}
		// #1190 — "you may cast that card for as long as it remains
		// exiled" names the card an earlier clause of this resolution
		// exiled (Thief of Sanity, Psychic Theft, Brainstealer Dragon …).
		// It never means "exile the top card of your library".
		if isRemainsExiledGrant(argText) {
			grantRemainsExiled(gs, src, argText)
			break
		}
		// #1276 — a hideaway card's "play the exiled card" names the card
		// its hideaway trigger exiled, never the top of the library.
		if resolveHideawayPlay(gs, src, argText) {
			break
		}
		// "You may cast that card this turn" after a clause that DID exile
		// (Territorial Bruntar, Feral Encounter, Nahiri's Warcrafting …):
		// grant those cards instead of exiling a further card off the
		// controller's library. When nothing was exiled this resolution
		// the old library-top behaviour below stands in for the clause.
		if impulseReferentRE.MatchString(strings.TrimSpace(argText)) && len(exiledThisResolution(gs)) > 0 {
			grantExiledThisResolution(gs, src, argText, impulseGrantDuration(argText))
			break
		}
		skipLibraryExile := strings.Contains(argText, "face down") ||
			strings.Contains(argText, "from your hand") ||
			strings.Contains(argText, "in your hand") ||
			strings.Contains(argText, "from your graveyard") ||
			strings.Contains(argText, "from a graveyard")
		if !skipLibraryExile {
			seat := controllerSeat(src)
			if seat >= 0 && seat < len(gs.Seats) {
				s := gs.Seats[seat]
				if len(s.Library) > 0 {
					top := s.Library[0]
					MoveCard(gs, top, seat, "library", "exile", "impulse_play")
					perm := &ZoneCastPermission{
						Zone:              ZoneExile,
						Keyword:           "impulse_play",
						ManaCost:          -1,
						ExileOnResolve:    false,
						RequireController: seat,
						SourceName:        sourceName(src),
						Duration:          "until_end_of_turn",
						GrantTurn:         gs.Turn,
					}
					// r60: stamp SourceTimestamp so ExpireSourceGrants can
					// reap on source-LTB. Without this the grant has
					// SourceTimestamp=0 and ExpireSourceGrants
					// short-circuits, leaving the only cleanup path as
					// EOT — which can miss the grant if it's registered
					// during cleanup's own priority round between SBA
					// passes. See loki-r60-round2-report.md.
					if src != nil {
						perm.SourceTimestamp = src.Timestamp
					}
					RegisterZoneCastGrant(gs, top, perm)
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "impulse_play",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"skipped_library_exile": skipLibraryExile,
				"arg_zone_hint":         argText,
			},
		})

	case "extra_land_drop":
		// CR §305.2 — grant an additional land play THIS TURN. One-shot
		// resolved effect (Explore / Summer Bloom style), so it goes in the
		// per-turn "extra_land_drops_oneshot" bucket the land-play gate
		// consumes and the turn loop clears at turn start — distinct from
		// the persistent "extra_land_drops" bucket the continuous static
		// granters (Dryad/Gitrog/Aesi) maintain while on the battlefield.
		seat := controllerSeat(src)
		n := 1
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok && v > 0 {
				n = v
			}
		}
		if seat >= 0 && seat < len(gs.Seats) {
			if gs.Seats[seat].Flags == nil {
				gs.Seats[seat].Flags = make(map[string]int)
			}
			gs.Seats[seat].Flags["extra_land_drops_oneshot"] += n
		}
		gs.LogEvent(Event{
			Kind:   "extra_land_drop",
			Seat:   seat,
			Source: sourceName(src),
			Amount: n,
		})

	case "animate":
		// CR §706 — turn a non-creature permanent into a creature with P/T.
		// "becomes a N/N creature" — the "Restless" manland cycle and
		// Gideon/Nissa/artifact-animate effects. Args: (power, toughness,
		// [creature_type]). Routed through applyAnimateUntilEOT so the
		// added type is reverted at the §514.2 cleanup (previously the
		// "creature" type was added permanently — an animated land stayed
		// a creature forever after the first activation).
		animPow, animTough := 0, 0
		animType := ""
		if len(e.Args) >= 2 {
			if p, ok := asInt(e.Args[0]); ok {
				animPow = p
			}
			if t, ok := asInt(e.Args[1]); ok {
				animTough = t
			}
		}
		if len(e.Args) >= 3 {
			if ct, ok := e.Args[2].(string); ok {
				animType = ct
			}
		}
		types := []string{"creature"}
		if animType != "" {
			types = append(types, strings.ToLower(animType))
		}
		applyAnimateUntilEOT(gs, src, animPow, animTough, types)
		gs.LogEvent(Event{
			Kind:   "animate",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"power":         animPow,
				"toughness":     animTough,
				"creature_type": animType,
			},
		})

	case protectionFromScopeKind:
		ok := resolveProtectionFromScope(gs, src, e)
		reportEffectOutcome(gs, ok)
		if !ok {
			resolveModificationGap(gs, src, e)
		}
	case "become_basic_land":
		ok := resolveBecomeBasicLand(gs, src, e)
		reportEffectOutcome(gs, ok)
		if !ok {
			resolveModificationGap(gs, src, e)
		}
	case typeChangeSubjectKind:
		ok := resolveTypeChangeSubject(gs, src, e)
		reportEffectOutcome(gs, ok)
		if !ok {
			resolveModificationGap(gs, src, e)
		}
	case "becomes_creature_subject":
		// Self-animating artifacts with a printed N/M (keyrunes, totems,
		// monuments, Firdoch Core, Guardian Idol). Copy / targeted /
		// choose-a-type variants are not handled and keep the gap.
		// "This artifact becomes a copy of target ..." (becomes_copy.go).
		if resolveSelfBecomesCopy(gs, src, e) {
			break
		}
		if !resolveBecomesCreatureSubject(gs, src, e) {
			resolveModificationGap(gs, src, e)
		}

	case "animate_subject":
		// CR §706 — manland animation carried as key/value arg pairs
		// (Mutavault, Mishra's Factory, Inkmoth/Blinkmoth Nexus, Treetop
		// Village, Faerie Conclave, …). Had no case → these lands were
		// inert; activating did nothing.
		resolveAnimateSubject(gs, src, e)

	case "restriction":
		// CR §802 — restrictions on actions: "can't attack", "can't block",
		// "can't be the target", "can't cast spells", etc. Set a flag on
		// the source permanent (for creature restrictions) or on the game
		// state (for global restrictions) so combat/targeting/casting
		// systems respect the constraint.
		restrictionKind := modArgString(e.Args, 0)
		restrictionTarget := modArgString(e.Args, 1)
		// "target creature can't block this turn" and friends: the right
		// permanent for the right time (targeted_restriction.go, #1468).
		if resolveTargetedRestriction(gs, src, restrictionKind) {
			break
		}
		// "you can't cast spells until your next turn" (Innocuous
		// Researcher; cast_ban.go).
		if applyCastBanText(gs, src, restrictionKind) {
			break
		}
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			switch {
			case containsIgnoreCase(restrictionKind, "can't attack"):
				src.Flags["cant_attack"] = 1
			case containsIgnoreCase(restrictionKind, "can't block"):
				src.Flags["cant_block"] = 1
			case containsIgnoreCase(restrictionKind, "can't be blocked"):
				src.Flags["unblockable"] = 1
			case containsIgnoreCase(restrictionKind, "can't be the target"), containsIgnoreCase(restrictionKind, "hexproof"):
				src.Flags["hexproof"] = 1
			case containsIgnoreCase(restrictionKind, "can't be sacrificed"):
				src.Flags["cant_sacrifice"] = 1
			default:
				// Generic restriction flag.
				if restrictionKind != "" {
					src.Flags["restriction_"+strings.ReplaceAll(strings.ToLower(restrictionKind), " ", "_")] = 1
				}
			}
		}
		// Global restrictions (e.g. "players can't gain life", "creatures can't attack").
		if containsIgnoreCase(restrictionTarget, "player") || containsIgnoreCase(restrictionTarget, "opponent") {
			if gs.Flags == nil {
				gs.Flags = map[string]int{}
			}
			if restrictionKind != "" {
				gs.Flags["restriction_"+strings.ReplaceAll(strings.ToLower(restrictionKind), " ", "_")] = 1
			}
		}
		gs.LogEvent(Event{
			Kind:   "restriction_applied",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"restriction": restrictionKind,
				"target":      restrictionTarget,
			},
		})

	case "choose_target":
		// Resolve targeted sub-effects. The parser wraps "target creature
		// gets -N/-N" etc. as choose_target with the sub-effect in args.
		// Attempt to resolve any Effect args; otherwise pick a target and
		// apply the most common targeted pattern (damage or debuff).
		ctResolved := false
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				ctResolved = true
			}
		}
		if !ctResolved {
			// Parse args for common targeted patterns.
			raw := modArgString(e.Args, 0)
			if raw != "" {
				ctResolved = resolveResidualByText(gs, src, raw)
			}
		}
		gs.LogEvent(Event{
			Kind:   "choose_target",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"resolved": ctResolved,
				"args":     e.Args,
			},
		})

	case "targeted_effect":
		// Resolve a targeted sub-effect. Similar to choose_target but the
		// target has already been chosen. Attempt to resolve Effect args;
		// fall back to text-based resolution.
		teResolved := false
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				teResolved = true
			}
		}
		if !teResolved {
			raw := modArgString(e.Args, 0)
			if raw != "" {
				teResolved = resolveResidualByText(gs, src, raw)
			}
		}
		gs.LogEvent(Event{
			Kind:   "targeted_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"resolved": teResolved,
				"args":     e.Args,
			},
		})

	// -----------------------------------------------------------------
	// Static/structural kinds — these describe continuous effects,
	// restrictions, or metadata. Log for downstream analysis but no
	// immediate game-state mutation (layer system handles them).
	// -----------------------------------------------------------------
	case "conditional_static", "additional_cost", "cast_trigger_tail",
		"activation_restriction", "face_down_copy_effect",
		"self_calculated_pt", "aura_buff", "this_spell_colored_cost_reduce",
		"replacement_static", "aura_buff_grant",
		"mana_restriction", "equip_buff_grant",
		"copy_retarget", "aura_grant",
		"type_add_still", "etb_tapped_unless", "colored_cost_reduce",
		"cast_without_paying_static",
		"no_regen_tail_it",
		"equip_grant", "until_next_turn",
		"keyword_ref", "aura_no_untap",
		"group_quoted_ability_grant",
		"orphan_choice", "no_untap_conditional", "aura_restriction",
		"etb_may_copy", "class_level_band",
		"modal_header_orphan", "inline_modal_with_bullets",
		"cast_restriction", "extra_block", "play_those_this_turn",
		"optional_skip_untap_self", "when_you_do_p1p1",
		"during_turn_self_static", "fetch_land_tail",
		"reanimate_that_card_tail", "stun_target",
		"mana_retention", "opp_choice_card_pick":
		gs.LogEvent(Event{
			Kind:   e.ModKind,
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "for_each_rider":
		// "For each creature, its controller sacrifices it unless they pay
		// X life" (for_each_unless_rider.go); other riders stay logged.
		if len(e.Args) >= 2 && resolveForEachUnlessRider(gs, src, modArgString(e.Args, 0), modArgString(e.Args, 1)) {
			break
		}
		gs.LogEvent(Event{
			Kind:   e.ModKind,
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "typed_you_control_have":
		// A static on a permanent is registered by the layer system; on a
		// resolving spell, "until end of turn, creatures you control gain
		// trample and get +X/+X" is a one-shot (spell_typed_have_eot.go).
		if !resolveSpellTypedHaveUntilEOT(gs, src, e) {
			gs.LogEvent(Event{
				Kind:   e.ModKind,
				Seat:   controllerSeat(src),
				Source: sourceName(src),
			})
		}

	case "other_yours_anthem":
		// "Other creatures you control get +1/+1." Apply a permanent buff
		// to all friendly creatures except the source.
		pow, tough := 1, 1
		if len(e.Args) >= 2 {
			if p, ok := asInt(e.Args[0]); ok {
				pow = p
			}
			if t, ok := asInt(e.Args[1]); ok {
				tough = t
			}
		}
		seat := controllerSeat(src)
		buffed := 0
		if seat >= 0 && seat < len(gs.Seats) {
			ts := gs.NextTimestamp()
			for _, p := range gs.Seats[seat].Battlefield {
				if p == nil || p == src || !p.IsCreature() {
					continue
				}
				p.Modifications = append(p.Modifications, Modification{
					Power:     pow,
					Toughness: tough,
					Duration:  "permanent",
					Timestamp: ts,
				})
				buffed++
			}
			if buffed > 0 {
				gs.InvalidateCharacteristicsCache()
			}
		}
		gs.LogEvent(Event{
			Kind:   "anthem",
			Seat:   seat,
			Source: sourceName(src),
			Amount: buffed,
			Details: map[string]interface{}{
				"power":     pow,
				"toughness": tough,
				"scope":     "other_yours",
			},
		})

	case "saga_chapter":
		// CR §714 — saga chapter ability triggered. Increment the lore
		// counter on the saga and attempt to resolve the chapter effect.
		if src != nil {
			src.AddCounter("lore", 1)
		}
		// Try to resolve any Effect args (the chapter's actual effect).
		scResolved := false
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				scResolved = true
			}
		}
		if !scResolved {
			raw := modArgString(e.Args, 0)
			if raw != "" {
				scResolved = resolveResidualByText(gs, src, raw)
			}
		}
		gs.LogEvent(Event{
			Kind:   "saga_chapter",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":      modArgString(e.Args, 0),
				"resolved": scResolved,
				"lore": func() int {
					if src != nil && src.Counters != nil {
						return src.Counters["lore"]
					}
					return 0
				}(),
			},
		})

	case delayedRiderKind:
		resolveDelayedRider(gs, src, e)

	case "delayed_trigger":
		// CR §603.7 — set up a delayed triggered ability. The trigger
		// fires at a specific game event or phase boundary. Parse args
		// for the trigger timing and effect.
		dtSeat := controllerSeat(src)
		dtCardName := sourceName(src)
		dtTiming := "next_end_step"
		dtRaw := modArgString(e.Args, 0)
		// Detect timing from args text.
		dtRawLower := strings.ToLower(dtRaw)
		switch {
		case containsIgnoreCase(dtRawLower, "end of combat"):
			dtTiming = "end_of_combat"
		case containsIgnoreCase(dtRawLower, "next upkeep"), containsIgnoreCase(dtRawLower, "your next upkeep"):
			dtTiming = "next_upkeep"
		case containsIgnoreCase(dtRawLower, "next end step"), containsIgnoreCase(dtRawLower, "end of turn"):
			dtTiming = "next_end_step"
		case containsIgnoreCase(dtRawLower, "next turn"), containsIgnoreCase(dtRawLower, "your next turn"):
			dtTiming = "your_next_turn"
		}
		// Check for Effect args to use as the delayed trigger's effect.
		var dtEffectFn func(gs *GameState)
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				capturedEff := eff
				capturedSrc := src
				dtEffectFn = func(gs *GameState) {
					ResolveEffect(gs, capturedSrc, capturedEff)
				}
				break
			}
		}
		if dtEffectFn == nil {
			// Default: log the trigger firing with the raw text.
			capturedRaw := dtRaw
			dtEffectFn = func(gs *GameState) {
				gs.LogEvent(Event{
					Kind:   "delayed_trigger_fired",
					Seat:   dtSeat,
					Source: dtCardName,
					Details: map[string]interface{}{
						"raw": capturedRaw,
					},
				})
			}
		}
		gs.RegisterDelayedTrigger(&DelayedTrigger{
			TriggerAt:      dtTiming,
			ControllerSeat: dtSeat,
			SourceCardName: dtCardName,
			OneShot:        true,
			EffectFn:       dtEffectFn,
		})
		gs.LogEvent(Event{
			Kind:   "delayed_trigger_registered",
			Seat:   dtSeat,
			Source: dtCardName,
			Details: map[string]interface{}{
				"trigger_at": dtTiming,
				"raw":        dtRaw,
			},
		})

	case "each_player_effect":
		// Apply an effect to each player. Parse the raw text for common
		// patterns (draw, mill, discard, life loss/gain).
		raw := strings.ToLower(modArgString(e.Args, 0))
		// The Courts' "If you're the monarch, instead <effect>" upgrade
		// (court_monarch.go; Court of Ambition drained 3 while its
		// controller was the monarch — tape r6 g502).
		if alt, ok := monarchInsteadText(gs, src); ok {
			raw = alt
		}
		if resolveEachPlayerMillEffect(gs, src, raw) {
			return
		}
		// Do not turn an unrecognized mill count, scope, or rider into one
		// card per player. Keep the unsupported clause visible for audit.
		if containsIgnoreCase(raw, "mill") && (!containsIgnoreCase(raw, "draw") ||
			strings.HasPrefix(raw, "each player mills") || strings.HasPrefix(raw, "each opponent mills") || strings.HasPrefix(raw, "each other player mills")) {
			gs.LogEvent(Event{Kind: "parser_gap", Seat: controllerSeat(src), Source: sourceName(src), Details: map[string]interface{}{"reason": "unhandled_each_player_mill", "raw": raw}})
			if src != nil {
				if src.Flags == nil {
					src.Flags = map[string]int{}
				}
				src.Flags["parser_gap"]++
			}
			return
		}
		// Who: "each opponent" / "each other player" exclude the
		// controller; a qualified subject ("each player who …") is not
		// guessed at (each_player_effect.go).
		seats, scoped := eachPlayerScope(gs, millResolutionController(gs, src), raw)
		if !scoped {
			gs.LogEvent(Event{Kind: "parser_gap", Seat: controllerSeat(src), Source: sourceName(src), Details: map[string]interface{}{"reason": "unhandled_each_player_subject", "raw": raw}})
			return
		}
		// How much: the number the text names, else 1 as before.
		action := eachPlayerAction(raw)
		n := 1
		if v, ok := eachPlayerAmount(src, raw, action); ok {
			n = v
		} else if len(e.Args) > 1 {
			if v, ok := asInt(e.Args[1]); ok && v > 0 {
				n = v
			}
		}
		affected := 0
		for _, i := range seats {
			switch action {
			case "draw":
				for k := 0; k < n; k++ {
					gs.drawOne(i)
				}
			case "discard":
				discardN(gs, i, n, "")
			case "lose":
				amt := n
				// "each opponent loses life equal to the life that player
				// lost this turn" (Archfiend of Despair, Wound Reflection,
				// Warlock Class): each player's own loss, read before it
				// loses more.
				if eachPlayerOwnLifeLostRE.MatchString(raw) {
					amt = 0
					if gs.Seats[i] != nil {
						amt = gs.Seats[i].Turn.LifeLost
					}
				}
				if amt > 0 {
					LoseLife(gs, i, amt, sourceName(src))
				}
			case "gain":
				if n > 0 {
					GainLife(gs, i, n, sourceName(src))
				}
			}
			affected++
		}
		gs.LogEvent(Event{
			Kind:   "each_player_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: affected,
			Details: map[string]interface{}{
				"raw": modArgString(e.Args, 0),
			},
		})

	case "library_bottom":
		// CR §401 — put cards on the bottom of a library. The pronoun
		// context typically refers to a card that was just revealed, looked
		// at, or exiled. Move the most recent exile/hand card to the bottom
		// of the library.
		lbSeat := controllerSeat(src)
		lbCount := 1
		if len(e.Args) > 0 {
			if n, ok := asInt(e.Args[0]); ok && n > 0 {
				lbCount = n
			}
		}
		lbMoved := 0
		if lbSeat >= 0 && lbSeat < len(gs.Seats) {
			s := gs.Seats[lbSeat]
			for i := 0; i < lbCount; i++ {
				var card *Card
				fromZone := ""
				// Prefer hand (most common: scry/look-at puts unwanted cards
				// on the bottom), then exile.
				if len(s.Hand) > 0 {
					card = s.Hand[len(s.Hand)-1]
					fromZone = "hand"
				} else if len(s.Exile) > 0 {
					card = s.Exile[len(s.Exile)-1]
					fromZone = "exile"
				}
				if card != nil {
					removeCardFromZone(gs, lbSeat, card, fromZone)
					s.Library = append(s.Library, card)
					lbMoved++
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "library_bottom",
			Seat:   lbSeat,
			Source: sourceName(src),
			Amount: lbMoved,
		})

	case "pronoun_grant_multi":
		// Grant multiple abilities from args to the source permanent.
		if src != nil && len(e.Args) > 0 {
			for _, arg := range e.Args {
				if kw, ok := arg.(string); ok && kw != "" {
					src.GrantedAbilities = append(src.GrantedAbilities, kw)
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "grant_abilities",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"abilities": e.Args,
			},
		})

	case "draw_per":
		// r63 OUTCOME phase-3 finding: this arm IGNORED its filter arg —
		// "draw a card for each TAPPED CREATURE TARGET OPPONENT CONTROLS"
		// (Theft of Dreams) counted the caster's OWN creatures, and a
		// zero count still floored to 1. The filter text in Args[0]
		// drives the count. A filter nothing can count draws nothing and
		// is logged: it used to count the controller's creatures, so
		// "for each +1/+1 counter on it" (Bloodtracker) or "for each
		// creature you control with power 4 or greater" (Shaman of the
		// Great Hunt) drew one card per creature.
		seat := controllerSeat(src)
		count := 0
		filter := strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0)))
		counted := false
		if n, ok := chainChosenAmount(gs); ok && (strings.HasSuffix(filter, " sacrificed this way") || strings.HasSuffix(filter, " discarded this way")) {
			// "draw a card for each permanent sacrificed this way"
			// (Reprocess): the number chosen by the clause before it.
			for i := 0; i < n && seat >= 0 && seat < len(gs.Seats); i++ {
				if _, ok := gs.drawOne(seat); !ok {
					break
				}
			}
			break
		}
		if seat >= 0 && seat < len(gs.Seats) {
			count, counted = countPerFilter(gs, src, seat, filter)
			for i := 0; i < count; i++ {
				if _, ok := gs.drawOne(seat); !ok {
					break
				}
			}
		}
		if !counted {
			gs.LogEvent(Event{Kind: "draw_per_unrecognized", Seat: seat, Source: sourceName(src),
				Details: map[string]interface{}{"filter": filter}})
		}
		gs.LogEvent(Event{Kind: "draw", Seat: seat, Target: seat, Source: sourceName(src), Amount: count})

	case "put_effect":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			// Inspect args for zone hints.
			argText := strings.ToLower(modArgString(e.Args, 0))
			switch {
			case containsIgnoreCase(argText, "battlefield"):
				// Delegate to put_onto_battlefield logic: pick from exile/hand/library.
				s := gs.Seats[seat]
				var card *Card
				fromZone := ""
				if len(s.Exile) > 0 {
					card = s.Exile[len(s.Exile)-1]
					fromZone = "exile"
				} else if len(s.Hand) > 0 {
					card = s.Hand[len(s.Hand)-1]
					fromZone = "hand"
				} else if len(s.Library) > 0 {
					card = s.Library[0]
					fromZone = "library"
				}
				if card != nil {
					removeCardFromZone(gs, seat, card, fromZone)
					EnsureBattlefieldFrontFace(card)
					// CR 304.4 / 307.1 — restore non-permanents to source.
					if !CardCanEnterBattlefield(card) {
						gs.moveToZone(seat, card, fromZone)
					} else {
						p := &Permanent{
							Card:          card,
							Owner:         card.Owner,
							Controller:    seat,
							Tapped:        false,
							SummoningSick: true,
							Timestamp:     gs.NextTimestamp(),
							Counters:      map[string]int{},
							Flags:         map[string]int{},
						}
						s.Battlefield = append(s.Battlefield, p)
						RegisterReplacementsForPermanent(gs, p)
						FirePermanentETBTriggers(gs, p)
					}
				}
			case strings.Contains(argText, "from your graveyard on the bottom of your library") ||
				strings.Contains(argText, "from your graveyard on top of your library"):
				// Graveyard to library, the reverse of the mill branch below
				// (tape r7 g601: Bow of Nylea's "put up to four target
				// cards from your graveyard on the bottom of your library"
				// milled a card instead).
				putGraveyardCardsIntoLibrary(gs, seat, argText)
			case containsIgnoreCase(argText, "graveyard"):
				// Put top of library into graveyard (e.g. "put that card
				// into your graveyard").
				gs.millOne(seat)
			default:
				// Default: draw a card (put into hand).
				gs.drawOne(seat)
			}
		}
		gs.LogEvent(Event{
			Kind:   "put_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "attacks_each_combat":
		// CR §508.1d — "attacks each combat if able" (goaded, Berserker,
		// etc.). Set the must_attack flag on the source creature so the
		// combat AI forces it to attack. Similar to goad but permanent
		// (not just until next turn).
		if src != nil && src.IsCreature() {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["must_attack"] = 1
		}
		gs.LogEvent(Event{
			Kind:   "must_attack",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	// -----------------------------------------------------------------
	// parsed_effect_residual — effects the parser recognized structurally
	// but couldn't type. Args[0] is the raw text. Attempt to resolve
	// through ResolveEffect in case the raw text matches a known pattern;
	// otherwise emit a structured event so Goldilocks sees activity.
	// -----------------------------------------------------------------
	case bothTargetsTailKind:
		resolveBothTargetsTail(gs, src, e)

	case "parsed_effect_residual":
		raw := modArgString(e.Args, 0)
		// "This land becomes a copy of target land ..." (becomes_copy.go).
		if resolveSelfBecomesCopy(gs, src, e) {
			break
		}
		if !resolveResidualByText(gs, src, raw) {
			gs.LogEvent(Event{
				Kind:   "parsed_effect_residual",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"raw": raw,
				},
			})
		}

	// -----------------------------------------------------------------
	// untyped_effect — triggered abilities where the effect has no kind.
	// Similar to parsed_effect_residual: log structured event.
	// -----------------------------------------------------------------
	case "untyped_effect":
		raw := modArgString(e.Args, 0)
		// A "<per-card:...>" placeholder resolves its printed sentence
		// (placeholder_oracle_text.go): Forbidden Orchard's "target
		// opponent creates a 1/1 colorless Spirit creature token".
		if placeholderAbilityText(raw) && src != nil {
			if txt, ok := placeholderEffectTextFor(src.Card, raw); ok {
				if m := addManaFromText(txt); m != nil {
					ResolveEffect(gs, src, m)
					return
				}
				raw = txt
			}
		}
		// "Whenever one or more creatures you control deal combat damage
		// to one or more players, <effect>": the exporter leaves the end of
		// the trigger condition in front of the effect, and the event has
		// already matched it (The Destined Thief's loot never ran, tape
		// r17 g1601 #1099).
		if rest, ok := strings.CutPrefix(strings.TrimSpace(raw), "to one or more players, "); ok {
			raw = rest
		}
		// "<trigger remnant>, you may pay {B}. If you do, ..." —
		// untyped_optional_cost.go pays and reports to the gate.
		if resolveUntypedOptionalCost(gs, src, raw) {
			return
		}
		if !resolveResidualByText(gs, src, raw) {
			gs.LogEvent(Event{
				Kind:   "untyped_effect",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"raw": raw,
				},
			})
		}

	// -----------------------------------------------------------------
	// conditional_effect — effects wrapped in a condition the parser
	// couldn't fully decompose. Log as structured event.
	// -----------------------------------------------------------------
	case "conditional_effect":
		raw := modArgString(e.Args, 0)
		if resolveConditionalEffect(gs, src, raw) {
			return
		}
		gs.LogEvent(Event{
			Kind:   "unhandled_conditional_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw": raw,
			},
		})
		// Flag the permanent so Heimdall can extract parser gaps at game end.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["parser_gap"]++
		}
		gs.LogEvent(Event{
			Kind:   "parser_gap",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"snippet": raw,
				"reason":  "unhandled_conditional_effect",
			},
		})

	// -----------------------------------------------------------------
	// parsed_tail — trailing text after the main effect that the parser
	// captured but couldn't classify. Attempt to dispatch as residual
	// text via resolveResidualByText; fall back to structured log.
	// -----------------------------------------------------------------
	case "parsed_tail":
		ptRaw := modArgString(e.Args, 0)
		ptResolved := false
		if ptRaw != "" {
			ptResolved = resolveResidualByText(gs, src, ptRaw)
		}
		gs.LogEvent(Event{
			Kind:   "parsed_tail",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":      ptRaw,
				"resolved": ptResolved,
			},
		})

	// -----------------------------------------------------------------
	// if_intervening_tail — "if [condition], [effect]" tail. Args are
	// (condition, body_text).
	//
	// The condition USED to be assumed true unconditionally — "GreedyHat
	// policy: the card is in the deck, so the controller expects the
	// condition to hold". r143 keeps that default but stops applying it
	// to the one family the engine can actually evaluate: a
	// cast_mode_check ("if this spell was kicked", 98 of the 152 corpus
	// cards carrying the node) is now ASKED, against the real resolving
	// spell's CostMeta and CastZone, via interveningTailAllows.
	//
	// Anything the predicate cannot answer still falls through to the old
	// assume-true path. An unknown is not a false: answering "no" would
	// strip effects off cards that earned them, which is strictly worse
	// than the over-generous default we have lived with.
	// -----------------------------------------------------------------
	case "if_intervening_tail":
		iitCond := modArgString(e.Args, 0)
		iitBody := modArgString(e.Args, 1)
		iitResolved := false
		if allow, decided := interveningTailAllows(gs, src, e.Args); decided && !allow {
			mode, _ := castModeConditionArg(e.Args[0])
			gs.LogEvent(Event{
				Kind:   "if_intervening_tail",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"condition": mode,
					"body":      iitBody,
					"resolved":  false,
					"reason":    "cast_mode_not_satisfied",
				},
			})
			return
		}
		// "If the result is ..., <effect>" after a die roll
		// (roll_result_gate.go).
		if isRollResultCondition(iitCond) {
			if allow, _ := rollResultConditionAllows(gs, src, iitCond); !allow {
				gs.LogEvent(Event{
					Kind:   "if_intervening_tail",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Details: map[string]interface{}{
						"condition": iitCond,
						"body":      iitBody,
						"resolved":  false,
						"reason":    "roll_result_not_satisfied",
						"roll":      gs.lastDieRoll,
					},
				})
				return
			}
		}
		// "If this is the first time this ability has resolved this turn,
		// ..." (Teething Wurmlet; astload folds it into its trigger).
		if strings.EqualFold(strings.TrimSpace(iitCond), "this is the first time this ability has resolved this turn") {
			if !firstResolutionThisTurn(gs, src) {
				gs.LogEvent(Event{
					Kind:   "if_intervening_tail",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Details: map[string]interface{}{
						"condition": iitCond,
						"body":      iitBody,
						"resolved":  false,
						"reason":    "not_first_resolution_this_turn",
					},
				})
				return
			}
		}
		if iitBody != "" {
			iitResolved = resolveResidualByText(gs, src, iitBody)
			// "If they do, you create a Lander token" (Divert Disaster):
			// the residual grammar reads the imperative without the
			// "you" subject. One retry, no recursion.
			if rest, ok := strings.CutPrefix(strings.TrimSpace(iitBody), "you "); !iitResolved && ok && rest != "" {
				iitResolved = resolveResidualByText(gs, src, rest)
			}
		}
		// If the body didn't match residual patterns, try dispatching
		// any typed Effect args that the loader may have attached.
		if !iitResolved {
			for _, arg := range e.Args {
				if eff, ok := arg.(gameast.Effect); ok {
					ResolveEffect(gs, src, eff)
					iitResolved = true
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "if_intervening_tail",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"condition": iitCond,
				"body":      iitBody,
				"resolved":  iitResolved,
			},
		})

	// -----------------------------------------------------------------
	// custom — per-card custom effect slug from the parser extension
	// layer (per_card.py). Args[0] is the slug, remaining args are
	// parameters. Attempt to resolve any typed Effect args; fall back
	// to text-based residual dispatch on the slug.
	// -----------------------------------------------------------------
	case "custom":
		custSlug := modArgString(e.Args, 0)
		custResolved := false
		// First pass: resolve any typed Effect args.
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				custResolved = true
			}
		}
		// Second pass: try slug as residual text.
		if !custResolved && custSlug != "" {
			custResolved = resolveResidualByText(gs, src, custSlug)
		}
		gs.LogEvent(Event{
			Kind:   "custom_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"slug":     custSlug,
				"resolved": custResolved,
				"args":     e.Args,
			},
		})

	// -----------------------------------------------------------------
	// etb_with_counters — "enters the battlefield with N +1/+1 counters."
	// Apply counters to the source permanent.
	// -----------------------------------------------------------------
	case "etb_with_counters":
		// CR §702.33 — Args[0] may be the string "var" for a kicker-driven
		// variable count (Everflowing Chalice "for each time it was
		// kicked"); resolveETBCounterCount reads perm.Flags["multikick_count"]
		// in that case (0 when unkicked). Otherwise it's a literal int.
		count := resolveETBCounterCount(gs, src, e.Args)
		counterKind := "+1/+1"
		if len(e.Args) > 1 {
			if k, ok := e.Args[1].(string); ok && k != "" {
				counterKind = k
			}
		}
		if src != nil && count > 0 {
			PutCountersTriggered(gs, src, counterKind, count, src)
			gs.InvalidateCharacteristicsCache()
		}
		gs.LogEvent(Event{
			Kind:   "etb_with_counters",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Amount: count,
			Details: map[string]interface{}{
				"counter_kind": counterKind,
			},
		})

	// -----------------------------------------------------------------
	// timing_restriction — "activate only as a sorcery" / "activate only
	// during your turn." Intentional no-op: these are activation
	// constraints validated at cast/activation time, NOT effects that
	// mutate game state during resolution. Log for analysis only.
	// -----------------------------------------------------------------
	case "timing_restriction":
		// Intentional no-op — timing restrictions are checked before
		// resolution, not applied as effects. See CR §602.2.
		gs.LogEvent(Event{
			Kind:   "timing_restriction",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"restriction": modArgString(e.Args, 0),
			},
		})

	// -----------------------------------------------------------------
	// equip_buff — "equipped creature gets +N/+N." Apply as buff.
	// -----------------------------------------------------------------
	case "equip_buff":
		pow, tough := 0, 0
		if len(e.Args) >= 2 {
			if p, ok := asInt(e.Args[0]); ok {
				pow = p
			}
			if t, ok := asInt(e.Args[1]); ok {
				tough = t
			}
		}
		if src != nil {
			src.Modifications = append(src.Modifications, Modification{
				Power:     pow,
				Toughness: tough,
				Duration:  "permanent",
				Timestamp: gs.NextTimestamp(),
			})
			gs.InvalidateCharacteristicsCache()
		}
		gs.LogEvent(Event{
			Kind:   "equip_buff",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"power":     pow,
				"toughness": tough,
			},
		})

	// -----------------------------------------------------------------
	// spell_effect — a spell's main effect wrapped as Modification.
	// The effect payload is in Args. Try to resolve any typed Effect
	// args; otherwise log structured event.
	// -----------------------------------------------------------------
	case "spell_effect":
		resolved := false
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				resolved = true
			}
		}
		if !resolved {
			gs.LogEvent(Event{
				Kind:   "spell_effect_passthrough",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"args": e.Args,
				},
			})
		}

	// =================================================================
	// Wave 2 — Frequency-ordered ModKind handlers (coverage audit).
	// Added to eliminate STUB classifications for the top 40 kinds
	// that previously fell through to the default log-only path.
	// =================================================================

	// -----------------------------------------------------------------
	// optional_effect (202 cards) — "you may [effect]" wrapper. The
	// parser wraps optional effects; MVP: log as structured event with
	// the args payload for downstream policy agents to decide.
	// -----------------------------------------------------------------
	case "optional_effect":
		// "You may [effect]" — optional effects. GreedyHat policy: always
		// accept optional effects that are beneficial (draw, +1/+1, etc.)
		// because the controller chose to include the card in their deck.
		// Attempt to resolve any Effect args; fall back to text-based.
		oeResolved := false
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				oeResolved = true
			}
		}
		if !oeResolved {
			raw := modArgString(e.Args, 0)
			if raw != "" {
				oeResolved = resolveMayAttachEntering(gs, src, raw) || resolveResidualByText(gs, src, raw)
			}
		}
		gs.LogEvent(Event{
			Kind:   "optional_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"resolved": oeResolved,
				"args":     e.Args,
			},
		})

	// -----------------------------------------------------------------
	// Trigger fragment group — structural fragments from the parser
	// that describe trigger conditions. No game-state mutation; emit
	// structured events with the raw args for analysis.
	// -----------------------------------------------------------------
	case "or_dies_trigger_tail":
		// "When this creature enters or dies, <effect>": the fragment is
		// the effect of both triggers (astload/enters_or_dies.go adds the
		// dies one). Resolve the effect text after the comma (tape r6
		// g503: Stitcher's Supplier milled nothing).
		odRaw := strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0)))
		odTail := odRaw
		if i := strings.Index(odRaw, ","); i >= 0 {
			odTail = strings.TrimSpace(odRaw[i+1:])
		}
		odResolved := odTail != "" && (resolveStandaloneMill(gs, src, odTail) || resolveResidualByText(gs, src, odTail))
		gs.LogEvent(Event{
			Kind:   "trigger_fragment",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"fragment_kind": e.ModKind,
				"args":          e.Args,
				"resolved":      odResolved,
			},
		})

	case "ordinal_trigger_tail":
		// "your second spell each turn, <effect>" (Cosmogrand Zenith): the
		// cast dispatcher checked the ordinal (observerCastMatchesByRaw);
		// resolve the effect text after the condition. A modal "choose
		// one — • A ; • B" tries each mode in order.
		otRaw := strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0)))
		otTail := otRaw
		if i := strings.Index(otRaw, ","); i >= 0 {
			otTail = strings.TrimSpace(otRaw[i+1:])
		}
		otResolved := false
		if strings.HasPrefix(otTail, "choose one") && strings.Contains(otTail, "•") {
			for _, mode := range strings.Split(otTail, "•")[1:] {
				mode = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(mode), ";."))
				if mode != "" && resolveResidualByText(gs, src, mode) {
					otResolved = true
					break
				}
			}
		} else if otTail != "" {
			otResolved = resolveStandaloneMill(gs, src, otTail) || resolveResidualByText(gs, src, otTail)
		}
		gs.LogEvent(Event{
			Kind:   "trigger_fragment",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"fragment_kind": e.ModKind,
				"args":          e.Args,
				"resolved":      otResolved,
			},
		})

	case "trigger_fragment_upkeep", "trigger_tail_fragment",
		"trigger_fragment_step",
		"trigger_clause", "permanent_trigger_tail":
		gs.LogEvent(Event{
			Kind:   "trigger_fragment",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"fragment_kind": e.ModKind,
				"args":          e.Args,
			},
		})

	// -----------------------------------------------------------------
	// with_modifier (75) — "with [keyword]" modifier on a creature
	// entering. E.g. "enters with haste", "with flying". Extract the
	// keyword and grant it to the source permanent.
	// -----------------------------------------------------------------
	case "with_modifier":
		wmRaw := modArgString(e.Args, 0)
		wmKeyword := ""
		if wmRaw != "" {
			// Strip the leading "with " prefix to get the keyword.
			wmClean := strings.TrimPrefix(strings.ToLower(wmRaw), "with ")
			// Common keywords that can be granted directly.
			wmKnown := map[string]bool{
				"flying": true, "haste": true, "trample": true,
				"vigilance": true, "lifelink": true, "deathtouch": true,
				"first strike": true, "double strike": true,
				"menace": true, "reach": true, "hexproof": true,
				"indestructible": true, "flash": true, "defender": true,
				"ward": true, "prowess": true, "persist": true,
				"undying": true, "wither": true, "infect": true,
			}
			// Check for exact match or prefix match (e.g. "with haste and trample").
			for kw := range wmKnown {
				if strings.Contains(wmClean, kw) {
					wmKeyword = kw
					if src != nil {
						src.GrantedAbilities = append(src.GrantedAbilities, kw)
					}
				}
			}
		}
		// If we didn't find a known keyword, try residual text dispatch.
		wmResolved := wmKeyword != ""
		if !wmResolved && wmRaw != "" {
			wmResolved = resolveResidualByText(gs, src, wmRaw)
		}
		gs.LogEvent(Event{
			Kind:   "with_modifier",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":      wmRaw,
				"keyword":  wmKeyword,
				"resolved": wmResolved,
			},
		})

	// -----------------------------------------------------------------
	// level_marker (66) — Level Up creature level markers (CR §702.87).
	// Args[0] is the level number (int). Update the creature's level
	// counter to reflect the marker — this is the structural metadata
	// that tells the engine which bracket applies.
	// -----------------------------------------------------------------
	case "level_marker":
		lmLevel := modArgInt(e.Args, 0)
		if src != nil && lmLevel > 0 {
			if src.Counters == nil {
				src.Counters = map[string]int{}
			}
			prevLevel := src.Counters["level"]
			// Set level counter to this marker's value if it's higher
			// than current level (progressive level-up).
			if src.Counters["level"] < lmLevel {
				src.Counters["level"] = lmLevel
			}
			// CR §711.2 — recompute the level-band base P/T + abilities so the
			// marker's level actually changes the creature's characteristics.
			ApplyLevelBracketEffects(gs, src)
			gs.InvalidateCharacteristicsCache()
			// CR §716.2c — a Class enchantment that just gained a level fires
			// its "When this Class becomes level N" triggers. The level lives
			// under Counters["level"] on this production path; mirror it onto
			// the canonical Flags["class_level"] field (ClassLevel reads that)
			// so both surfaces agree, then dispatch the becomes-level triggers
			// (generic AST nodes + the per_card consumers). Without this a
			// Class leveled up but every level payoff stayed inert.
			if IsClass(src) && src.Counters["level"] > prevLevel {
				if src.Flags == nil {
					src.Flags = map[string]int{}
				}
				src.Flags["class_level"] = src.Counters["level"]
				// §716.1 — a Class enters at level 1, so a fresh class on this
				// path has Counters["level"]==0; floor the previous level at 1
				// so a 1→2 activation fires only "becomes level 2", never a
				// spurious "becomes level 1".
				effPrev := prevLevel
				if effPrev < 1 {
					effPrev = 1
				}
				FireClassLevelTriggers(gs, src, effPrev, src.Counters["level"])
			}
		}
		gs.LogEvent(Event{
			Kind:   "level_marker",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"level": lmLevel,
			},
		})

	// -----------------------------------------------------------------
	// Orphaned fragment group — conjunctions/fragments that lost their
	// parent during parsing. Try to dispatch as residual text; fall
	// back to structured log.
	// -----------------------------------------------------------------
	case "orphaned_conjunction", "orphaned_fragment":
		ocRaw := modArgString(e.Args, 0)
		ocResolved := false
		if ocRaw != "" {
			ocResolved = resolveResidualByText(gs, src, ocRaw)
		}
		// Also try any typed Effect args.
		if !ocResolved {
			for _, arg := range e.Args {
				if eff, ok := arg.(gameast.Effect); ok {
					ResolveEffect(gs, src, eff)
					ocResolved = true
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "orphaned_fragment",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"fragment_kind": e.ModKind,
				"raw":           ocRaw,
				"resolved":      ocResolved,
			},
		})

	// -----------------------------------------------------------------
	// choose_type / choose_creature_type_typed — "choose a creature
	// type." Stores the choice on the source permanent so "of the chosen
	// type" readers can consult it (#1123). See chosen_creature_type.go.
	// -----------------------------------------------------------------
	case "pay_mana_typed":
		// "you may pay {N}" — see reflexive_follow.go.
		resolvePayManaTyped(gs, src, e)

	case "energy_pay":
		// "you may pay {E}{E}" — see reflexive_follow.go.
		resolveEnergyPay(gs, src, e)
	case "end_the_turn":
		// CR 724.1 — see end_the_turn.go.
		EndTheTurn(gs, controllerSeat(src), src)

	case "choose_card_name_typed":
		// "choose a [nonland] card name" — see chosen_card_name.go.
		resolveChooseCardName(gs, src)
	case "lose_half_life":
		// "that player loses half their life, rounded up|down" — the
		// damaged player comes from the trigger's event context.
		if !resolveLoseHalfLife(gs, src, e) {
			resolveModificationGap(gs, src, e)
		}

	case "counters_var_on_this":
		// "put that many +1/+1 counters on this creature".
		if !resolveCountersVarOnThis(gs, src) {
			resolveModificationGap(gs, src, e)
		}

	case "energy_gain":
		// "you get N {E}" / "you get that many {E}".
		if !resolveEnergyGain(gs, src, e) {
			resolveModificationGap(gs, src, e)
		}

	case "choose":
		// "choose a color [other than X]" — see chosen_color.go. The other
		// `choose` forms (faction / card type / number / direction) have no
		// reader yet and stay visible as gaps.
		if strings.EqualFold(modArgString(e.Args, 0), "color") {
			resolveChooseColor(gs, src)
		} else if strings.EqualFold(modArgString(e.Args, 0), "type") && strings.EqualFold(modArgString(e.Args, 1), "card") {
			resolveChooseCardType(gs, src) // chosen_card_type.go
		} else if strings.EqualFold(modArgString(e.Args, 0), "type") && strings.EqualFold(modArgString(e.Args, 1), "creature") {
			resolveChooseCreatureType(gs, src)
		} else {
			resolveModificationGap(gs, src, e)
		}

	case "may_pay_amount":
		// "you may pay {X}" — see reflexive_follow.go.
		resolveMayPayAmount(gs, src)

	case "choose_type", "choose_creature_type_typed":
		resolveChooseCreatureType(gs, src)

	// library_tuck — "put target card from a graveyard on the bottom of its
	// owner's library". See library_tuck.go.
	case "library_tuck":
		if !resolveLibraryTuck(gs, src) {
			resolveModificationGap(gs, src, e)
		}

	// may_play_exiled / play_exiled_cards — "you may play that card this
	// turn" after an exile clause. See may_play_exiled.go.
	// #1190 — the bare "… for as long as they remain exiled" permission
	// statics (look_at_and_play_those, play_lands_cast_spells_from,
	// while_exiled_rider, for_each_rider), carried as their raw sentence
	// by continuation_statics.go / spell_body_sentences.go.
	case "remains_exiled_grant":
		grantRemainsExiled(gs, src, modArgString(e.Args, 0))

	case "may_play_exiled", "play_exiled_cards":
		if !resolveMayPlayExiled(gs, src, modArgString(e.Args, 0)) {
			resolveModificationGap(gs, src, e)
		}

	// emblem_typed — "you get an emblem with '…'" (CR 114). See emblems.go.
	case "emblem_typed":
		if !CreateEmblem(gs, controllerSeat(src), sourceName(src), modArgString(e.Args, 0)) {
			resolveModificationGap(gs, src, e)
		}

	// modal_header_typed — "choose one / up to N —" with bulleted modes.
	// See modal_header.go.
	case "modal_header_typed":
		if !resolveModalHeader(gs, src, e) {
			resolveModificationGap(gs, src, e)
		}

	// manifest_typed — "manifest the top [N] card(s) of your library"
	// (Sultai Emissary, Mastery of the Unseen, Temur War Shaman …). Had no
	// case; ApplyManifestTop is the CR 701.40 primitive.
	case "manifest_typed":
		n := 1
		if len(e.Args) > 0 {
			if v, ok := asIntLayer(e.Args[0]); ok && v > 0 {
				n = v
			}
		}
		ApplyManifestTop(gs, controllerSeat(src), n)

	// swap_pt_typed — "switch [this creature's | target creature's] power
	// and toughness until end of turn" (Aquamoeba, Merfolk Thaumaturgist,
	// Twisted Image …). Routes through the existing 7e switch.
	case "swap_pt_typed":
		if !resolveSwapPTTyped(gs, src) {
			resolveModificationGap(gs, src, e)
		}

	// -----------------------------------------------------------------
	// attach_pronoun_to (49) — "attach it to target creature." Aura/
	// equipment snap. Structural; log event.
	// -----------------------------------------------------------------
	case "attach_pronoun_to":
		// "Attach it to target creature." — same aura/equipment attachment
		// logic as attach_aura_target_creature. Set AttachedTo on the source.
		apTargetName := ""
		if src != nil {
			targets := pickTargetFromModArgs(gs, src, e.Args)
			for _, t := range targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src {
					src.AttachedTo = t.Permanent
					if t.Permanent.Card != nil {
						apTargetName = t.Permanent.Card.DisplayName()
					}
					break
				}
			}
			// Fallback: pick any friendly creature.
			if src.AttachedTo == nil {
				apSeat := controllerSeat(src)
				if apSeat >= 0 && apSeat < len(gs.Seats) {
					for _, p := range gs.Seats[apSeat].Battlefield {
						if p != nil && p != src && p.IsCreature() {
							src.AttachedTo = p
							if p.Card != nil {
								apTargetName = p.Card.DisplayName()
							}
							break
						}
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "attach_pronoun_to",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"attached_to": apTargetName,
				"args":        e.Args,
			},
		})

	// -----------------------------------------------------------------
	// type_change (36) — type-changing effect. "becomes a [type]."
	// Apply the type change to the source permanent.
	// -----------------------------------------------------------------
	case priorActionTailKind:
		resolvePriorActionTail(gs, src, e)

	case "type_change":
		// Every type_change the exporter writes carries a whole clause
		// ("this creature becomes a Human Warrior with base power and
		// toughness 3/3", "or becomes the target of a spell, create a
		// Treasure token"), which used to be appended to the source's type
		// list as one junk "type". A clause goes to the shared text
		// resolver (type_change_text.go); only a bare type word is added.
		if text := modArgString(e.Args, 0); strings.Contains(strings.TrimSpace(text), " ") {
			resolved := resolveTypeChangeText(gs, src, text)
			gs.LogEvent(Event{
				Kind:   "type_change",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"args":     e.Args,
					"resolved": resolved,
				},
			})
			return
		}
		if src != nil && len(e.Args) > 0 {
			if newType, ok := e.Args[0].(string); ok && newType != "" {
				// Check if the type already exists.
				found := false
				for _, t := range src.Card.Types {
					if strings.EqualFold(t, newType) {
						found = true
						break
					}
				}
				if !found {
					src.Card.Types = append(src.Card.Types, strings.ToLower(newType))
				}
				gs.InvalidateCharacteristicsCache()
			}
		}
		gs.LogEvent(Event{
			Kind:   "type_change",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	// -----------------------------------------------------------------
	// monstrosity (34) — CR §701.31. "monstrosity N" — if this creature
	// isn't monstrous, put N +1/+1 counters on it and it becomes
	// monstrous.
	// -----------------------------------------------------------------
	case "monstrosity":
		if src != nil && src.IsCreature() {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			if src.Flags["monstrous"] == 0 {
				n := 1
				if len(e.Args) > 0 {
					if v, ok := asInt(e.Args[0]); ok && v > 0 {
						n = v
					}
				}
				// CR §701.31 — the N +1/+1 counters go through the §616
				// would_put_counter chain so doublers (Doubling Season,
				// Hardened Scales, Vorinclex) apply. Raw AddCounter bypassed them.
				if mv, cancelled := FirePutCounterEvent(gs, src, "+1/+1", n, src); !cancelled && mv > 0 {
					src.AddCounter("+1/+1", mv)
				}
				src.Flags["monstrous"] = 1
				gs.InvalidateCharacteristicsCache()
				gs.LogEvent(Event{
					Kind:   "monstrosity",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Amount: n,
					Details: map[string]interface{}{
						"rule": "701.37",
					},
				})
				// CR §701.31c — "When this creature becomes monstrous" triggers
				// fire once on the status flip (becomes_monstrous → monstrous
				// alias). The status change is independent of the counters, so
				// fire regardless of any counter replacement.
				FireCardTrigger(gs, "monstrous", map[string]interface{}{
					"seat": controllerSeat(src),
					"perm": src,
					"card": src.Card,
					"n":    n,
				})
			}
		}

	// -----------------------------------------------------------------
	// unblockable_self (32) — "this creature can't be blocked." Set a
	// flag so the combat system respects the restriction.
	// -----------------------------------------------------------------
	case "unblockable_self":
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["unblockable"] = 1
			gs.LogEvent(Event{
				Kind:   "unblockable",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
			})
		}

	// -----------------------------------------------------------------
	// until_duration_effect (30) — "until end of turn" / "until your
	// next turn" duration wrapper. Args[0] is the raw text like
	// "until end of turn, target creature gets +2/+2". Parse out the
	// duration and attempt to resolve the sub-effect via residual text.
	// -----------------------------------------------------------------
	case "until_duration_effect":
		udeRaw := modArgString(e.Args, 0)
		udeResolved := resolveAttackTaxUntilNextTurn(gs, src, udeRaw)
		if udeRaw != "" && !udeResolved {
			// Strip the duration prefix to get the effect body.
			udeBody := udeRaw
			for _, prefix := range []string{
				"until end of turn, ",
				"until end of turn ",
				"until your next turn, ",
				"until your next turn ",
				"until your next upkeep, ",
				"until your next upkeep ",
			} {
				if strings.HasPrefix(strings.ToLower(udeBody), prefix) {
					udeBody = udeBody[len(prefix):]
					break
				}
			}
			udeResolved = resolveResidualByText(gs, src, udeBody)
		}
		// Also try any typed Effect args.
		if !udeResolved {
			for _, arg := range e.Args {
				if eff, ok := arg.(gameast.Effect); ok {
					ResolveEffect(gs, src, eff)
					udeResolved = true
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "until_duration_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":      udeRaw,
				"resolved": udeResolved,
			},
		})

	// -----------------------------------------------------------------
	// creatures_gain_keyword_eot (30 cards) — "creatures you control gain
	// <kw>[, <kw>, and <kw>] until end of turn" (Flawless Maneuver,
	// Akroma's Will, Unbreakable Formation, Leonardo, the Balance ...).
	// Fell to the default (parser_gap, nothing granted). Every corpus use
	// is "creatures you control"; the grant rides GrantedAbilities, which
	// the cleanup sweep clears (until end of turn). Args that are not a
	// plain grantable keyword ("that ability", "protection from ...") are
	// skipped rather than guessed.
	// -----------------------------------------------------------------
	case "creatures_gain_keyword_eot":
		ckSeat := controllerSeat(src)
		var ckKws []string
		for _, a := range e.Args {
			if kw, ok := a.(string); ok {
				kw = strings.ToLower(strings.TrimSpace(kw))
				// "protection from each color" / "from <color>" (Akroma's
				// Will; tape r7 g601 #2018 granted only lifelink and
				// indestructible): the granted keyword is read back by
				// protectionProfileGS through the effective keywords.
				if grantableKeywordVocab[kw] || strings.HasPrefix(kw, "protection from ") {
					ckKws = append(ckKws, kw)
				}
			}
		}
		ckGranted := 0
		if ckSeat >= 0 && ckSeat < len(gs.Seats) && gs.Seats[ckSeat] != nil && len(ckKws) > 0 {
			for _, p := range gs.Seats[ckSeat].Battlefield {
				if p == nil || !gs.IsCreatureOf(p) {
					continue
				}
				p.GrantedAbilities = append(p.GrantedAbilities, ckKws...)
				ckGranted++
			}
			gs.InvalidateCharacteristicsCache()
		}
		gs.LogEvent(Event{
			Kind:   "grant_ability",
			Seat:   ckSeat,
			Source: sourceName(src),
			Amount: ckGranted,
			Details: map[string]interface{}{
				"keywords": ckKws,
				"scope":    "creatures_you_control",
				"duration": "until_end_of_turn",
			},
		})

	// -----------------------------------------------------------------
	// cant_gain_life_typed — "[your opponents | players] can't gain life
	// this turn" (Roiling Vortex's {R} ability). Stamps a turn-keyed seat
	// flag GainLife consults, so it expires on its own at end of turn.
	// -----------------------------------------------------------------
	case "cant_gain_life_typed":
		cgSeat := controllerSeat(src)
		cgWho := strings.ToLower(modArgString(e.Args, 0))
		var cgSeats []int
		for i, st := range gs.Seats {
			if st == nil || st.Lost {
				continue
			}
			switch {
			case strings.HasPrefix(cgWho, "opponent"):
				if i == cgSeat {
					continue
				}
			case cgWho == "you":
				if i != cgSeat {
					continue
				}
			}
			if st.Flags == nil {
				st.Flags = map[string]int{}
			}
			st.Flags[flagCantGainLifeTurn] = gs.Turn + 1
			cgSeats = append(cgSeats, i)
		}
		gs.LogEvent(Event{
			Kind:   "cant_gain_life",
			Seat:   cgSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"seats":    cgSeats,
				"duration": "this_turn",
			},
		})

	// -----------------------------------------------------------------
	// may_pay_generic (27) — "you may pay {N}" clause. Log as
	// structured event; policy agent decides whether to pay.
	// -----------------------------------------------------------------
	case "may_pay_generic":
		// "You may pay {N}" choice effects. GreedyHat policy: pay the cost
		// if we can afford it (mana pool >= cost), then resolve the
		// associated effect from args.
		mpgCost := modArgInt(e.Args, 0)
		mpgSeat := controllerSeat(src)
		mpgPaid := false
		if mpgSeat >= 0 && mpgSeat < len(gs.Seats) {
			if gs.Seats[mpgSeat].ManaPool >= mpgCost {
				gs.Seats[mpgSeat].ManaPool -= mpgCost
				mpgPaid = true
				// Resolve the effect (args may contain Effect or raw text).
				for _, arg := range e.Args {
					if eff, ok := arg.(gameast.Effect); ok {
						ResolveEffect(gs, src, eff)
					}
				}
				if len(e.Args) > 1 {
					raw := modArgString(e.Args, 1)
					if raw != "" {
						resolveResidualByText(gs, src, raw)
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "may_pay_generic",
			Seat:   mpgSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"cost": mpgCost,
				"paid": mpgPaid,
				"args": e.Args,
			},
		})

	// -----------------------------------------------------------------
	// keyword_action (25) — generic keyword action that the parser
	// captured but didn't map to a specific handler. Args[0] is the
	// raw text like "scry 2", "surveil 1", "investigate", "explore",
	// "mill 3", etc. Map common keyword actions to concrete effects.
	// -----------------------------------------------------------------
	case "keyword_action":
		kaRaw := strings.ToLower(modArgString(e.Args, 0))
		kaResolved := false
		kaSeat := controllerSeat(src)
		if kaSeat < 0 {
			kaSeat = 0
		}
		// Extract a trailing count (e.g. "scry 2" -> count=2).
		kaCount := 1
		if m := reKeywordActionCount.FindStringSubmatch(kaRaw); m != nil {
			if v, err := strconv.Atoi(m[1]); err == nil && v > 0 {
				kaCount = v
			}
		}
		switch {
		case strings.HasPrefix(kaRaw, "scry"):
			ResolveEffect(gs, src, &gameast.Scry{Count: *gameast.NumInt(kaCount)})
			kaResolved = true
		case strings.HasPrefix(kaRaw, "surveil"):
			ResolveEffect(gs, src, &gameast.Surveil{Count: *gameast.NumInt(kaCount)})
			kaResolved = true
		case strings.HasPrefix(kaRaw, "investigate"):
			for i := 0; i < kaCount; i++ {
				CreateClueToken(gs, kaSeat)
			}
			kaResolved = true
		case strings.HasPrefix(kaRaw, "explore"):
			// CR §701.40: delegate to PerformExplore (which does the
			// reveal-top / land-to-hand / +1/+1 counter dance). The
			// keyword_action path was previously a draw-one stub that
			// produced the wrong observable for proliferate/explore
			// archetypes (Wildgrowth Walker, Huatli's Raptor, etc.).
			if src != nil && src.IsCreature() {
				PerformExplore(gs, src)
				kaResolved = true
			} else {
				// No creature to explore on — leave kaResolved=false so
				// the residual-text fallback can pick it up if needed.
				gs.LogEvent(Event{
					Kind:   "explore_no_creature",
					Seat:   kaSeat,
					Source: sourceName(src),
				})
			}
		case strings.HasPrefix(kaRaw, "mill"):
			kaResolved = resolveStandaloneMill(gs, src, kaRaw)
		case strings.HasPrefix(kaRaw, "proliferate"):
			// CR §701.34: delegate to the canonical "proliferate"
			// resolver above (which already walks every perm's full
			// counter set with the GreedyHat opponent-counter policy
			// and dispatches the post-proliferate trigger). The
			// keyword_action path only reaches here when the parser
			// emitted proliferate as a raw keyword string rather than
			// a structured ModKind; route both shapes through one
			// implementation so they stay in lockstep.
			ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "proliferate"})
			kaResolved = true
		case strings.HasPrefix(kaRaw, "connive"):
			// CR §701.50: connive N — draw N, then discard N. Put a +1/+1
			// counter on this permanent for EACH NONLAND discarded. Delegate
			// to the canonical Connive resolver (keywords_batch.go) — the old
			// inline body milled the library (wrong zone), ignored N (always 1),
			// and added the +1/+1 UNCONDITIONALLY rather than only on a nonland
			// discard. Mirrors how the proliferate keyword_action arm routes to
			// its canonical resolver.
			n := kaCount
			if n < 1 {
				n = 1
			}
			Connive(gs, src, n)
			kaResolved = true
		case strings.HasPrefix(kaRaw, "venture"):
			// Dungeon mechanic — log only, dungeon state not modeled.
			kaResolved = false
		case strings.HasPrefix(kaRaw, "discover"):
			// CR §701.55-ish: exile cards from top of library until you hit
			// one with MV <= N, then cast or put to hand. MVP: draw one.
			gs.drawOne(kaSeat)
			kaResolved = true
		case strings.HasPrefix(kaRaw, "adapt"):
			// Adapt N — already has its own case above, but might arrive
			// via keyword_action too. Apply if no +1/+1 counters.
			if src != nil && src.IsCreature() {
				if src.Counters == nil || src.Counters["+1/+1"] == 0 {
					src.AddCounter("+1/+1", kaCount)
					gs.InvalidateCharacteristicsCache()
				}
			}
			kaResolved = true
		case strings.HasPrefix(kaRaw, "bolster"):
			// Bolster N — put N +1/+1 counters on the creature you control
			// with the least toughness.
			if kaSeat >= 0 && kaSeat < len(gs.Seats) {
				var weakest *Permanent
				for _, p := range gs.Seats[kaSeat].Battlefield {
					if p == nil || !p.IsCreature() {
						continue
					}
					if weakest == nil || p.Toughness() < weakest.Toughness() {
						weakest = p
					}
				}
				if weakest != nil {
					weakest.AddCounter("+1/+1", kaCount)
					gs.InvalidateCharacteristicsCache()
				}
			}
			kaResolved = true
		case strings.HasPrefix(kaRaw, "populate"):
			// CR §701.36 — delegate to the canonical "populate" ModKind
			// resolver, which picks the strongest creature token the
			// controller owns and mints a copy with the standard ETB
			// cascade (GreedyHat policy). The keyword_action path only
			// reaches here when the parser emitted populate as a raw
			// keyword string rather than a structured ModKind.
			ResolveEffect(gs, src, &gameast.ModificationEffect{ModKind: "populate"})
			kaResolved = true
		case strings.HasPrefix(kaRaw, "amass"):
			// CR §701.44: create an Army token or put +1/+1 counters on
			// one you already control. MVP: create a 0/0 token and add
			// N +1/+1 counters.
			// CR §701.43 — route through the canonical Amass primitive
			// (black 0/0 Zombie Army token if none, same-Army growth, doubler
			// chain). The prior inline path created a colorless token whose
			// Card.Types lacked "army"/the subtype and bypassed +1/+1 doublers.
			sub := "zombie"
			if f := strings.Fields(kaRaw); len(f) >= 3 {
				// "amass orcs 2": the named Army subtype.
				sub = strings.TrimSuffix(f[1], "s")
			}
			Amass(gs, kaSeat, kaCount, sub)
			kaResolved = true
		case strings.HasPrefix(kaRaw, "manifest"):
			// CR 701.40a "manifest the top [N] card(s) of your library".
			n := 1
			if m := reManifestCount.FindStringSubmatch(kaRaw); m != nil {
				if v, ok := wordToInt(m[1]); ok {
					n = v
				}
			}
			for i := 0; i < n; i++ {
				manifestTopOfLibrary(gs, kaSeat)
			}
			kaResolved = true
		default:
			// Fall back to text-based residual dispatch.
			kaResolved = resolveResidualByText(gs, src, modArgString(e.Args, 0))
		}
		gs.LogEvent(Event{
			Kind:   "keyword_action",
			Seat:   kaSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"action":   modArgString(e.Args, 0),
				"resolved": kaResolved,
			},
		})

	// -----------------------------------------------------------------
	// adapt (24) — CR §701.43. "adapt N" — if this creature has no
	// +1/+1 counters on it, put N +1/+1 counters on it.
	// -----------------------------------------------------------------
	case "adapt":
		if src != nil && src.IsCreature() {
			// CR §701.43 — adapt only if the creature has NO +1/+1 counters
			// (other counter kinds don't block it).
			if src.Counters == nil || src.Counters["+1/+1"] == 0 {
				n := 1
				if len(e.Args) > 0 {
					if v, ok := asInt(e.Args[0]); ok && v > 0 {
						n = v
					}
				}
				// §616 would_put_counter chain so +1/+1 doublers apply
				// (raw AddCounter bypassed them).
				if mv, cancelled := FirePutCounterEvent(gs, src, "+1/+1", n, src); !cancelled && mv > 0 {
					src.AddCounter("+1/+1", mv)
				}
				gs.InvalidateCharacteristicsCache()
				gs.LogEvent(Event{
					Kind:   "adapt",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Amount: n,
					Details: map[string]interface{}{
						"rule": "701.46",
					},
				})
			}
		}

	// -----------------------------------------------------------------
	// draft_from_spellbook (22) — Arena/Alchemy digital-only mechanic.
	// Intentional no-op: not relevant for paper MTG simulation.
	// Spellbooks are curated card pools that don't exist in tabletop.
	// -----------------------------------------------------------------
	case "draft_from_spellbook":
		// Intentional no-op — digital-only Alchemy mechanic (Arena).
		gs.LogEvent(Event{
			Kind:   "draft_from_spellbook",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"skipped": "digital_only",
			},
		})

	// -----------------------------------------------------------------
	// life_effect (21) — life gain/loss effect. Args may carry direction
	// and amount as a structured int (Args[0]=±N), or as raw text the
	// parser couldn't decompose ("you lose 2 life unless you control
	// another Pirate", "you lose 1 life", "target opponent gains 3 life").
	// MVP: try structured first, then extract the magnitude + direction
	// from the raw text. The "unless/if" gating is intentionally ignored
	// here — for engine purposes we fire the life change; per-card
	// scaffolds (or higher-level conditionals) gate it where required.
	// -----------------------------------------------------------------
	case "life_effect":
		seat := controllerSeat(src)
		n := 0
		// 1) Structured int form (legacy / well-parsed clauses).
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok {
				n = v
			}
		}
		// 2) Text fallback: scan Args for "lose N life" / "gain N life".
		//    Many Modification(kind="life_effect") clauses come through
		//    as a single raw-text Arg because the predicate ("unless you
		//    control...") wasn't structurally extracted. Covers Reaver
		//    Drone, Scourge of Numai, Fathom Fleet Boarder, Lord of
		//    Tresserhorn, and similar conditional-upkeep life drains.
		if n == 0 {
			for _, arg := range e.Args {
				txt, ok := arg.(string)
				if !ok || txt == "" {
					continue
				}
				if delta, found := parseLifeChange(txt); found {
					n = delta
					break
				}
			}
		}
		if seat >= 0 && seat < len(gs.Seats) && n != 0 {
			if n > 0 {
				GainLife(gs, seat, n, sourceName(src))
			} else {
				LoseLife(gs, seat, -n, sourceName(src))
			}
		}

	// -----------------------------------------------------------------
	// roll_die (21) — roll a die (generic, not d20-specific). Args
	// may carry the die size; defaults to d6.
	// -----------------------------------------------------------------
	case "roll_die":
		sides := 6
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok && v > 0 {
				sides = v
			}
		}
		gs.lastDieRoll = rollDieEffect(gs, src, sides)
		// Rolling always happens, so a reflexive "When you do, ..." after
		// "roll a d20" (Ancient Bronze Dragon, Ancient Brass Dragon) fires
		// (CR 603.12).
		reportEffectOutcome(gs, true)

	// Fact or Fiction piles (pile_split.go).
	case "opp_separates_piles":
		gs.pileMode = pileModeOpponentSplits
	case "opp_choose":
		if modArgString(e.Args, 0) == "pile" {
			gs.pileMode = pileModeOpponentChooses
			break
		}
		logUnhandledModification(gs, src, e)
	case "pile_split_distribution":
		if !resolvePileSplitDistribution(gs, src, e) {
			gs.LogEvent(Event{
				Kind:   "parser_gap",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"snippet": "pile_split_distribution",
					"reason":  "unresolved_pile_split",
				},
			})
		}

	// roll_table — a d20 result table folded together by the loader
	// (astload/roll_table.go, #1428).
	case "roll_table":
		resolveRollTable(gs, src, e)

	// -----------------------------------------------------------------
	// for_each_scaling (19) — "for each X" scaling modifier. Structural
	// metadata; log for downstream scaling resolution.
	// -----------------------------------------------------------------
	case "for_each_scaling":
		// The exporter keeps a trigger's "for the first time each turn"
		// condition in front of the effect (Aurelia: "for the first time
		// each turn, untap all creatures you control"); the trigger gate
		// has already applied it (combat.go), so run the effect.
		if rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(modArgString(e.Args, 0))), "for the first time each turn, "); ok {
			if resolveResidualByText(gs, src, rest) {
				return
			}
		}
		// "For each X" scaling modifier — count relevant permanents and
		// apply a scaled effect. Args[0] is typically the thing to count,
		// Args[1] may be the effect to scale.
		seat := controllerSeat(src)
		count := 0
		countWhat := strings.ToLower(modArgString(e.Args, 0))
		if seat >= 0 && seat < len(gs.Seats) {
			// Count matching permanents on our battlefield.
			for _, p := range gs.Seats[seat].Battlefield {
				if p == nil {
					continue
				}
				if containsIgnoreCase(countWhat, "creature") && p.IsCreature() {
					count++
				} else if containsIgnoreCase(countWhat, "artifact") && p.IsArtifact() {
					count++
				} else if containsIgnoreCase(countWhat, "enchantment") && p.IsEnchantment() {
					count++
				} else if containsIgnoreCase(countWhat, "land") && p.IsLand() {
					count++
				} else if countWhat == "" {
					// No filter specified — count all permanents.
					count++
				}
			}
			// Extract multiplier from args if present.
			multiplier := 1
			if len(e.Args) > 1 {
				if m, ok := asInt(e.Args[1]); ok && m > 0 {
					multiplier = m
				}
			}
			scaledAmount := count * multiplier
			// Apply scaled damage to an opponent as the default effect.
			if scaledAmount > 0 {
				opps := gs.Opponents(seat)
				if len(opps) > 0 {
					opp := opps[0]
					DealDamage(gs, opp, scaledAmount, sourceName(src))
					// §702.179 — for_each scaling damage from a
					// player's source advances that player's speed
					// (once-per-turn gated).
					SpeedDamageReporter(gs, controllerSeat(src))
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "for_each_scaling",
			Seat:   seat,
			Source: sourceName(src),
			Amount: count,
			Details: map[string]interface{}{
				"count_what": countWhat,
				"args":       e.Args,
			},
		})

	// -----------------------------------------------------------------
	// may_play_land_from_hand (18) — "you may play an additional land
	// this turn." Grant the extra land drop permission.
	// -----------------------------------------------------------------
	case "may_play_land_from_hand":
		// "You may play an additional land this turn." One-shot per-turn
		// grant → the "extra_land_drops_oneshot" bucket (same mechanism as
		// the "extra_land_drop" case above; cleared at turn start).
		mplSeat := controllerSeat(src)
		if mplSeat >= 0 && mplSeat < len(gs.Seats) {
			if gs.Seats[mplSeat].Flags == nil {
				gs.Seats[mplSeat].Flags = make(map[string]int)
			}
			gs.Seats[mplSeat].Flags["extra_land_drops_oneshot"]++
		}
		gs.LogEvent(Event{
			Kind:   "extra_land_drop",
			Seat:   mplSeat,
			Source: sourceName(src),
			Amount: 1,
			Details: map[string]interface{}{
				"permission": "play_land_from_hand",
			},
		})

	// -----------------------------------------------------------------
	// copy_pronoun (17) — "copy it" pronoun reference. Structural
	// reference; log for copy-resolution pipeline.
	// -----------------------------------------------------------------
	case "copy_pronoun":
		// "Copy it" / "copy that permanent" — create a token copy of the
		// referenced permanent/spell. Delegate to CopySpell for spell copies;
		// for permanent copies, create a token copy of the source.
		cpSeat := controllerSeat(src)
		if src != nil && src.Card != nil && cpSeat >= 0 && cpSeat < len(gs.Seats) {
			// Create a token copy of the source permanent. InstanceID
			// gap-walk: route through MintTokenAsCopyOf (mirrors
			// resolveCopyPermanent's §707.10f path) so the token gets a
			// fresh TK-provenance ID and a faithful full-characteristic
			// copy. The prior bare &Card{} left the InstanceID unminted and
			// copied only Name/P/T/Types/Colors/CMC — dropping abilities,
			// keywords and subtypes from the copy.
			tokenCard := MintTokenAsCopyOf(gs, src.Card, cpSeat, currentMintEnablerID(gs))
			if tokenCard == nil {
				tokenCard = src.Card.DeepCopy()
				tokenCard.Owner = cpSeat
			}
			copyPerm := &Permanent{
				Card:          tokenCard,
				Controller:    cpSeat,
				Owner:         cpSeat,
				SummoningSick: true,
				Timestamp:     gs.NextTimestamp(),
				Counters:      map[string]int{},
				Flags:         map[string]int{},
			}
			gs.Seats[cpSeat].Battlefield = append(gs.Seats[cpSeat].Battlefield, copyPerm)
			RegisterReplacementsForPermanent(gs, copyPerm)
			FirePermanentETBTriggers(gs, copyPerm)
		} else {
			// Fallback: delegate to CopySpell for spell-on-stack copies.
			ResolveEffect(gs, src, &gameast.CopySpell{})
		}
		gs.LogEvent(Event{
			Kind:   "copy_pronoun",
			Seat:   cpSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	// -----------------------------------------------------------------
	// earthbend (16) — Alchemy/digital-only supplemental mechanic.
	// Intentional no-op: not relevant for paper MTG simulation.
	// Earthbend modifies basic land types in ways specific to Arena.
	// -----------------------------------------------------------------
	case "earthbend":
		// Intentional no-op — digital-only Alchemy mechanic (Arena).
		gs.LogEvent(Event{
			Kind:   "earthbend",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"skipped": "digital_only",
			},
		})

	// -----------------------------------------------------------------
	// exile_effect (15) — exile a card or permanent. Dispatch to the
	// Exile effect resolver.
	// -----------------------------------------------------------------
	case "exile_effect":
		// "Exile the rest" names the cards a "look at ... put one into
		// your hand" left (residual_any_number.go); it never means "exile
		// some permanent".
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(modArgString(e.Args, 0)), "."), "exile the rest") {
			exileLookRest(gs, src)
			break
		}
		ResolveEffect(gs, src, &gameast.Exile{})
		gs.LogEvent(Event{
			Kind:   "exile_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	// -----------------------------------------------------------------
	// attach_effect (15) — attach equipment/aura to a target. Log
	// structured event (actual attachment is handled by the layer
	// system for auras/equipment).
	// -----------------------------------------------------------------
	case "attach_effect":
		// Attach equipment/aura to a target. Same pattern as attach_pronoun_to:
		// set AttachedTo on the source permanent.
		aeTargetName := ""
		if src != nil {
			targets := pickTargetFromModArgs(gs, src, e.Args)
			for _, t := range targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src {
					src.AttachedTo = t.Permanent
					if t.Permanent.Card != nil {
						aeTargetName = t.Permanent.Card.DisplayName()
					}
					break
				}
			}
			if src.AttachedTo == nil {
				aeSeat := controllerSeat(src)
				if aeSeat >= 0 && aeSeat < len(gs.Seats) {
					for _, p := range gs.Seats[aeSeat].Battlefield {
						if p != nil && p != src && p.IsCreature() {
							src.AttachedTo = p
							if p.Card != nil {
								aeTargetName = p.Card.DisplayName()
							}
							break
						}
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "attach_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"attached_to": aeTargetName,
				"args":        e.Args,
			},
		})

	// -----------------------------------------------------------------
	// choose_opponent (14) — "choose an opponent." Pick a random
	// opponent for downstream effects.
	// -----------------------------------------------------------------
	case "choose_opponent":
		seat := controllerSeat(src)
		chosenOpp := -1
		if seat >= 0 {
			opps := gs.Opponents(seat)
			if len(opps) > 0 {
				chosenOpp = opps[0]
				if gs.Rng != nil {
					chosenOpp = opps[gs.Rng.Intn(len(opps))]
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "choose_opponent",
			Seat:   seat,
			Source: sourceName(src),
			Target: chosenOpp,
		})

	// -----------------------------------------------------------------
	// damage_effect (13) — deal damage. Dispatch to the Damage effect
	// resolver with amount from args.
	// -----------------------------------------------------------------
	case "damage_effect":
		// A sentence the exporter left as text ("it assigns no combat
		// damage this turn and defending player loses 4 life", "it deals
		// 5 damage divided as you choose among any number of targets")
		// resolves through the text matcher when it claims it; before,
		// every such node dealt 1 damage to a default target.
		if txt := modArgString(e.Args, 0); txt != "" && resolveResidualByText(gs, src, txt) {
			break
		}
		n := 1
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok && v > 0 {
				n = v
			}
		}
		ResolveEffect(gs, src, &gameast.Damage{Amount: *gameast.NumInt(n)})

	// -----------------------------------------------------------------
	// discover (12) — CR §701.55 (MOM). "discover N" — exile cards
	// from the top of your library until you exile a nonland card with
	// mana value N or less, then cast it or put it into your hand.
	// MVP: log the event (full implementation requires stack + casting).
	// -----------------------------------------------------------------
	case "discover":
		// CR §701.55 (LCI) — "Discover N": exile cards from the top of
		// your library until you exile a nonland card with mana value N
		// or less. You may cast that card without paying its mana cost,
		// or put it into your hand. Put the remaining exiled cards on the
		// bottom of your library in a random order.
		discN := 0
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok {
				discN = v
			}
		}
		discSeat := controllerSeat(src)
		discFound := false
		if discSeat >= 0 && discSeat < len(gs.Seats) {
			s := gs.Seats[discSeat]
			var exiled []*Card
			var foundCard *Card
			// Exile cards until we find a nonland with CMC <= N.
			for len(s.Library) > 0 && !discFound {
				top := s.Library[0]
				s.Library = s.Library[1:]
				isLand := false
				if top != nil {
					for _, tp := range top.Types {
						if strings.EqualFold(tp, "land") {
							isLand = true
							break
						}
					}
				}
				if !isLand && top != nil && top.CMC <= discN {
					foundCard = top
					discFound = true
				} else {
					exiled = append(exiled, top)
				}
				// Safety cap to prevent infinite loops on malformed libraries.
				if len(exiled) > 200 {
					break
				}
			}
			// Cast the found card (put into hand — the card was removed from
			// library above, so just add it directly to hand).
			if foundCard != nil {
				// GreedyHat: put into hand (casting from discover requires
				// stack modeling; putting into hand is the fallback).
				s.Hand = append(s.Hand, foundCard)
			}
			// Put remaining exiled cards on the bottom in random order.
			if len(exiled) > 0 {
				if gs.Rng != nil && len(exiled) > 1 {
					gs.Rng.Shuffle(len(exiled), func(i, j int) {
						exiled[i], exiled[j] = exiled[j], exiled[i]
					})
				}
				s.Library = append(s.Library, exiled...)
			}
		}
		gs.LogEvent(Event{
			Kind:   "discover",
			Seat:   discSeat,
			Source: sourceName(src),
			Amount: discN,
			Details: map[string]interface{}{
				"found": discFound,
				"rule":  "701.57",
			},
		})

	// -----------------------------------------------------------------
	// support (11) — "support N" — put a +1/+1 counter on each of up
	// to N target creatures. MVP: distribute counters among our own
	// creatures (GreedyHat policy: buff own board).
	// -----------------------------------------------------------------
	case "support":
		n := 1
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok && v > 0 {
				n = v
			}
		}
		seat := controllerSeat(src)
		distributed := 0
		if seat >= 0 && seat < len(gs.Seats) {
			for _, p := range gs.Seats[seat].Battlefield {
				if distributed >= n {
					break
				}
				if p == nil || !p.IsCreature() || p == src {
					continue
				}
				PutCountersTriggered(gs, p, "+1/+1", 1, src)
				distributed++
			}
			if distributed > 0 {
				gs.InvalidateCharacteristicsCache()
			}
		}
		gs.LogEvent(Event{
			Kind:   "support",
			Seat:   seat,
			Source: sourceName(src),
			Amount: distributed,
		})

	// -----------------------------------------------------------------
	// keyword_grant_loss (11) — "loses [keyword]." Remove the keyword
	// from the permanent by setting a lost_ flag.
	// -----------------------------------------------------------------
	case "keyword_grant_loss":
		if src != nil && len(e.Args) > 0 {
			keyword, _ := e.Args[0].(string)
			if keyword != "" {
				if src.Flags == nil {
					src.Flags = map[string]int{}
				}
				src.Flags["lost_"+keyword] = 1
			}
		}
		gs.LogEvent(Event{
			Kind:   "keyword_grant_loss",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	// -----------------------------------------------------------------
	// return_effect — "return ..." text the exporter could not type.
	// Only a return of a permanent to its owner's hand is a bounce;
	// most of these rows return a card to the BATTLEFIELD ("return this
	// card to the battlefield", Ichorid / Tenacious Dead / Purgatory) or
	// from a graveyard, and the untargeted default bounce used to throw
	// an unrelated creature back to hand for every one of them.
	// -----------------------------------------------------------------
	case "return_effect":
		reText := modArgString(e.Args, 0)
		if resolveBouncePowerOverHand(gs, src, reText) {
			return
		}
		reLow := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(reText)), ".")
		reResolved := true
		switch {
		case returnSelfToHandRE.MatchString(reLow):
			ResolveEffect(gs, src, &gameast.Bounce{Target: gameast.Filter{Base: "self"}})
		case returnIsPermanentToHand(reLow):
			ResolveEffect(gs, src, &gameast.Bounce{})
		default:
			reResolved = reLow != "" && resolveResidualByText(gs, src, reLow)
		}
		gs.LogEvent(Event{
			Kind:   "return_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args":     e.Args,
				"resolved": reResolved,
			},
		})

	// -----------------------------------------------------------------
	// during_phase_effect — "during your [phase]" timing. Args[0] is
	// raw text like "during your upkeep, draw a card". Parse the phase
	// and resolve the sub-effect via residual text if the game is
	// currently in the specified phase. Also handles starting_with_you
	// which is a structural turn-order marker (no-op).
	// -----------------------------------------------------------------
	case "during_phase_effect", "starting_with_you":
		dpeRaw := modArgString(e.Args, 0)
		dpeResolved := false
		if e.ModKind == "during_phase_effect" && dpeRaw != "" {
			dpeLower := strings.ToLower(dpeRaw)
			// Extract the phase and sub-effect from "during your [phase], [effect]"
			dpeBody := ""
			dpePhaseMatch := false
			for _, ph := range []struct{ prefix, phase string }{
				{"during your upkeep, ", "beginning"},
				{"during your upkeep ", "beginning"},
				{"during each player's upkeep, ", "beginning"},
				{"during each player's upkeep ", "beginning"},
				{"during combat, ", "combat"},
				{"during combat ", "combat"},
				{"during your end step, ", "ending"},
				{"during your end step ", "ending"},
				{"during your draw step, ", "beginning"},
				{"during your draw step ", "beginning"},
			} {
				if strings.HasPrefix(dpeLower, ph.prefix) {
					dpeBody = dpeRaw[len(ph.prefix):]
					// Check if we're currently in the matching phase.
					if gs.Phase == ph.phase || ph.phase == "" {
						dpePhaseMatch = true
					}
					break
				}
			}
			// If no phase prefix matched, try resolving the whole text.
			if dpeBody == "" {
				dpeBody = dpeRaw
				dpePhaseMatch = true // no phase constraint extracted
			}
			if dpePhaseMatch && dpeBody != "" {
				dpeResolved = resolveResidualByText(gs, src, dpeBody)
			}
			// Also try any typed Effect args.
			if !dpeResolved {
				for _, arg := range e.Args {
					if eff, ok := arg.(gameast.Effect); ok {
						ResolveEffect(gs, src, eff)
						dpeResolved = true
					}
				}
			}
		}
		// starting_with_you is a structural turn-order marker — no mutation.
		gs.LogEvent(Event{
			Kind:   e.ModKind,
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":      dpeRaw,
				"resolved": dpeResolved,
			},
		})

	// -----------------------------------------------------------------
	// counter_spell_ability (10) — "counter target spell or ability."
	// Dispatch: counter the top item on the stack (same pattern as
	// counter_that_spell_unless_pay but unconditional).
	// -----------------------------------------------------------------
	case "counter_spell_ability":
		// Set flag so downstream handlers know an ability was countered.
		if gs.Flags == nil {
			gs.Flags = map[string]int{}
		}
		gs.Flags["last_ability_countered"] = 1
		// "Counter that spell" on a cast trigger is the spell it
		// triggered on, wherever it now sits; if it has left the stack
		// there is nothing to counter (CR 608.2b).
		if es := resolvingTriggerEventSpell(gs); es != nil {
			onStack := false
			for _, it := range gs.Stack {
				if it == es {
					onStack = true
				}
			}
			if onStack && !es.Countered {
				// "counter it unless that player pays {3}" (Nether Void):
				// the caster decides (counter_unless_trigger.go).
				if paid, handled := offerCounterAbilityUnless(gs, src, modArgString(e.Args, 0), es); handled && paid {
					break
				}
				es.Countered = true
				gs.LogEvent(Event{
					Kind:   "counter_spell",
					Source: sourceName(src),
					Target: es.Controller,
					Details: map[string]interface{}{
						"target_id": es.ID,
						"mode":      "that_spell",
					},
				})
			} else {
				gs.LogEvent(Event{Kind: "counter_spell_fizzle", Source: sourceName(src)})
			}
			break
		}
		if len(gs.Stack) > 0 {
			top := gs.Stack[len(gs.Stack)-1]
			top.Countered = true
			gs.LogEvent(Event{
				Kind:   "counter_spell",
				Source: sourceName(src),
				Target: top.Controller,
				Details: map[string]interface{}{
					"target_id": top.ID,
					"mode":      "unconditional",
				},
			})
		} else {
			gs.LogEvent(Event{
				Kind:   "counter_spell_fizzle",
				Source: sourceName(src),
			})
		}

	// -----------------------------------------------------------------
	// force_block_self (10) — "target creature must block this creature
	// if able." Set a flag on target creature.
	// -----------------------------------------------------------------
	case "force_block_self":
		// Mark the source as "must be blocked" — combat AI should force
		// an opponent creature to block it if able (CR §509.1c).
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["must_be_blocked"] = 1
		}
		targets := pickCreatureTargets(gs, src, true)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				if t.Permanent.Flags == nil {
					t.Permanent.Flags = map[string]int{}
				}
				t.Permanent.Flags["must_block"] = 1
				gs.LogEvent(Event{
					Kind:   "force_block",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
					Details: map[string]interface{}{
						"target_card": t.Permanent.Card.DisplayName(),
						"must_block":  sourceName(src),
					},
				})
			}
		}

	// =================================================================
	// Wave 3 — Remaining undispatched ModKinds for 100% coverage.
	// Grouped by semantic category. All emit structured log events.
	// =================================================================

	case "tap_or_untap", "tap_untap_effect":
		// CR §701.21 — "tap or untap target permanent." Simulation heuristic:
		// untap is almost always more valuable than tapping, so default to
		// untapping the source permanent.
		if src != nil {
			src.Tapped = false
		}
		gs.LogEvent(Event{
			Kind:   "tap_untap",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"mod_kind": e.ModKind,
				"args":     e.Args,
				"action":   "untap",
			},
		})

	case "self_enters_tapped", "enters_tapped":
		// CR §614.1d — replacement effect: the permanent enters the
		// battlefield tapped instead of untapped. Set the flag so other
		// ETB replacement handlers can see it, and tap the permanent.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["enters_tapped"] = 1
			src.Tapped = true
		}
		gs.LogEvent(Event{
			Kind:   "enters_tapped",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "choose_effect", "choose_player", "you_choose_nonland_card":
		// Simulation auto-choice: pick first available option.
		chosenOption := "first"
		seat := controllerSeat(src)
		if e.ModKind == "choose_player" {
			// "As this enters, choose a player" (True-Name Nemesis): the
			// opponent with the most creature power, remembered on the
			// permanent (chosen_player.go).
			if opp := chooseThreateningOpponent(gs, seat); opp >= 0 {
				chosenOption = fmt.Sprintf("seat_%d", opp)
				setChosenPlayer(src, opp)
			}
		} else if e.ModKind == "you_choose_nonland_card" {
			// Pick the first nonland card from the target's hand (sim heuristic).
			if seat >= 0 && seat < len(gs.Seats) {
				opps := gs.Opponents(seat)
				for _, opp := range opps {
					for _, c := range gs.Seats[opp].Hand {
						if c != nil {
							isLand := false
							for _, t := range c.Types {
								if t == "land" {
									isLand = true
									break
								}
							}
							if !isLand {
								chosenOption = c.DisplayName()
								break
							}
						}
					}
					if chosenOption != "first" {
						break
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "choice",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
				"args":     e.Args,
				"chosen":   chosenOption,
			},
		})

	case "stat_modification", "switch_pt_self", "switch_pt_target", "switch_pt":
		// CR §613.4c layer 7e — "switch power and toughness" is a CONTINUOUS
		// effect applied in sublayer 7e (LAST, after counters/anthems/pumps),
		// NOT an immediate swap of the printed base P/T. The old code mutated
		// Card.BasePower/BaseToughness directly, which (1) was permanent —
		// ignoring the "until end of turn" duration so the swap never reverted,
		// and (2) swapped the BASE, so a later +X/+Y pump or counter landed on
		// the swapped base and was NOT re-switched (a 3/2 + Inside Out + a
		// +1/+0 anthem must read 2/4, not 3/3). Route through a 7e continuous
		// switch (until end of turn).
		switch e.ModKind {
		case "switch_pt_self":
			if src != nil && src.Card != nil {
				registerPTSwitchUEOT(gs, src)
			}
		case "switch_pt_target", "switch_pt":
			targets := pickTargetFromModArgs(gs, src, e.Args)
			for _, t := range targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent.Card != nil {
					registerPTSwitchUEOT(gs, t.Permanent)
				}
			}
			// Generic switch_pt with no target hint → switch the source.
			if len(targets) == 0 && e.ModKind == "switch_pt" && src != nil && src.Card != nil {
				registerPTSwitchUEOT(gs, src)
			}
		}
		// stat_modification carries its clause as raw text ("creatures you
		// control get +x/+0 until end of turn, where x is the number of
		// opponents you have" — Embereth Skyblazer). It was a log-only stub
		// (#1468); the residual P/T matcher executes the wordings it can
		// decompose and refuses the rest.
		if e.ModKind == "stat_modification" && len(e.Args) > 0 {
			if text, ok := e.Args[0].(string); ok && resolveResidualByText(gs, src, text) {
				break
			}
		}
		gs.LogEvent(Event{
			Kind:   "stat_change",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	case "no_combat_damage_this_turn":
		// "this creature assigns no combat damage this turn": that
		// creature only, not a Fog (assigns_no_combat_damage.go).
		markNoCombatDamage(gs, src, src)

	case "pay_cost_effect", "may_pay_life", "pay_any_amount":
		seat := controllerSeat(src)
		lifePaid := 0
		if e.ModKind == "may_pay_life" {
			if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat].Life > 1 {
				LoseLife(gs, seat, 1, sourceName(src))
				gs.Seats[seat].Turn.LifePaid++
				lifePaid = 1
			}
		} else if e.ModKind == "pay_any_amount" {
			lifePaid = payAnyAmountOfLife(gs, src)
		}
		// pay_cost_effect is generic — no auto-pay for simulation.
		gs.LogEvent(Event{
			Kind:   "pay_cost",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind":  e.ModKind,
				"args":      e.Args,
				"life_paid": lifePaid,
			},
		})

	case "transform_effect", "convert", "flip_creature":
		// CR §712 — toggle the permanent's transformed state. Delegate to
		// TransformPermanent which handles DFC face swapping, timestamp
		// updates, and characteristics cache invalidation. For non-DFC
		// permanents it toggles the Flags["transformed"] counter.
		if src != nil {
			if transformNamesAnotherObject(resolvingAbilityRaw(gs)) {
				gs.LogEvent(Event{Kind: "transform_skipped", Seat: controllerSeat(src), Source: sourceName(src),
					Details: map[string]interface{}{"reason": "transforms_another_object"}})
			} else if src.FrontFaceAST != nil && src.BackFaceAST != nil {
				TransformPermanent(gs, src, e.ModKind)
			} else {
				// Non-DFC: toggle a flag so other handlers can observe.
				if src.Flags == nil {
					src.Flags = map[string]int{}
				}
				if src.Flags["transformed"] != 0 {
					src.Flags["transformed"] = 0
				} else {
					src.Flags["transformed"] = 1
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "transform",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	// attach — Equipment/Aura that attaches itself to a creature on ETB
	// ("When this Equipment enters, attach it to target creature you
	// control"). Filter-aware controller-side + subtype handling lives in
	// modkind_attach.go (the attach_self_to case below mis-routes
	// "you control" filters to an opponent's creature).
	case "attach":
		resolveAttachOnEnter(gs, src, e)

	case "attach_self_to", "attach_to_target", "reattach_aura", "attach_aura_to_creature":
		// Pick a target creature and attach src to it. For auras/equipment
		// the AttachedTo pointer tracks the host permanent.
		targetName := ""
		// #1321 (Pre-War Formalwear: "return target creature card … to the
		// battlefield and attach this Equipment to it"). A bare attach step
		// attaches to the object the preceding step produced; if that step
		// found nothing, there is nothing to attach to. The old default
		// picked an OPPONENT's creature.
		bareAttach := len(e.Args) == 0
		if src != nil && bareAttach && priorActionOutcome(gs) == PriorActionFailed {
			gs.LogEvent(Event{
				Kind:   "attach_skipped",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"sub_kind": e.ModKind,
					"reason":   "prior_step_found_nothing",
				},
			})
			break
		}
		chained := false
		if src != nil && bareAttach {
			if p := chainReferentPermanent(gs); p != nil && p != src && p.IsCreature() {
				src.AttachedTo = p
				chained = true
				if p.Card != nil {
					targetName = p.Card.DisplayName()
				}
			}
		}
		if src != nil && !chained {
			var targets []Target
			if bareAttach {
				targets = pickCreatureTargets(gs, src, false)
			} else {
				targets = pickTargetFromModArgs(gs, src, e.Args)
			}
			for _, t := range targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent != src {
					src.AttachedTo = t.Permanent
					if t.Permanent.Card != nil {
						targetName = t.Permanent.Card.DisplayName()
					}
					break
				}
			}
			// Fallback: pick any friendly creature if mod args didn't resolve.
			if src.AttachedTo == nil {
				seat := controllerSeat(src)
				if seat >= 0 && seat < len(gs.Seats) {
					for _, p := range gs.Seats[seat].Battlefield {
						if p != nil && p != src && p.IsCreature() {
							src.AttachedTo = p
							if p.Card != nil {
								targetName = p.Card.DisplayName()
							}
							break
						}
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "attach",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind":    e.ModKind,
				"args":        e.Args,
				"attached_to": targetName,
			},
		})

	case "cloak":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			s := gs.Seats[seat]
			if len(s.Library) > 0 {
				card := s.Library[0]
				s.Library = s.Library[1:]
				PerformCloak(gs, seat, card)
			}
		}

	case "manifest_dread":
		// Manifest dread looks at the top TWO cards, manifests one and
		// puts the other into the graveyard (keywords_manifest_dread.go);
		// this arm used to do a plain one-card manifest (#1292).
		seat := controllerSeat(src)
		if seat >= 0 {
			ApplyManifestDread(gs, seat, nil)
		}

	case "manifest":
		// CR §701.40 — "manifest the top card of your library": put it
		// onto the battlefield face down as a 2/2 creature. If it's a
		// creature card, it can be turned face up for its mana cost.
		seat := controllerSeat(src)
		manifestTopOfLibrary(gs, seat)
		gs.LogEvent(Event{
			Kind:   "manifest",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
				"rule":     "701.40",
			},
		})

	case "shuffle_pronoun_into_owner_library", "shuffle_self_into_library":
		if src != nil {
			owner := src.Owner
			if owner < 0 || owner >= len(gs.Seats) {
				owner = src.Controller
			}
			// Determine current zone so triggers fire with the right
			// from_zone. Dread's "put into graveyard, shuffle it into
			// owner's library" trigger fires after the card is already
			// in the graveyard, so we must clean up the graveyard (or
			// any other non-library zone) before moving it. Without this
			// the card ends up referenced by both graveyard and library
			// — see CardIdentity invariant violation, 2026-05-08.
			fromZone := "battlefield"
			removed := gs.removePermanent(src)
			if removed {
				gs.UnregisterReplacementsForPermanent(src)
				gs.UnregisterContinuousEffectsForPermanent(src)
				// r60 AttachmentConsistency fix: detach any auras /
				// equipment pointing at src. The shuffle-self-into-
				// library trigger (Dread, Sparkhunter Masticore,
				// Vigor, Worldspine Wurm, etc.) removes src from
				// the battlefield without going through the
				// canonical Destroy/Sacrifice/Exile/Bounce paths
				// that detachAll at the end. Without this call, an
				// aura attached to src (Prison Term, Pacifism, etc.)
				// retains its AttachedTo pointer at a carrier no
				// longer on any battlefield — checkAttachmentConsistency
				// catches that on the next SBA pass.
				detachAll(gs, src)
			} else if src.Card != nil {
				for seatIdx := range gs.Seats {
					seat := gs.Seats[seatIdx]
					if removeFromZone(seat, src.Card, "graveyard") {
						fromZone = "graveyard"
						break
					}
					if removeFromZone(seat, src.Card, "exile") {
						fromZone = "exile"
						break
					}
					if removeFromZone(seat, src.Card, "hand") {
						fromZone = "hand"
						break
					}
				}
			}
			gs.moveToZone(owner, src.Card, "library_bottom")
			shuffleLibrary(gs, owner)
			FireZoneChangeTriggers(gs, src, src.Card, fromZone, "library")
		}
		gs.LogEvent(Event{
			Kind:   "shuffle_into_library",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "remove_effect":
		// "Remove N counters from ..." / "remove all abilities" / etc.
		// Parse args to determine what to remove.
		reRaw := strings.ToLower(modArgString(e.Args, 0))
		reCount := 1
		if len(e.Args) > 1 {
			if n, ok := asInt(e.Args[1]); ok && n > 0 {
				reCount = n
			}
		}
		if src != nil {
			switch {
			case containsIgnoreCase(reRaw, "counter"):
				// Remove counters. Try to identify counter kind.
				counterKind := "+1/+1"
				if containsIgnoreCase(reRaw, "-1/-1") {
					counterKind = "-1/-1"
				} else if containsIgnoreCase(reRaw, "loyalty") {
					counterKind = "loyalty"
				} else if containsIgnoreCase(reRaw, "charge") {
					counterKind = "charge"
				} else if containsIgnoreCase(reRaw, "time") {
					counterKind = "time"
				}
				if src.Counters != nil && src.Counters[counterKind] > 0 {
					removed := reCount
					if removed > src.Counters[counterKind] {
						removed = src.Counters[counterKind]
					}
					src.Counters[counterKind] -= removed
					if src.Counters[counterKind] <= 0 {
						delete(src.Counters, counterKind)
					}
					gs.InvalidateCharacteristicsCache()
				}
			case containsIgnoreCase(reRaw, "all abilities"), containsIgnoreCase(reRaw, "all other abilities"):
				// Remove all granted abilities.
				src.GrantedAbilities = nil
			case containsIgnoreCase(reRaw, "all counters"):
				// Remove all counters from the permanent.
				src.Counters = map[string]int{}
				gs.InvalidateCharacteristicsCache()
			}
		}
		gs.LogEvent(Event{
			Kind:   "remove",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"raw":   reRaw,
				"count": reCount,
				"args":  e.Args,
			},
		})

	case "clash":
		// CR §701.23 — "Clash with an opponent." Each player reveals the
		// top card of their library. Higher mana value wins. Winner may
		// put their card on top or bottom; loser puts on bottom.
		// Simulation: peek, compare, put both back on top (no net change).
		seat := controllerSeat(src)
		myCMC := 0
		oppCMC := 0
		won := false
		if seat >= 0 && seat < len(gs.Seats) && len(gs.Seats[seat].Library) > 0 {
			myCMC = gs.Seats[seat].Library[0].CMC
			opps := gs.LivingOpponents(seat)
			if len(opps) > 0 {
				opp := opps[0]
				if len(gs.Seats[opp].Library) > 0 {
					oppCMC = gs.Seats[opp].Library[0].CMC
				}
			}
			won = myCMC > oppCMC
		}
		gs.LogEvent(Event{
			Kind:   "clash",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"my_cmc":  myCMC,
				"opp_cmc": oppCMC,
				"won":     won,
			},
		})
		// "If you win, ..." reads this (clash_if_you_win.go).
		reportEffectOutcome(gs, won)

	case "return_exiled_to_hand":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			exile := gs.Seats[seat].Exile
			if len(exile) > 0 {
				card := exile[len(exile)-1]
				MoveCard(gs, card, seat, "exile", "hand", "return_exiled_to_hand")
			}
		}
		gs.LogEvent(Event{
			Kind:   "return_from_exile",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "search_effect":
		ResolveEffect(gs, src, &gameast.Tutor{})
		gs.LogEvent(Event{
			Kind:   "search",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	case "copy_effect", "copy_next_instant_sorcery":
		ResolveEffect(gs, src, &gameast.CopySpell{})
		gs.LogEvent(Event{
			Kind:   "copy",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	case "sac_it_at_eoc", "sacrifice_effect":
		// "Sacrifice any number of creatures. You gain 3 life for each
		// creature sacrificed this way" (Plunge into Darkness): the player
		// chooses how many (residual_any_number.go).
		if e.ModKind == "sacrifice_effect" && resolveAnyNumberResidual(gs, src, modArgString(e.Args, 0)) {
			break
		}
		ResolveEffect(gs, src, &gameast.Sacrifice{})
		gs.LogEvent(Event{
			Kind:   "sacrifice",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	case "learn":
		// CR §701.45 — "Learn": you may reveal a Lesson card from outside
		// the game and put it into your hand, or you may discard a card
		// to draw a card. MVP: discard-then-draw (rummage), since the
		// sideboard/outside-the-game zone isn't modeled.
		learnSeat := controllerSeat(src)
		if learnSeat >= 0 && learnSeat < len(gs.Seats) {
			s := gs.Seats[learnSeat]
			if len(s.Hand) > 0 {
				// Discard worst card (last in hand), then draw.
				discardN(gs, learnSeat, 1, "")
				gs.drawOne(learnSeat)
			} else {
				// Empty hand — just draw.
				gs.drawOne(learnSeat)
			}
		}
		gs.LogEvent(Event{
			Kind:   "learn",
			Seat:   learnSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"mode": "rummage",
				"rule": "701.48",
			},
		})

	case "any_player_may_effect", "any_player_may_sac", "may_cheat_creature":
		// For may_cheat_creature: put a creature from hand onto the
		// battlefield (Elvish Piper, Quicksilver Amulet). Controller always
		// accepts this — it's pure upside.
		// For any_player_may_effect / any_player_may_sac: optional effects
		// default to "no" for opponents in simulation.
		cheated := false
		if e.ModKind == "may_cheat_creature" {
			seat := controllerSeat(src)
			if seat >= 0 && seat < len(gs.Seats) {
				hand := gs.Seats[seat].Hand
				for i, c := range hand {
					if c == nil {
						continue
					}
					for _, t := range c.Types {
						if t == "creature" {
							MoveCard(gs, c, seat, "hand", "battlefield", "cheat_creature")
							_ = i // MoveCard handles removal
							cheated = true
							break
						}
					}
					if cheated {
						break
					}
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "may_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
				"args":     e.Args,
				"cheated":  cheated,
			},
		})

	case "reveal_effect":
		ResolveEffect(gs, src, &gameast.Reveal{})
		gs.LogEvent(Event{
			Kind:   "reveal",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "library_manipulation", "reorder_top_of_library", "put_cards_from_hand_on_top":
		seat := controllerSeat(src)
		if seat >= 0 && seat < len(gs.Seats) {
			s := gs.Seats[seat]
			switch e.ModKind {
			case "reorder_top_of_library":
				// Shuffle the top N cards. The parser stuffs N into Args
				// for "look at the top N cards of your library" effects;
				// fall back to 3 when no numeric arg is present (covers
				// Scry-like shapes the parser didn't normalize).
				n := 3
				for _, arg := range e.Args {
					if v, ok := asInt(arg); ok && v > 0 {
						n = v
						break
					}
				}
				if len(s.Library) < n {
					n = len(s.Library)
				}
				if n > 1 && gs.Rng != nil {
					top := s.Library[:n]
					gs.Rng.Shuffle(len(top), func(i, j int) {
						top[i], top[j] = top[j], top[i]
					})
				}
			case "put_cards_from_hand_on_top":
				// Move the last card from hand to top of library.
				if len(s.Hand) > 0 {
					card := s.Hand[len(s.Hand)-1]
					s.Hand = s.Hand[:len(s.Hand)-1]
					s.Library = append([]*Card{card}, s.Library...)
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "library_manipulation",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	case "destroy_effect":
		ResolveEffect(gs, src, &gameast.Destroy{})
		gs.LogEvent(Event{
			Kind:   "destroy",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	case "goad_effect":
		targets := pickTargetFromModArgs(gs, src, e.Args)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				// CR §701.15 — route through GoadCreature for the goader-seat
				// restriction + "until your next turn" expiry (see case "goad").
				GoadCreature(gs, controllerSeat(src), t.Permanent)
			}
		}
		gs.LogEvent(Event{
			Kind:   "goad",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "create_token_effect":
		ResolveEffect(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(1), Types: []string{"creature"}})
		gs.LogEvent(Event{
			Kind:   "create_token",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args": e.Args,
			},
		})

	case "venture_into_dungeon":
		// CR §701.46 — "venture into the dungeon." Dungeon rooms aren't
		// fully modeled yet; track progress with a counter on the source.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["dungeon_level"]++
		}
		gs.LogEvent(Event{
			Kind:   "venture",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"dungeon_level": func() int {
					if src != nil && src.Flags != nil {
						return src.Flags["dungeon_level"]
					}
					return 0
				}(),
			},
		})

	case "block_additional_creature":
		// CR §509.1a — grant the source the ability to block additional
		// attackers this combat. The flag stores N (the number of EXTRA
		// attackers); multiBlockCap adds it on top of the base cap of 1.
		// Read N from the effect args (digit or number word), defaulting
		// to one for the bare "can block an additional creature" form.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			n := 1
			for _, a := range e.Args {
				if s, ok := a.(string); ok {
					if v, ok := blockNumberWord(s); ok && v > 0 {
						n = v
						break
					}
					if v, ok := firstNumber(s); ok && v > 0 {
						n = v
						break
					}
				}
			}
			src.Flags["blocks_additional"] = n
		}
		gs.LogEvent(Event{
			Kind:   "block_additional",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "god_eternal_tuck":
		// CR §(God-Eternal cycle) — "When this dies or is put into exile
		// from anywhere, you may put it into your owner's library third
		// from the top."
		//
		// The trigger fires AFTER the zone change, so by resolve time the
		// card is already in the graveyard (most common path) or exile.
		// Calling removePermanent on the now-off-battlefield permanent is
		// a no-op, so we additionally fall through to sweep the card out
		// of graveyard / exile / hand / command_zone before inserting it
		// into the library. Without this fallback the card ends up
		// referenced by both its prior zone and the library — the
		// CardIdentity invariant violation surfaced by Loki r47 game 333
		// / God-Eternal Oketra (battlefield → graveyard path) and Loki
		// r55 game 3458 / God-Eternal Bontu (commander → §903.9b
		// command_zone redirect path; r56 fix added the command_zone arm
		// to the scan). Mirrors the Dread / Adric fixes (2026-05-08).
		if src != nil && src.Card != nil {
			owner := src.Owner
			if owner < 0 || owner >= len(gs.Seats) {
				owner = src.Controller
			}
			card := src.Card
			fromZone := "battlefield"
			removed := gs.removePermanent(src)
			if removed {
				gs.UnregisterReplacementsForPermanent(src)
				gs.UnregisterContinuousEffectsForPermanent(src)
			} else {
				for seatIdx := range gs.Seats {
					seat := gs.Seats[seatIdx]
					if removeFromZone(seat, card, "graveyard") {
						fromZone = "graveyard"
						removed = true
						break
					}
					if removeFromZone(seat, card, "exile") {
						fromZone = "exile"
						removed = true
						break
					}
					if removeFromZone(seat, card, "hand") {
						fromZone = "hand"
						removed = true
						break
					}
					if removeFromZone(seat, card, "command_zone") {
						fromZone = "command_zone"
						removed = true
						break
					}
				}
			}
			// Only tuck if we actually located the card in a zone the
			// leaves-the-battlefield trigger legitimately left it
			// (battlefield/graveyard/exile/hand/command_zone). If it is
			// found nowhere, the object has since changed zones again —
			// e.g. reanimated/blinked back to the battlefield as a NEW
			// object (Loki r63 game 2005: Athreos returns Oketra before
			// its queued tuck resolves). Per CR §603.6e "it" no longer
			// refers to that new object, so the tuck does nothing.
			// Inserting unconditionally duplicated the *Card into the
			// library while the live battlefield object remained — the
			// "library + battlefield" CardIdentity leak.
			if !removed {
				gs.LogEvent(Event{
					Kind:   "tuck_third_from_top_noop",
					Seat:   controllerSeat(src),
					Source: sourceName(src),
				})
				break
			}
			if owner >= 0 && owner < len(gs.Seats) {
				lib := gs.Seats[owner].Library
				insertAt := 2
				if insertAt > len(lib) {
					insertAt = len(lib)
				}
				// Insert card at position insertAt (third from top).
				newLib := make([]*Card, 0, len(lib)+1)
				newLib = append(newLib, lib[:insertAt]...)
				newLib = append(newLib, card)
				newLib = append(newLib, lib[insertAt:]...)
				gs.Seats[owner].Library = newLib
			}
			FireZoneChangeTriggers(gs, src, card, fromZone, "library")
		}
		gs.LogEvent(Event{
			Kind:   "tuck_third_from_top",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
		})

	case "endures":
		// CR §701.63 — "[source] endures N": the controller chooses N +1/+1
		// counters on the source OR one N/N white Spirit token. Both branches
		// route through the canonical doubler chokepoints (see endure.go). The
		// fixed-N forms (args[0] is a number) are wired; the variable "endures
		// X" forms (Warden of the Grove / Krumar Initiate) carry a non-numeric
		// arg and fall through as a no-op until X-value resolution lands.
		n := 0
		if len(e.Args) > 0 {
			if v, ok := asInt(e.Args[0]); ok {
				n = v
			}
		}
		if n > 0 {
			Endure(gs, src, n)
		} else {
			gs.LogEvent(Event{
				Kind:   "misc_effect",
				Seat:   controllerSeat(src),
				Source: sourceName(src),
				Details: map[string]interface{}{
					"sub_kind": e.ModKind,
					"args":     e.Args,
				},
			})
		}

	case "orphaned_period", "repeat_process", "unspecialize",
		"blight", "intensify", "forage", "prevent_effect",
		"discard_unless_attacked", "owner_chooses_top_or_bottom":
		gs.LogEvent(Event{
			Kind:   "misc_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
				"args":     e.Args,
			},
		})

	case "villainous_choice", "villainous_choice_after":
		// Simulation: each opponent is forced to take the first (worst-case)
		// option. Log which option was imposed on each opponent.
		seat := controllerSeat(src)
		chosenOption := "option_a"
		if seat >= 0 && seat < len(gs.Seats) {
			opps := gs.Opponents(seat)
			for _, opp := range opps {
				gs.LogEvent(Event{
					Kind:   "villainous_choice_resolved",
					Seat:   opp,
					Source: sourceName(src),
					Details: map[string]interface{}{
						"chosen": chosenOption,
						"args":   e.Args,
					},
				})
			}
		}
		gs.LogEvent(Event{
			Kind:   "villainous_choice",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args":   e.Args,
				"chosen": chosenOption,
			},
		})

	case "delayed_trigger_next_upkeep":
		// Register a delayed trigger that fires at the next upkeep (CR §603.7).
		seat := controllerSeat(src)
		cardName := sourceName(src)
		gs.RegisterDelayedTrigger(&DelayedTrigger{
			TriggerAt:      "next_upkeep",
			ControllerSeat: seat,
			SourceCardName: cardName,
			OneShot:        true,
			EffectFn: func(gs *GameState) {
				gs.LogEvent(Event{
					Kind:   "delayed_trigger_fired",
					Seat:   seat,
					Source: cardName,
					Details: map[string]interface{}{
						"trigger_at": "next_upkeep",
					},
				})
			},
		})
		gs.LogEvent(Event{
			Kind:   "delayed_trigger",
			Seat:   seat,
			Source: cardName,
			Details: map[string]interface{}{
				"sub_kind": "next_upkeep",
			},
		})

	case "gift":
		// Gift (CR §702.174, Bloomburrow). An opponent receives a
		// benefit (e.g., draw a card, gain life) and in return the controller
		// gets a more powerful effect. The actual gift/reward pair varies per
		// card and is encoded in Args as nested Effect nodes — dispatch each
		// in declared order so the gift-and-reward pair both resolve.
		giftResolved := 0
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				giftResolved++
			}
		}
		gs.LogEvent(Event{
			Kind:   "gift",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"args":     e.Args,
				"resolved": giftResolved,
			},
		})

	case "alt_cost_sacrifice", "alt_cost_bounce_land":
		// CR §118.9 — alternative costs. For sacrifice: delegate to the
		// Sacrifice effect handler. For bounce land: bounce a land the
		// controller controls back to hand (Ravnica bouncelands, etc.).
		if e.ModKind == "alt_cost_sacrifice" {
			ResolveEffect(gs, src, &gameast.Sacrifice{})
		} else if e.ModKind == "alt_cost_bounce_land" {
			seat := controllerSeat(src)
			if seat >= 0 && seat < len(gs.Seats) {
				bf := gs.Seats[seat].Battlefield
				for _, p := range bf {
					if p == nil || p.Card == nil {
						continue
					}
					for _, t := range p.Card.Types {
						if t == "land" {
							ResolveEffect(gs, p, &gameast.Bounce{To: "owners_hand"})
							goto altCostDone
						}
					}
				}
			altCostDone:
			}
		}
		gs.LogEvent(Event{
			Kind:   "alternative_cost",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	// -----------------------------------------------------------------
	// choose_one_of_them — modal "choose one" among sibling effects.
	// The parser emits this as a structural marker (args are usually
	// empty). If any typed Effect args are present, pick the first
	// valid one (greedy strategy). Otherwise try text residual.
	// -----------------------------------------------------------------
	case "choose_one_of_them":
		cotResolved := false
		// Try to resolve the first typed Effect arg (greedy: pick first).
		for _, arg := range e.Args {
			if eff, ok := arg.(gameast.Effect); ok {
				ResolveEffect(gs, src, eff)
				cotResolved = true
				break // choose ONE
			}
		}
		// Fall back to text residual if available.
		if !cotResolved {
			cotRaw := modArgString(e.Args, 0)
			if cotRaw != "" {
				cotResolved = resolveResidualByText(gs, src, cotRaw)
			}
		}
		gs.LogEvent(Event{
			Kind:   "modal_choice",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"resolved": cotResolved,
				"args":     e.Args,
			},
		})

	case "manifest_n":
		// CR §701.40 variant — "manifest the top N cards of your library."
		// Extract count from args, then create N face-down 2/2 creatures.
		count := 1
		if len(e.Args) > 0 {
			if n, ok := asInt(e.Args[0]); ok && n > 0 {
				count = n
			}
		}
		seat := controllerSeat(src)
		manifested := 0
		for i := 0; i < count; i++ {
			if !manifestTopOfLibrary(gs, seat) {
				break
			}
			manifested++
		}
		gs.LogEvent(Event{
			Kind:   "manifest",
			Seat:   seat,
			Source: sourceName(src),
			Amount: manifested,
			Details: map[string]interface{}{
				"sub_kind":  "manifest_n",
				"requested": count,
				"rule":      "701.40",
			},
		})

	case "cast_creatures_from_library_top":
		// CR §601 — Future Sight / Courser of Kruphix / Vizier of the
		// Menagerie effects: "You may cast creature spells from the top of
		// your library." Grant a library-cast permission on the top card
		// of the controller's library if it's a creature.
		cftSeat := controllerSeat(src)
		cftGranted := false
		if cftSeat >= 0 && cftSeat < len(gs.Seats) {
			lib := gs.Seats[cftSeat].Library
			if len(lib) > 0 {
				topCard := lib[0]
				// Check if it's a creature card.
				isCreature := false
				if topCard != nil {
					for _, tp := range topCard.Types {
						if strings.EqualFold(tp, "creature") {
							isCreature = true
							break
						}
					}
				}
				if isCreature {
					perm := NewLibraryCastPermission(0) // use normal mana cost
					perm.RequireController = cftSeat
					perm.SourceName = sourceName(src)
					RegisterZoneCastGrant(gs, topCard, perm)
					cftGranted = true
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "cast_from_library_top",
			Seat:   cftSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"permission_granted": cftGranted,
			},
		})

	case "put_second_from_top", "place_revealed_on_library":
		// Put a card at a specific position in the library. "put_second_from_top"
		// inserts at position 1 (behind the top card); "place_revealed_on_library"
		// puts on top. The pronoun typically refers to a recently revealed/exiled card.
		psSeat := controllerSeat(src)
		if psSeat >= 0 && psSeat < len(gs.Seats) {
			s := gs.Seats[psSeat]
			// Find a card to place — check exile first (revealed cards are often exiled).
			var card *Card
			fromZone := ""
			if len(s.Exile) > 0 {
				card = s.Exile[len(s.Exile)-1]
				fromZone = "exile"
			} else if len(s.Hand) > 0 {
				card = s.Hand[len(s.Hand)-1]
				fromZone = "hand"
			}
			if card != nil {
				removeCardFromZone(gs, psSeat, card, fromZone)
				if e.ModKind == "put_second_from_top" && len(s.Library) > 0 {
					// Insert at position 1 (second from top).
					newLib := make([]*Card, 0, len(s.Library)+1)
					newLib = append(newLib, s.Library[0])
					newLib = append(newLib, card)
					newLib = append(newLib, s.Library[1:]...)
					s.Library = newLib
				} else {
					// Place on top.
					s.Library = append([]*Card{card}, s.Library...)
				}
			}
		}
		gs.LogEvent(Event{
			Kind:   "library_placement",
			Seat:   psSeat,
			Source: sourceName(src),
			Details: map[string]interface{}{
				"sub_kind": e.ModKind,
			},
		})

	// -----------------------------------------------------------------
	// Default: emit a structured modification_effect event (NOT the
	// generic unknown_effect). This preserves the kind label for
	// downstream analysis while clearly distinguishing these from
	// truly unrecognized effect text.
	// -----------------------------------------------------------------
	default:
		// Generic coverage for parser "_typed" scaffold variants whose
		// base ModKind is already implemented (modkind_typed_aliases.go):
		// re-dispatch to the base case. Only genuinely unhandled kinds
		// fall through to the parser_gap logging below.
		if resolveTypedAliasModKind(gs, src, e) {
			return
		}
		gs.LogEvent(Event{
			Kind:   "modification_effect",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"mod_kind": e.ModKind,
				"args":     e.Args,
			},
		})
		// Flag the permanent so Heimdall can extract parser gaps at game end.
		if src != nil {
			if src.Flags == nil {
				src.Flags = map[string]int{}
			}
			src.Flags["parser_gap"]++
		}
		gs.LogEvent(Event{
			Kind:   "parser_gap",
			Seat:   controllerSeat(src),
			Source: sourceName(src),
			Details: map[string]interface{}{
				"snippet": e.ModKind,
				"reason":  "unhandled_modification_effect",
			},
		})
	}
}

// -----------------------------------------------------------------------------
// Helper functions for ModificationEffect resolution
// -----------------------------------------------------------------------------

// pickTargetFromModArgs attempts to extract a target from the Modification's
// args slice. Wave 1a args often carry a string hint like "pronoun_it",
// "target_creature_opponent", etc. This helper maps those to a PickTarget call.
func pickTargetFromModArgs(gs *GameState, src *Permanent, args []interface{}) []Target {
	if len(args) == 0 {
		// Default: pick opponent's creature.
		return pickCreatureTargets(gs, src, true)
	}
	hint, _ := args[0].(string)
	switch hint {
	case "pronoun_it", "pronoun":
		// "it" typically refers to the source or the most-recent antecedent.
		// MVP: apply to the source itself.
		if src != nil {
			return []Target{{Kind: TargetKindPermanent, Permanent: src}}
		}
	case "target_creature_that_player", "target_creature_opponent":
		return pickCreatureTargets(gs, src, true)
	}
	return pickCreatureTargets(gs, src, true)
}

// pickCreatureTargets picks opponent creature targets (if opponent=true) or
// friendly creatures (if opponent=false). Returns the first matching creature.
func pickCreatureTargets(gs *GameState, src *Permanent, opponent bool) []Target {
	srcSeat := 0
	if src != nil {
		srcSeat = src.Controller
	}
	if opponent {
		for _, seat := range gs.Opponents(srcSeat) {
			for _, p := range gs.Seats[seat].Battlefield {
				if p.IsCreature() {
					return []Target{{Kind: TargetKindPermanent, Permanent: p, Seat: seat}}
				}
			}
		}
	} else {
		for _, p := range gs.Seats[srcSeat].Battlefield {
			if p.IsCreature() {
				return []Target{{Kind: TargetKindPermanent, Permanent: p, Seat: srcSeat}}
			}
		}
	}
	return nil
}

// modArgString safely extracts a string from args at the given index.
func modArgString(args []interface{}, idx int) string {
	if idx < len(args) {
		if s, ok := args[idx].(string); ok {
			return s
		}
	}
	return ""
}

// modArgInt safely extracts an int from args at the given index.
func modArgInt(args []interface{}, idx int) int {
	if idx < len(args) {
		if n, ok := asInt(args[idx]); ok {
			return n
		}
	}
	return 0
}

// ---------------------------------------------------------------------------
// resolveResidualByText — runtime pattern matching for parsed_effect_residual.
// The parser stored effect text it couldn't type; this function catches the
// most common patterns and dispatches them to real game-state mutations.
// Returns true if handled, false to fall through to the log-only path.
// ---------------------------------------------------------------------------

var (
	// reKeywordActionCount extracts a trailing integer from keyword actions
	// like "scry 2", "surveil 3", "mill 5", "amass 2".
	reKeywordActionCount = regexp.MustCompile(`(?i)\b(\d+)\s*$`)

	reResPlayThisTurn = regexp.MustCompile(`(?i)^you may (?:play|cast) (?:that card|it|those cards|them|this card) (?:this turn|until end of turn|for as long as it remains exiled)`)
	// reResPlayAsLongAsExiled detects the "while still in exile" variant of
	// reResPlayThisTurn — these grants don't have a turn clock, so the EOT
	// expiry shouldn't be attached (grant is consumed by RemoveZoneCastGrant
	// when the card leaves exile, e.g. on cast resolution).
	reResPlayAsLongAsExiled = regexp.MustCompile(`(?i)^you may (?:play|cast) (?:that card|it|those cards|them|this card) for as long as it remains exiled`)
	reResExilePlay          = regexp.MustCompile(`(?i)^play exiled cards? until end of turn`)
	reResRegenerate         = regexp.MustCompile(`(?i)^regenerate (?:target |that |this )?creature`)
	reResAddManaColor       = regexp.MustCompile(`(?i)^(?:add(?:_two_of)?|that player adds) (?:one|two|three|four|five|six|seven|eight|nine|ten|\d+)?(?: mana of)? any (?:one )?(?:color|type)`)
	reResGainControl        = regexp.MustCompile(`(?i)^gain control of `)
	reResReturnCreature     = regexp.MustCompile(`(?i)^return (?:a |up to (?:one|two|three|four|five|six|seven|eight|nine|ten|\d+) (?:target )?)?(?:creatures?|permanents?)(?: (?:cards?|you control))? to (?:its|their) owner'?s? hands?`)
	reResDrawXLoseX         = regexp.MustCompile(`(?i)^draw (\d+|x),? (?:then )?lose (\d+|x) life`)
	reManifestCount         = regexp.MustCompile(`top (one|two|three|four|five) cards`)
	reResReturnBF           = regexp.MustCompile(`(?i)^return (?:that card|it|this creature|that creature) (?:to the battlefield|from your graveyard to the battlefield)( tapped)?(?: under (your|its owner'?s?) control)?(?: with (an?|one|two|three|four|five|six|seven|eight|nine|ten|one fewer) ([a-z]+|\+1/\+1) counters? on it)?(?:, then create an? ([a-z]+) role token attached to it)?\.?$`)
	reResFight              = regexp.MustCompile(`(?i)^target creature you control fights target creature`)
	reResSkipTurn           = regexp.MustCompile(`(?i)^skip (?:your )?next turn`)
	reResChangeTgt          = regexp.MustCompile(`(?i)^(?:change target|you may choose new targets?)`)
	reResTreasure           = regexp.MustCompile(`(?i)^you create (?:a|(\d+)) treasure tokens?`)
	reResBolster            = regexp.MustCompile(`(?i)^bolster (\d+)`)
	reResUntapTarget        = regexp.MustCompile(`(?i)^untap (?:another target|target|this|that|enchanted)`)
	reResCantBlock          = regexp.MustCompile(`(?i)^(?:up to \w+ target |target |it |that creature )?(?:creatures? )?can'?t block`)
	reResMustAttack         = regexp.MustCompile(`(?i)^target (?:creature|permanent) (?:attacks?|blocks?) (?:this turn )?if able`)
	reResEndTurn            = regexp.MustCompile(`(?i)^end the turn`)
	reResDiscardDraw        = regexp.MustCompile(`(?i)^discard (?:up to (?:one|two|three|four|five|\d+) cards?|all the cards in your hand|(\d+|two|three|four|five|six|seven) cards?)[.,]? (?:then )?draw`)
	reResDetain             = regexp.MustCompile(`(?i)^detain target`)
	reResPhaseOut           = regexp.MustCompile(`(?i)^target (?:creature|permanent) phases? out`)
	reResAttachedPhaseOut   = regexp.MustCompile(`(?i)^(?:equipped|enchanted) (?:creature|permanent) phases? out\.?$`)
	reResExperience         = regexp.MustCompile(`(?i)^you get an experience counter`)
	reResOppLoseHalf        = regexp.MustCompile(`(?i)^that player loses half (?:their|his or her) life`)
	reResDamageToSelf       = regexp.MustCompile(`(?i)^target creature deals damage (?:to itself|equal to its power)`)
	reResOppDiscard         = regexp.MustCompile(`(?i)^target opponent (?:discards|exiles) (?:a card|(\d+) cards?) (?:from|at random)`)
	reResOppCreatureNeg     = regexp.MustCompile(`(?i)^creatures your opponents control get -(\d+)/-(\d+)`)
)

func resolveResidualByText(gs *GameState, src *Permanent, raw string) bool {
	// #1290: a trigger's "that many" is its event amount.
	raw = substituteEventThatMany(gs, raw)
	// "enchanted creature's controller, <sentence>": the rest, with that
	// player and that creature bound (unless_pay_residual.go).
	if rest, ok := stripEnchantedControllerRemnant(gs, src, strings.TrimRight(strings.ToLower(strings.TrimSpace(raw)), ". ")); ok {
		raw = rest
	}
	// "When this land enters untapped, ..." (Mystic Sanctuary, Witch's
	// Cottage, the Eldraine castles' kin) exports as an enters trigger
	// whose text keeps "untapped, ": it does nothing if the land entered
	// tapped, and otherwise is the rest of the sentence.
	// "Whenever a player casts their second spell each turn, ..." leaves
	// "each turn, " on the effect; the ordinal is the cast dispatcher's
	// (observer_raw_dispatch.go).
	if rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(raw)), "each turn, "); ok {
		raw = rest
	}
	// "this creature connives" (Ledger Shredder): connive 1 (CR 701.50a).
	switch strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".") {
	case "this creature connives", "~ connives", "it connives":
		if src != nil {
			Connive(gs, src, 1)
			return true
		}
	}
	if rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(raw)), "untapped, "); ok {
		if src != nil && src.Flags != nil && src.Flags["enters_tapped"] == 1 {
			return true // the trigger condition was false: nothing happens
		}
		raw = rest
	}
	// "search your library for a card, put that card into your graveyard,
	// then shuffle" (Entomb; residual_tutor_to_graveyard.go).
	if resolveResidualTutorToGraveyard(gs, src, strings.ToLower(strings.TrimSpace(raw))) {
		return true
	}
	// "search your library for up to two Forest cards, put them onto the
	// battlefield, then shuffle" (Skyshroud Claim; residual_library_search.go).
	if resolveResidualLibrarySearch(gs, src, raw) {
		return true
	}
	if resolveDrawThenSelfCounter(gs, src, raw) {
		return true
	}
	// "exile two target artifacts, creatures, and/or lands you control,
	// then return those cards to the battlefield" (Ghostly Flicker;
	// residual_flicker_targets.go).
	if resolveResidualFlickerTargets(gs, src, raw) {
		return true
	}
	// "When this enchantment leaves the battlefield, that creature's
	// controller sacrifices it" (Animate Dead; aura_ltb_sacrifice.go).
	if resolveAuraLTBSacrifice(gs, src, raw) {
		return true
	}
	// "Until end of turn, target creature ... gains 'When this creature
	// dies, return it to the battlefield ...'" (residual_dies_return_grant.go).
	if resolveDiesReturnGrant(gs, src, raw) {
		return true
	}
	// "draw two cards, then proliferate" (residual_then_action.go).
	if resolveResidualThenKeywordAction(gs, src, raw) {
		return true
	}
	// "That player may search their library for a land card with a basic
	// land type, ..." (Boseiju; chain_controller_basic_search.go).
	if resolveChainControllerBasicSearchText(gs, src, raw) {
		return true
	}
	// "this creature assigns no combat damage this turn"
	// (assigns_no_combat_damage.go).
	if resolveAssignsNoCombatDamageText(gs, src, raw) {
		return true
	}
	// "its controller <does ...>" (chain_controller_clause.go).
	if resolveChainControllerText(gs, src, raw) {
		return true
	}
	// "..., where X is <count>" / "... for each <count>" with a count the
	// engine knows (residual_count_rewrite.go).
	if resolveCountRewriteText(gs, src, raw) {
		return true
	}
	// "each player other than its controller creates a token that's a
	// copy of it" (Fractured Identity; residual_others_copy_token.go).
	if resolveOthersCopyTokenText(gs, src, raw) {
		return true
	}
	// "target creature can't be the target of spells or abilities your
	// opponents control this turn" (residual_cant_be_targeted.go).
	if resolveCantBeTargetedEOTText(gs, src, raw) {
		return true
	}
	// "choose target commander that entered this turn" — names the
	// announced target for the rest of the ability (residual_choose_target.go).
	if resolveChooseTargetText(gs, src, raw) {
		return true
	}
	// "defending player loses 2 life" (residual_player_life.go).
	if resolvePlayerLifeText(gs, src, raw) {
		return true
	}
	// "draw a card, then you may cast a spell from your hand with mana
	// value less than or equal to that damage without paying its mana
	// cost" (Buster Sword; residual_free_cast_hand.go).
	if resolveFreeCastFromHandResidual(gs, src, raw) {
		return true
	}
	// "Put all land cards revealed this way into your hand and the rest
	// into your graveyard" (Mulch; reveal_land_pick.go).
	if resolveRevealAllTypeToHand(gs, src, raw) {
		return true
	}
	// "instead it gets +3/+3 and gains indestructible until end of turn"
	// (Flare of Faith; residual_instead_it_gets.go).
	if resolveInsteadItGetsResidual(gs, src, raw) {
		return true
	}
	// "each creature target player controls phases out instead"
	// (Galadriel's Dismissal kicked; residual_each_creature_phases_out.go).
	if resolveEachCreatureTargetPlayerPhasesOut(gs, src, raw) {
		return true
	}
	// "untap up to X lands, where X is the greatest power among those
	// creatures" (Shriekwood Devourer; residual_untap_lands_attack_power.go).
	if resolveUntapLandsAttackPower(gs, src, raw) {
		return true
	}
	// "Two target players each draw a card" (Gleaming Splendor;
	// residual_two_players_draw.go).
	if resolveTwoTargetPlayersDrawResidual(gs, src, raw) {
		return true
	}
	// "Players can't cast creature or planeswalker spells until the end
	// of your next turn" (Single Combat; cast_ban.go).
	if strings.Contains(strings.ToLower(raw), "can't cast") && applyCastBanText(gs, src, raw) {
		return true
	}
	seat := controllerSeat(src)

	// Generic modal-spell handler (modal_handler_r63.go): "choose one/two/
	// one or both/one or more —" + bulleted modes, and entwine. Detected
	// first so a modal body isn't mis-matched by a single-verb pattern
	// below. Returns true (handled) when the modal structure is recognized.
	if ResolveModalText(gs, src, raw) {
		return true
	}

	// r179 — choice / optionality. Dispatched here, ahead of the
	// reResChangeTgt arm below, because that arm matches
	// "^you may choose new targets" and returns true; if it ran first
	// those 8 nodes would keep reading as covered while nothing retargets.
	// The optional-prefix unwrapper recurses back into this function; its
	// termination is structural (the inner string must be strictly
	// shorter), not a counter. See residual_choice_r179.go.
	if resolveChoiceResidual(gs, src, raw) {
		return true
	}
	if resolveTokenChoiceResidual(gs, src, raw) {
		return true
	}
	if resolveItsControllerTokensResidual(gs, src, raw) {
		return true
	}
	if resolveTapAllLandsResidual(gs, src, raw) {
		return true // Power Sink (counter_unless_riders.go)
	}
	if resolveTargetOpponentCreatesResidual(gs, src, raw) {
		return true
	}
	if resolveCommanderToHandResidual(gs, src, raw) {
		return true
	}
	// "until end of turn, this creature has base power and toughness 5/3,
	// gains trample, and isn't a Human" (Werewolf Pack Leader;
	// residual_self_base_pt.go).
	// "Wraiths you control have base power and toughness 9/9 until end
	// of turn" (Lord of the Nazgûl; residual_group_base_pt.go).
	if resolveGroupBasePTResidual(gs, src, raw) {
		return true
	}
	if resolveSelfBasePTResidual(gs, src, raw) {
		return true
	}
	// "create a Monster Role token attached to ..." (role_tokens.go).
	if resolveCreateRoleResidual(gs, src, raw) {
		return true
	}

	// r179 — card draw / discard / life. Anchored at both ends, so a
	// compound body ("draw a card, then transform this creature") stays
	// unmatched and visible on the census rather than having half of it
	// executed and reported as done. See residual_lifedraw_r179.go.
	// "that player sacrifices a <filter> of their choice" (Defiler of
	// Souls; residual_that_player_sacrifices.go).
	if resolveThatPlayerSacrificesResidual(gs, src, raw) {
		return true
	}
	// "target opponent reveals their hand. you choose a <kind> card from
	// it. that player discards that card" (residual_reveal_hand_discard.go).
	if resolveRevealHandDiscardResidual(gs, src, raw) {
		return true
	}
	// "sacrifice / discard any number of ..." — the player chooses how
	// many (residual_any_number.go).
	if resolveAnyNumberResidual(gs, src, raw) {
		return true
	}
	if resolveSacrificeLandsSearchResidual(gs, src, raw) {
		return true
	}
	// "that player may pay {2}" / "that player loses 2 life unless they
	// pay {2}": the event player decides (unless_pay_residual.go).
	if resolveUnlessPayResidual(gs, src, raw) {
		return true
	}
	// "that player sacrifices that creature", "untap the creature": the
	// trigger's event object (residual_event_object_action.go).
	if resolveEventObjectActionResidual(gs, src, raw) {
		return true
	}
	// "if that player has no cards in hand, they lose 2 life"
	// (residual_that_player_step_if.go).
	// "~ deals 4 damage to that player unless they control a commander"
	// (residual_that_player_step_unless.go).
	if resolveThatPlayerStepUnlessResidual(gs, src, raw) {
		return true
	}
	if resolveThatPlayerStepIfResidual(gs, src, raw) {
		return true
	}
	if resolveThatPlayerStepResidual(gs, src, raw) {
		return true
	}
	if resolveRevealPickToHand(gs, src, raw) {
		return true
	}
	if resolveThatPlayerDiscardsAndResidual(gs, src, raw) {
		return true
	}
	if resolveLifeDrawResidual(gs, src, raw) {
		return true
	}

	// Count-scaled mana smuggled into an untyped_effect residual:
	// "add_{<color>}_per:<basis>" (Elvish Archdruid). Handled first so the
	// mana actually reaches the pool — and, paired with the IsManaAbility
	// recognition of the same shape, so the ability resolves inline per
	// CR §605.3a rather than fizzling to the untyped_effect telemetry log.
	if resolveAddManaPerResidual(gs, src, raw) {
		return true
	}

	// Count-scaled direct damage ("~ deals damage to <target> equal to
	// <count>") — the biggest structured parsed_tail effect cluster. See
	// mod_tail_deal_damage_count.go.
	// "it deals damage to defending player equal to the number of
	// artifacts they control" (residual_defender_count_damage.go).
	if resolveDefenderCountDamageResidual(gs, src, raw) {
		return true
	}
	if resolveDealDamageEqualCount(gs, src, raw) {
		return true
	}

	// r179 — the damage wordings resolveDealDamageEqualCount does not
	// reach. Deliberately AFTER it (it owns the count-basis cluster) and
	// before the reResDamageToSelf arm, two of whose wordings this
	// executes rather than logs. See residual_damage_r179.go.
	if resolveDamageResidual(gs, src, raw) {
		return true
	}

	// "Mill three cards. Then you may pay {1} and 3 life. If you do, put a
	// card from among those cards into your hand" (Ripples of Undeath;
	// residual_mill_pay_return.go). Ahead of the plain mill arms.
	if resolveMillPayReturnResidual(gs, src, raw) {
		return true
	}
	// parsed_tail:each_player_mill — "each {player|opponent} mills N cards".
	if EachPlayerMillFromTail(gs, src, raw) {
		return true
	}
	// "mill N cards" — Saga chapters (Awaken the Honored Dead II).
	if SelfMillFromTail(gs, src, raw) {
		return true
	}

	// #1127 — variable-count mill ("half their library", "x cards, where x
	// is …", "cards equal to …"). See residual_mill_count.go.
	if resolveMillCountResidual(gs, src, raw) {
		return true
	}

	// Until-EOT keyword grants ("<subject> gains <evergreen kw(s)> until end
	// of turn") — Heroic Intervention / The Crowd Goes Wild / Dinosaur
	// Stampede + the keyword-grant arms of modal Charms/Commands. See
	// mod_tail_grant_keyword_eot_r63.go.
	if resolveGrantKeywordEOTText(gs, src, raw) {
		return true
	}

	// r179 — P/T arithmetic and keyword grants. Ahead of the
	// reResOppCreatureNeg arm, which parses the P/T values out of
	// "creatures your opponents control get -N/-N", puts them in an event,
	// and applies no debuff. Three of that arm's four corpus nodes are
	// handled here; the fourth ("... instead") is refused because a
	// replacement needs the amount being replaced.
	if resolvePTKeywordResidual(gs, src, raw) {
		return true
	}

	// r179 — counters. Placements route through PutCountersTriggered so
	// the doubler chain and the counter_placed trigger fire; removals use
	// a negative AddCounter deliberately, because a removal is not a put.
	if resolveCountersResidual(gs, src, raw) {
		return true
	}

	// r179 — zone movement. Nothing in it calls removePermanent or
	// removeFromZone directly; battlefield exits go through
	// resolveBounce/resolveExile and everything else through MoveCard.
	// "return a <type> card at random from your graveyard to ..." (Tomb
	// Tyrant; residual_random_graveyard.go). The zone-move lane refuses
	// "at random".
	if resolveRandomFromGraveyardResidual(gs, src, raw) {
		return true
	}
	// "each player chooses a creature or planeswalker they control, then
	// sacrifices the rest" (Single Combat; residual_choose_sacrifice_rest.go).
	if resolveChooseSacrificeRestResidual(gs, src, raw) {
		return true
	}
	if resolveZoneMoveResidual(gs, src, raw) {
		return true
	}

	// r179 — removal and tempo. Fully shadows the reResTapTarget arm
	// (deleted below), which matched "tap target ..." and tapped nothing.
	if resolveRemovalResidual(gs, src, raw) {
		return true
	}

	// r179 — token creation. Ahead of the reResTreasure arm further down,
	// which only matches "^you create (a|N) treasure tokens?" and so lets
	// the bare "create a treasure token" wording (10 nodes, joint-largest
	// line in the family) fall straight through it today. Every mint goes
	// through CreateDoubledTokens so the token doubler chain and
	// token_created fire. See residual_tokens_r179.go.
	if resolveTokensResidual(gs, src, raw) {
		return true
	}

	// r179 — controller-side library manipulation (scry/surveil/
	// investigate/connive), the largest text-reachable cluster in the
	// residue that no lane family owned.
	if resolveTriageResidual(gs, src, raw) {
		return true
	}

	if reResPlayAsLongAsExiled.MatchString(raw) && len(exiledThisResolution(gs)) > 0 {
		// #1190: the card this resolution exiled, wherever it went (a
		// stolen card sits in its owner's pile, not the controller's).
		grantRemainsExiled(gs, src, raw)
		return true
	}
	if reResPlayThisTurn.MatchString(raw) || reResExilePlay.MatchString(raw) {
		if seat >= 0 && seat < len(gs.Seats) {
			exile := gs.Seats[seat].Exile
			if len(exile) > 0 {
				top := exile[len(exile)-1]
				perm := &ZoneCastPermission{
					Zone:              ZoneExile,
					Keyword:           "impulse_play",
					ManaCost:          -1,
					ExileOnResolve:    false,
					RequireController: seat,
					SourceName:        sourceName(src),
				}
				// CR-derived duration: "this turn" / "until end of turn"
				// are EOT-bound. "for as long as it remains exiled" has no
				// turn-clock: it outlives the source and ends when the card
				// leaves exile (while_in_zone, #1190).
				if reResPlayAsLongAsExiled.MatchString(raw) {
					perm.Duration = GrantWhileInZone
				} else {
					perm.Duration = "until_end_of_turn"
					perm.GrantTurn = gs.Turn
				}
				// Stamp SourceTimestamp so ExpireSourceGrants can reap on
				// source-LTB pre-EOT. Mirrors the structured impulse_play
				// arm at line 1571. Without this, the grant's only cleanup
				// path is EOT — which is skipped on mandatory-loop draw,
				// mid-combat game-end, and the SBA-cap path. See
				// docs/zone-cast-grant-audit-r60.md.
				if src != nil {
					perm.SourceTimestamp = src.Timestamp
				}
				RegisterZoneCastGrant(gs, top, perm)
			}
		}
		gs.LogEvent(Event{Kind: "impulse_play", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResRegenerate.MatchString(raw) {
		if src != nil {
			GrantRegenerationShield(gs, src)
		}
		return true
	}

	if reResAddManaColor.MatchString(raw) {
		if seat >= 0 && seat < len(gs.Seats) {
			gs.Seats[seat].ManaPool += 2
		}
		gs.LogEvent(Event{Kind: "add_mana", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResGainControl.MatchString(raw) {
		// Pick an opponent's creature and steal it.
		targets := pickCreatureTargets(gs, src, true)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil && t.Permanent.Controller != seat {
				p := t.Permanent
				oldController := p.Controller
				// r102 — canonical reparent. This path previously also
				// skipped the §613 cache invalidation the AST path does.
				ApplyControlChange(gs, p, seat)
				gs.LogEvent(Event{Kind: "gain_control", Seat: seat, Target: oldController, Source: sourceName(src),
					Details: map[string]interface{}{"target_card": p.Card.DisplayName()}})
				return true
			}
		}
		gs.LogEvent(Event{Kind: "gain_control", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResReturnCreature.MatchString(raw) {
		ResolveEffect(gs, src, &gameast.Bounce{})
		return true
	}

	if m := reResDrawXLoseX.FindStringSubmatch(raw); m != nil {
		n := 1
		if v, err := strconv.Atoi(m[1]); err == nil {
			n = v
		}
		for i := 0; i < n; i++ {
			gs.drawOne(seat)
		}
		life := n
		if v, err := strconv.Atoi(m[2]); err == nil {
			life = v
		}
		if seat >= 0 && seat < len(gs.Seats) {
			LoseLife(gs, seat, life, sourceName(src))
		}
		return true
	}

	if m := reResReturnBF.FindStringSubmatch(raw); m != nil {
		// No "under ... control": the ability's controller's (CR 110.2a).
		owners := strings.HasPrefix(strings.ToLower(m[2]), "its")
		if m[5] == "" {
			return resolveReturnItToBattlefieldN(gs, src, m[1] != "", owners, strings.ToLower(m[4]), returnCounterCount(src, strings.ToLower(m[3]), strings.ToLower(m[4])))
		}
		// "..., then create a Wicked Role token attached to it" (Not Dead
		// After All): the Role goes on the permanent that came back.
		return resolveReturnItWithRole(gs, src, m[1] != "", owners, strings.ToLower(m[5]))
	}

	if reResFight.MatchString(raw) {
		ResolveEffect(gs, src, &gameast.Fight{})
		return true
	}

	if reResSkipTurn.MatchString(raw) {
		// "Skip your next turn" (CR — Final Fortune / Last Chance / Glorious
		// End style self-skip). Flag the source's controller so the
		// turn-advance loop omits their next turn via ConsumeSkipTurn. Target-
		// player variants ("target player skips their next turn") would route
		// through a dedicated handler with target info; this generic residual
		// path covers the dominant self-skip wording.
		GrantSkipNextTurn(gs, seat)
		gs.LogEvent(Event{Kind: "skip_turn", Seat: seat, Source: sourceName(src)})
		return true
	}

	// "You may choose new targets for target spell or ability"
	// (retarget.go); other change-target shapes stay logged.
	if resolveChooseNewTargetsText(gs, src, raw) {
		return true
	}
	if m := reResTreasure.FindStringSubmatch(raw); m != nil {
		n := 1
		if m[1] != "" {
			if v, err := strconv.Atoi(m[1]); err == nil {
				n = v
			}
		}
		ResolveEffect(gs, src, &gameast.CreateToken{Count: *gameast.NumInt(n), Types: []string{"treasure", "artifact"}})
		return true
	}

	if m := reResBolster.FindStringSubmatch(raw); m != nil {
		n, _ := strconv.Atoi(m[1])
		if seat >= 0 && seat < len(gs.Seats) {
			var weakest *Permanent
			for _, p := range gs.Seats[seat].Battlefield {
				if p == nil || !p.IsCreature() {
					continue
				}
				if weakest == nil || p.Toughness() < weakest.Toughness() {
					weakest = p
				}
			}
			if weakest != nil {
				weakest.AddCounter("+1/+1", n)
			}
		}
		gs.LogEvent(Event{Kind: "bolster", Seat: seat, Source: sourceName(src), Amount: n})
		return true
	}

	if reResUntapTarget.MatchString(raw) {
		ResolveEffect(gs, src, &gameast.UntapEffect{})
		return true
	}

	if resolveTargetedRestriction(gs, src, raw) {
		return true
	}
	if reResCantBlock.MatchString(raw) {
		targets := pickCreatureTargets(gs, src, true)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				if t.Permanent.Flags == nil {
					t.Permanent.Flags = map[string]int{}
				}
				t.Permanent.Flags["cant_block"] = 1
			}
		}
		gs.LogEvent(Event{Kind: "cant_block", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResMustAttack.MatchString(raw) {
		targets := pickCreatureTargets(gs, src, true)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				if t.Permanent.Flags == nil {
					t.Permanent.Flags = map[string]int{}
				}
				t.Permanent.Flags["must_attack"] = 1
			}
		}
		gs.LogEvent(Event{Kind: "must_attack", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResEndTurn.MatchString(raw) {
		EndTheTurn(gs, seat, src)
		return true
	}

	if reResDiscardDraw.MatchString(raw) {
		if seat >= 0 && seat < len(gs.Seats) {
			// CR rummage: "discard ... then draw ...". The discard comes from
			// HAND — the old gs.millOne milled the library top instead, the
			// wrong zone entirely. Discard N from hand, then draw that many.
			// N = the captured count when the text names one ("discard two
			// cards, then draw …"), else the whole hand ("discard the cards
			// in your hand, then draw that many"). Capped at hand size.
			n := len(gs.Seats[seat].Hand)
			if m := reResDiscardDraw.FindStringSubmatch(raw); len(m) > 1 && m[1] != "" {
				if cnt, ok := wordToInt(m[1]); ok && cnt >= 0 && cnt < n {
					n = cnt
				} else if cnt, err := strconv.Atoi(m[1]); err == nil && cnt >= 0 && cnt < n {
					n = cnt
				}
			}
			discarded := discardN(gs, seat, n, "")
			for i := 0; i < discarded; i++ {
				gs.drawOne(seat)
			}
		}
		gs.LogEvent(Event{Kind: "discard_draw", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResDetain.MatchString(raw) {
		targets := pickCreatureTargets(gs, src, true)
		for _, t := range targets {
			if t.Kind == TargetKindPermanent && t.Permanent != nil {
				if t.Permanent.Flags == nil {
					t.Permanent.Flags = map[string]int{}
				}
				t.Permanent.Flags["detained"] = 1
			}
		}
		gs.LogEvent(Event{Kind: "detain", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResPhaseOut.MatchString(raw) {
		for _, p := range phaseOutReferents(gs, src, nil) {
			PhaseOut(gs, p)
		}
		return true
	}
	// Robe of Stars: "{1}{W}: Equipped creature phases out."
	if reResAttachedPhaseOut.MatchString(raw) {
		if src != nil && src.AttachedTo != nil && permanentOnBattlefield(gs, src.AttachedTo) {
			PhaseOut(gs, src.AttachedTo)
		}
		return true
	}

	if reResExperience.MatchString(raw) {
		if seat >= 0 && seat < len(gs.Seats) {
			gs.Seats[seat].Flags["experience_counters"]++
		}
		gs.LogEvent(Event{Kind: "experience_counter", Seat: seat, Source: sourceName(src)})
		return true
	}

	if reResOppLoseHalf.MatchString(raw) {
		for _, opp := range gs.Opponents(seat) {
			if opp >= 0 && opp < len(gs.Seats) && gs.Seats[opp] != nil {
				lost := gs.Seats[opp].Life - gs.Seats[opp].Life/2
				if lost > 0 {
					LoseLife(gs, opp, lost, sourceName(src))
				}
			}
		}
		return true
	}

	if reResOppDiscard.MatchString(raw) {
		ResolveEffect(gs, src, &gameast.Discard{Count: *gameast.NumInt(1)})
		return true
	}

	// "<subject> becomes a 4/4 Elemental creature with haste until end of
	// turn" (residual_animate_text.go).
	if resolveAnimateText(gs, src, raw) {
		return true
	}
	// "that player <does ...>" (chain_controller_clause.go): last, so the
	// readers above keep the shapes they already read.
	if resolveThatPlayerText(gs, src, raw) {
		return true
	}
	return false
}

// draw_per filter shapes on the controller's creatures: "with power 4 or
// greater", "with a +1/+1 counter on it" / "with a counter on it", "with
// flying" (the exporter keeps a "[with flying" bracket on Winged Portent).
var (
	drawPerStatRE    = regexp.MustCompile(`^creature you control with (power|toughness) (\d+) or greater$`)
	drawPerCounterRE = regexp.MustCompile(`^creature you control with a ([+\-0-9/]+ )?counter on it$`)
	drawPerKeywordRE = regexp.MustCompile(`^creature you control \[?with (flying|trample|reach|vigilance|lifelink|deathtouch|haste|menace)\]?$`)
)

// countPerFilter counts a "draw a card for each <filter>" filter for seat
// (r63 draw_per fix). ok is false when the filter is not a shape it can
// count; it no longer falls back to the controller's creature count.
func countPerFilter(gs *GameState, src *Permanent, seat int, filter string) (int, bool) {
	countSeat := func(idx int, pred func(*Permanent) bool) int {
		n := 0
		if idx < 0 || idx >= len(gs.Seats) || gs.Seats[idx] == nil {
			return 0
		}
		for _, p := range gs.Seats[idx].Battlefield {
			if p != nil && pred(p) {
				n++
			}
		}
		return n
	}
	countOpponents := func(pred func(*Permanent) bool) int {
		n := 0
		for _, opp := range gs.Opponents(seat) {
			n += countSeat(opp, pred)
		}
		return n
	}
	isCreature := func(p *Permanent) bool { return p.IsCreature() }
	switch {
	case strings.Contains(filter, "tapped creature") &&
		(strings.Contains(filter, "opponent controls") || strings.Contains(filter, "that player controls")):
		return countOpponents(func(p *Permanent) bool { return p.IsCreature() && p.Tapped }), true
	case filter == "creature target opponent controls" || filter == "creature an opponent controls" ||
		filter == "creature your opponents control":
		return countOpponents(isCreature), true
	case filter == "land you control":
		return countSeat(seat, func(p *Permanent) bool { return p.IsLand() }), true
	case filter == "permanent you control of that type" || filter == "creature you control of that type" ||
		filter == "permanent you control of the chosen type" || filter == "creature you control of the chosen type":
		// Distant Melody (count_of_that_type.go).
		t := chosenTypeForCount(gs, src, seat)
		if t == "" {
			return 0, true
		}
		if strings.HasPrefix(filter, "creature") {
			return countSeat(seat, func(p *Permanent) bool { return p.IsCreature() && permanentHasSubtypeNoun(gs, p, t) }), true
		}
		return countOfCreatureType(gs, seat, t), true
	case filter == "artifact you control":
		return countSeat(seat, func(p *Permanent) bool { return p.IsArtifact() }), true
	case filter == "aura you control that's attached to a creature":
		// Sage's Reverie (tape r9 g802): it counted creatures and drew 3
		// with one Aura out.
		return countSeat(seat, func(p *Permanent) bool {
			return !p.PhasedOut && p.Card != nil && cardHasType(p.Card, "aura") &&
				p.AttachedTo != nil && p.AttachedTo.IsCreature()
		}), true
	case filter == "creature you control", filter == "":
		return countSeat(seat, isCreature), true
	case filter == "tapped creature target player controls":
		return countOpponents(func(p *Permanent) bool { return p.IsCreature() && p.Tapped }), true
	}
	if m := drawPerStatRE.FindStringSubmatch(filter); m != nil {
		k, _ := strconv.Atoi(m[2])
		return countSeat(seat, func(p *Permanent) bool {
			if !p.IsCreature() {
				return false
			}
			if m[1] == "toughness" {
				return p.Toughness() >= k
			}
			return p.Power() >= k
		}), true
	}
	if m := drawPerCounterRE.FindStringSubmatch(filter); m != nil {
		return countSeat(seat, func(p *Permanent) bool {
			if !p.IsCreature() {
				return false
			}
			for kind, v := range p.Counters {
				if v > 0 && (m[1] == "" || kind == strings.TrimSpace(m[1])) {
					return true
				}
			}
			return false
		}), true
	}
	if m := drawPerKeywordRE.FindStringSubmatch(filter); m != nil {
		return countSeat(seat, func(p *Permanent) bool { return p.IsCreature() && gs.HasKeywordOf(p, m[1]) }), true
	}
	if src != nil {
		view := src
		if src.Controller != seat {
			v := *src
			v.Controller = seat
			view = &v
		}
		if n, ok := evalCountPhrase(gs, view, filter); ok {
			return n, true
		}
		if n, ok := forEachIterationCountFor(gs, src, seat, filter); ok {
			return n, true
		}
	}
	return 0, false
}

// phaseOutReferents picks what a "target creature phases out" / "it phases
// out" sentence names: the permanents the resolving spell or ability
// announced as targets (Slip Out the Back's "Put a +1/+1 counter on target
// creature. It phases out."), else the object an earlier part of this
// resolution acted on, else a fresh pick from the effect's filter hint.
func phaseOutReferents(gs *GameState, src *Permanent, args []interface{}) []*Permanent {
	var out []*Permanent
	if n := len(gs.resolvingItems); n > 0 {
		if it := gs.resolvingItems[n-1]; it != nil {
			for _, t := range it.Targets {
				if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
					out = append(out, t.Permanent)
				}
			}
		}
	}
	if len(out) > 0 {
		return out
	}
	if p := chainReferentPermanent(gs); p != nil {
		return []*Permanent{p}
	}
	var targets []Target
	if args != nil {
		targets = pickTargetFromModArgs(gs, src, args)
	} else {
		targets = pickCreatureTargets(gs, src, true)
	}
	for _, t := range targets {
		if t.Kind == TargetKindPermanent && t.Permanent != nil && permanentOnBattlefield(gs, t.Permanent) {
			out = append(out, t.Permanent)
		}
	}
	return out
}

// putGraveyardCardsIntoLibrary moves up to N of seat's graveyard cards to
// the bottom (or top) of its library: "put up to four target cards from
// your graveyard on the bottom of your library" (Bow of Nylea), "put
// another target card from your graveyard on top of your library". The
// oldest graveyard cards go first.
func putGraveyardCardsIntoLibrary(gs *GameState, seat int, text string) {
	if gs == nil || seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	n := 1
	for w, v := range map[string]int{"up to two": 2, "up to three": 3, "up to four": 4, "up to five": 5} {
		if strings.Contains(text, w) {
			n = v
		}
	}
	to := "library_bottom"
	if strings.Contains(text, "on top of your library") {
		to = "library_top"
	}
	s := gs.Seats[seat]
	for moved := 0; moved < n && len(s.Graveyard) > 0; moved++ {
		MoveCard(gs, s.Graveyard[0], seat, "graveyard", to, "put_effect")
	}
}
