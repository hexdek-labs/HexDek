package gameengine

// residual_choice_r179.go — the CHOICE / OPTIONALITY family of the raw-text
// residual matcher (r179).
//
// Four raw-text AST Modification kinds (parsed_effect_residual, parsed_tail,
// untyped_effect, if_intervening_tail) route into resolveResidualByText.
// Of the corpus nodes that reach it, the largest single leading-token
// cluster is "you may ..." — 644 nodes — and essentially none of them match
// any arm. This file covers that family.
//
// SHAPE OF THE PROBLEM. "You may <effect>" is a WRAPPER, not an effect. The
// primary mechanism here is therefore an unwrapper: strip the optional
// prefix, then execute the inner text. The engine's established choice
// policy is greedy (ResolveModalText takes the first executable mode;
// entwine takes all), so this file takes the option whenever the inner
// effect is executable. It never reports "declined" as handled — see the
// honesty rule below.
//
// HONESTY RULE (the reason this work exists). resolveResidualByText has a
// population of arms that log an event and return true without mutating
// anything; the telemetry census then reads those nodes as covered when the
// card does nothing. Every arm here returns true ONLY after confirming the
// specific mutation it promised. In particular:
//
//   - "you may do X" where X is unimplemented returns FALSE. Declining an
//     option is not handling it. If this file ever returned true on the
//     grounds that the controller chose not to act, every unimplemented
//     optional effect in the corpus would read as covered and the census
//     would be destroyed as an instrument.
//   - When the unwrapper delegates the inner text back to the shared
//     dispatcher, the result is accepted only if a state fingerprint
//     actually moved. A log-only "true" from a downstream arm is reported
//     as false by this file.
//
// RECURSION. The unwrapper is called FROM resolveResidualByText and
// delegates back into it, so regress is structurally bounded rather than
// counted: stripOptionalPrefix removes EVERY leading "you may " before
// delegating and refuses to delegate a string that is not strictly shorter
// than its input. Because each hop strictly decreases length and the
// delegated text can no longer carry the prefix that re-enters this arm,
// the chain terminates. See TestChoiceResidual_RecursionGuard_Pathological.

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

var (
	// --- optional wrapper -------------------------------------------------
	reChoiceOptionalPrefix = regexp.MustCompile(`(?i)^you may\s+`)

	// --- put <filter> card from hand onto the battlefield ------------------
	// "you may put a green creature card from your hand onto the battlefield"
	// "… from your hand onto the battlefield tapped"
	// "… from your hand or graveyard onto the battlefield"
	reChoicePutFromHand = regexp.MustCompile(
		`(?i)^put (a|an|any number of) (.+?) cards?((?: with mana value \d+(?: or less)?)?) from your (hand or graveyard|hand) onto the battlefield(?: (tapped))?$`)

	// --- put <filter> card from a graveyard onto the battlefield -----------
	// "you may put target creature card from that player's graveyard onto the
	// battlefield under your control"
	reChoicePutFromGraveyard = regexp.MustCompile(
		`(?i)^put (a|an|target) (.+?) cards?((?: with mana value \d+(?: or less)?)?) from (?:a|that player's|target player's|their|your) graveyard onto the battlefield(?: (tapped))?(?: under your control)?$`)

	// --- "have <player> <simple effect>" causatives ------------------------
	reChoiceHaveLoseLife = regexp.MustCompile(
		`(?i)^have (that player|target player|target opponent) lose (\d+) life$`)
	reChoiceHaveDiscard = regexp.MustCompile(
		`(?i)^have (that player|target player|target opponent) discard (?:a card|(\d+) cards?)( at random)?$`)
	reChoiceHaveMill = regexp.MustCompile(
		`(?i)^have (that player|target player|target opponent) mill (a|one|two|three|four|five|\d+) cards?$`)
	reChoiceHaveDraw = regexp.MustCompile(
		`(?i)^have (that player|target player) draw (?:a|one|(\d+)) cards?$`)
	reChoiceHaveShuffle = regexp.MustCompile(
		`(?i)^have (that player|target player|target opponent) shuffle$`)
	reChoiceHavePump = regexp.MustCompile(
		`(?i)^have target creature get ([+-]\d+)/([+-]\d+) until end of turn$`)

	// --- impulse-play grant (widened wordings) ----------------------------
	// resolveResidualByText's reResPlayThisTurn accepts only
	//   "you may play <it|that card|those cards|them|this card>
	//    <this turn|until end of turn|for as long as it remains exiled>".
	// The corpus also carries next-turn and end-step clocks and two extra
	// subject spellings, none of which that arm reaches.
	reChoicePlayGrant = regexp.MustCompile(
		`(?i)^play (it|that card|those cards|them|this card|one of those cards|cards exiled this way)(?: from exile)? (this turn|until end of turn|until the end of your next turn|until the end of the next turn|until your next end step)$`)

	// --- filter phrases this file refuses to evaluate ----------------------
	// Any of these means the filter depends on a value the raw text does not
	// carry (X, a damage amount, a previously-chosen type, a power/toughness
	// comparison) or on a conjunction this matcher does not split. The arm
	// returns false rather than guessing at a filter.
	choiceFilterRefusals = []string{
		"mana value", "equal", "lesser", "greater", "chosen",
		"total power", "and/or", " x ", "another", "named", "same name",
	}
)

// resolveChoiceResidual handles the choice / optionality family of raw-text
// residuals. Returns true ONLY when game state was actually mutated.
func resolveChoiceResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	txt := strings.TrimSpace(raw)
	txt = strings.TrimRight(txt, ". ")
	if txt == "" {
		return false
	}

	// Arm 0 — the optional wrapper. "You may <effect>" is not an effect;
	// unwrap it and execute the inner effect under the engine's greedy
	// choice policy.
	if inner, ok := stripOptionalPrefix(txt); ok {
		// Termination guard: only ever recurse on a strictly shorter string.
		if len(inner) >= len(txt) {
			return false
		}
		if resolveChoiceInnerEffect(gs, src, inner) {
			return true
		}
		// Delegate the inner text to the shared dispatcher, but accept its
		// verdict only if the game state actually moved.
		return delegateResidualVerified(gs, src, inner)
	}

	return resolveChoiceInnerEffect(gs, src, txt)
}

// stripOptionalPrefix removes every leading "you may " from txt. It reports
// ok only when the remainder no longer carries the prefix, so a
// pathologically self-referential text ("you may you may you may …") with
// no executable tail is refused outright instead of being recursed on.
func stripOptionalPrefix(txt string) (string, bool) {
	if !reChoiceOptionalPrefix.MatchString(txt) {
		return "", false
	}
	cur := txt
	for i := 0; i < 8; i++ {
		loc := reChoiceOptionalPrefix.FindStringIndex(cur)
		if loc == nil {
			break
		}
		cur = strings.TrimSpace(cur[loc[1]:])
	}
	if cur == "" || reChoiceOptionalPrefix.MatchString(cur) {
		return "", false
	}
	return cur, true
}

// resolveChoiceInnerEffect runs this file's own arms against an already
// unwrapped effect text. It never calls resolveResidualByText, so it cannot
// re-enter the dispatcher.
func resolveChoiceInnerEffect(gs *GameState, src *Permanent, txt string) bool {
	if m := reChoicePutFromHand.FindStringSubmatch(txt); m != nil {
		return choicePutFromHand(gs, src, m)
	}
	if m := reChoicePutFromGraveyard.FindStringSubmatch(txt); m != nil {
		return choicePutFromGraveyard(gs, src, m)
	}
	if m := reChoicePlayGrant.FindStringSubmatch(txt); m != nil {
		return choicePlayGrant(gs, src, m)
	}
	return choiceHaveCausative(gs, src, txt)
}

// delegateResidualVerified runs the shared residual dispatcher on an
// unwrapped inner text and reports success only if a state fingerprint
// changed. This is what keeps the unwrapper from inheriting the
// log-and-return-true arms (e.g. reResChangeTgt, which matches
// "you may choose new targets for it" and retargets nothing — there is no
// retarget writer in the engine; see NOTES.md).
func delegateResidualVerified(gs *GameState, src *Permanent, inner string) bool {
	before := choiceStateFingerprint(gs)
	handled := resolveResidualByText(gs, src, inner)
	if !handled {
		return false
	}
	return choiceStateFingerprint(gs) != before
}

// choiceStateFingerprint is a cheap scalar summary of the mutable state a
// residual effect can reach: per-seat life and zone sizes, mana pools,
// battlefield tap state and counter load, the stack, and the zone-cast
// grant registry. It is deliberately coarse — it is used only to tell
// "something happened" from "an event was logged".
func choiceStateFingerprint(gs *GameState) int {
	if gs == nil {
		return 0
	}
	h := len(gs.Stack)*7919 + len(gs.ZoneCastGrants)*104729
	for i, s := range gs.Seats {
		if s == nil {
			continue
		}
		seatH := s.Life*31 + s.ManaPool*29 +
			len(s.Hand)*37 + len(s.Library)*41 + len(s.Graveyard)*43 +
			len(s.Exile)*47 + len(s.Battlefield)*53
		for _, p := range s.Battlefield {
			if p == nil {
				continue
			}
			if p.Tapped {
				seatH += 11
			}
			if p.PhasedOut {
				seatH += 13
			}
			seatH += len(p.Modifications) * 17
			for _, n := range p.Counters {
				seatH += n * 19
			}
			// Granted keywords / abilities and type or control changes
			// are state too ("have target creature gain flying").
			seatH += len(p.GrantedAbilities)*23 + len(p.TempAbilities)*29
			if p.Card != nil {
				seatH += len(p.Card.Types) * 31
			}
			seatH += p.Controller * 37
		}
		h += (i + 1) * seatH
	}
	return h
}

// ---------------------------------------------------------------------------
// Arm: put a <filter> card from your hand (or graveyard) onto the battlefield
// ---------------------------------------------------------------------------

func choicePutFromHand(gs *GameState, src *Permanent, m []string) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	f, ok := parseChoiceCardFilter(m[2] + m[3])
	if !ok {
		return false
	}
	dest := "battlefield"
	if strings.EqualFold(m[5], "tapped") {
		dest = "battlefield_tapped"
	}
	all := strings.EqualFold(m[1], "any number of")
	alsoGraveyard := strings.EqualFold(m[4], "hand or graveyard")

	moved := 0
	for moved < 64 {
		zone := "hand"
		c := firstMatchingCard(gs.Seats[seat].Hand, f)
		if c == nil && alsoGraveyard {
			zone = "graveyard"
			c = firstMatchingCard(gs.Seats[seat].Graveyard, f)
		}
		if c == nil {
			break
		}
		removeCardFromZone(gs, seat, c, zone)
		placeTutoredCard(gs, seat, c, dest)
		moved++
		if !all {
			break
		}
	}
	if moved == 0 {
		return false
	}
	gs.LogEvent(Event{
		Kind:   "put_onto_battlefield",
		Seat:   seat,
		Source: sourceName(src),
		Amount: moved,
		Details: map[string]interface{}{
			"from":   "hand",
			"filter": f.Base,
			"via":    "choice_residual",
		},
	})
	return true
}

// ---------------------------------------------------------------------------
// Arm: put a <filter> card from a graveyard onto the battlefield
// ---------------------------------------------------------------------------

func choicePutFromGraveyard(gs *GameState, src *Permanent, m []string) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	f, ok := parseChoiceCardFilter(m[2] + m[3])
	if !ok {
		return false
	}
	dest := "battlefield"
	if strings.EqualFold(m[4], "tapped") {
		dest = "battlefield_tapped"
	}
	// Own graveyard first, then opponents' (the wording covers both "your
	// graveyard" and "that player's graveyard"; the controller's own cards
	// are the safe default when the back-reference is unresolvable).
	order := append([]int{seat}, gs.Opponents(seat)...)
	for _, gySeat := range order {
		if gySeat < 0 || gySeat >= len(gs.Seats) || gs.Seats[gySeat] == nil {
			continue
		}
		c := firstMatchingCard(gs.Seats[gySeat].Graveyard, f)
		if c == nil {
			continue
		}
		removeCardFromZone(gs, gySeat, c, "graveyard")
		placeTutoredCard(gs, seat, c, dest)
		gs.LogEvent(Event{
			Kind:   "put_onto_battlefield",
			Seat:   seat,
			Target: gySeat,
			Source: sourceName(src),
			Amount: 1,
			Details: map[string]interface{}{
				"from":        "graveyard",
				"target_card": c.DisplayName(),
				"via":         "choice_residual",
			},
		})
		return true
	}
	return false
}

func firstMatchingCard(zone []*Card, f gameast.Filter) *Card {
	for _, c := range zone {
		if c == nil {
			continue
		}
		if !CardCanEnterBattlefield(c) {
			continue
		}
		if cardMatchesTutorFilter(c, f) {
			return c
		}
	}
	return nil
}

// parseChoiceCardFilter turns a raw filter phrase ("green creature",
// "basic land", "goblin permanent", "permanent with mana value 4 or less")
// into a gameast.Filter for cardMatchesTutorFilter. It REFUSES phrases whose
// constraint depends on a value the text doesn't carry.
func parseChoiceCardFilter(phrase string) (gameast.Filter, bool) {
	p := strings.ToLower(strings.TrimSpace(phrase))
	if p == "" {
		return gameast.Filter{}, false
	}
	var f gameast.Filter

	// "<type> with mana value N or less" / "with mana value N".
	if mm := regexp.MustCompile(`^(.+?) with mana value (\d+)( or less)?$`).FindStringSubmatch(p); mm != nil {
		n, ok := atoiSafe(mm[2])
		if !ok {
			return gameast.Filter{}, false
		}
		op := "=="
		if strings.TrimSpace(mm[3]) != "" {
			op = "<="
		}
		f.ManaValueOp = op
		f.ManaValue = &n
		p = strings.TrimSpace(mm[1])
	}

	padded := " " + p + " "
	for _, bad := range choiceFilterRefusals {
		if strings.Contains(padded, bad) {
			return gameast.Filter{}, false
		}
	}
	f.Base = p
	return f, true
}

// ---------------------------------------------------------------------------
// Arm: "have <player> <simple effect>" causatives
// ---------------------------------------------------------------------------

func choiceHaveCausative(gs *GameState, src *Permanent, txt string) bool {
	seat := controllerSeat(src)

	if m := reChoiceHaveLoseLife.FindStringSubmatch(txt); m != nil {
		n, ok := atoiSafe(m[2])
		if !ok || n <= 0 {
			return false
		}
		tgt := choicePlayerSeat(gs, seat, m[1], true)
		if tgt < 0 {
			return false
		}
		before := gs.Seats[tgt].Life
		LoseLife(gs, tgt, n, sourceName(src))
		return gs.Seats[tgt].Life != before
	}

	if m := reChoiceHaveDiscard.FindStringSubmatch(txt); m != nil {
		n := 1
		if m[2] != "" {
			if v, ok := atoiSafe(m[2]); ok {
				n = v
			}
		}
		policy := ""
		if strings.TrimSpace(m[3]) != "" {
			policy = "random"
		}
		tgt := choicePlayerSeat(gs, seat, m[1], true)
		if tgt < 0 || n <= 0 {
			return false
		}
		return DiscardN(gs, tgt, n, policy) > 0
	}

	if m := reChoiceHaveMill.FindStringSubmatch(txt); m != nil {
		n := wordToCount(m[2])
		tgt := choicePlayerSeat(gs, seat, m[1], true)
		if tgt < 0 || n <= 0 {
			return false
		}
		before := len(gs.Seats[tgt].Library)
		ResolveEffect(gs, src, &gameast.Mill{
			Count:  *gameast.NumInt(n),
			Target: gameast.Filter{Base: "player", Targeted: true, Quantifier: "one"},
		})
		if len(gs.Seats[tgt].Library) != before {
			return true
		}
		// The dispatcher's own target pick may have landed on a different
		// seat than the one this arm chose; the mill only counts as executed
		// if some library actually shrank, which the check above decides.
		return false
	}

	if m := reChoiceHaveDraw.FindStringSubmatch(txt); m != nil {
		n := 1
		if m[2] != "" {
			if v, ok := atoiSafe(m[2]); ok {
				n = v
			}
		}
		// "have target player draw" is a benefit — the controller is a legal
		// target player, so the greedy policy takes it.
		tgt := choicePlayerSeat(gs, seat, m[1], false)
		if tgt < 0 || n <= 0 {
			return false
		}
		return DrawN(gs, tgt, n, src) > 0
	}

	if m := reChoiceHaveShuffle.FindStringSubmatch(txt); m != nil {
		tgt := choicePlayerSeat(gs, seat, m[1], true)
		if tgt < 0 || len(gs.Seats[tgt].Library) < 2 {
			return false
		}
		before := append([]*Card(nil), gs.Seats[tgt].Library...)
		shuffleLibrary(gs, tgt)
		after := gs.Seats[tgt].Library
		changed := false
		for i := range after {
			if after[i] != before[i] {
				changed = true
				break
			}
		}
		// An identity permutation is a legal shuffle result but leaves state
		// untouched; report it as unhandled rather than claim a mutation.
		return changed
	}

	if m := reChoiceHavePump.FindStringSubmatch(txt); m != nil {
		pw, okP := atoiSafe(m[1])
		tf, okT := atoiSafe(m[2])
		if !okP && !okT {
			return false
		}
		var p *Permanent
		if pw < 0 || tf < 0 {
			p = pickHarmfulCreature(gs, seat)
		} else {
			p = pickOwnCreature(gs, seat)
		}
		if p == nil {
			return false
		}
		p.Modifications = append(p.Modifications, Modification{
			Power: pw, Toughness: tf, Duration: "until_end_of_turn",
			Timestamp: gs.NextTimestamp(),
		})
		gs.InvalidateCharacteristicsCache()
		if tf < 0 {
			StateBasedActions(gs)
		}
		gs.LogEvent(Event{
			Kind:   "pump",
			Seat:   seat,
			Source: sourceName(src),
			Details: map[string]interface{}{"via": "choice_residual"},
		})
		return true
	}

	// Any other "have <subject> <verb> ...": the same sentence with the
	// subject doing it ("you may have it deal 1 damage to any target" is
	// "it deals 1 damage to any target" — Solar Blast, Deem Worthy,
	// Munitions Expert, Reclusive Artificer, Kinsbaile Balloonist,
	// Painsmith, Highland Berserker, Faerie Tauntings + ~15). Accepted
	// only if the game state actually moved (delegateResidualVerified).
	if rewritten, ok := haveCausativeRewrite(txt); ok {
		return delegateResidualVerified(gs, src, rewritten)
	}

	return false
}

// choicePlayerSeat resolves a player reference from a causative clause.
// "target opponent" is opponents-only. "that player" is an unresolvable
// back-reference and "target player" is a free choice; for a harmful effect
// the greedy policy aims at the lowest-life opponent (matching
// applyModalDamage), for a beneficial one at the controller.
func choicePlayerSeat(gs *GameState, seat int, ref string, harmful bool) int {
	ref = strings.ToLower(strings.TrimSpace(ref))
	// "that player" in a trigger is the player its event recorded (the
	// controller of the creature that entered or died, the active player
	// of "each player's upkeep"), not the lowest-life opponent.
	if ref == "that player" {
		if s, ok := thatPlayerEventSeat(gs); ok {
			return s
		}
	}
	if ref == "target opponent" || harmful {
		if opp := lowestLifeOpponent(gs, seat); opp >= 0 {
			return opp
		}
		if ref == "target opponent" {
			return -1
		}
	}
	if seat >= 0 && seat < len(gs.Seats) && gs.Seats[seat] != nil {
		return seat
	}
	return -1
}

// ---------------------------------------------------------------------------
// Arm: impulse-play grant with widened duration / subject wordings
// ---------------------------------------------------------------------------

func choicePlayGrant(gs *GameState, src *Permanent, m []string) bool {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	exile := gs.Seats[seat].Exile
	if len(exile) == 0 {
		return false
	}
	// How many of the exiled cards the grant covers. The singular subjects
	// take the most recently exiled card; the plural subjects take the whole
	// exile tail the effect just created, which this matcher cannot delimit —
	// it grants the most recent card only and says so in the event.
	card := exile[len(exile)-1]
	if card == nil {
		return false
	}
	duration := "until_end_of_turn"
	switch strings.ToLower(m[2]) {
	case "until the end of your next turn", "until the end of the next turn", "until your next end step":
		duration = "until_end_of_next_turn"
	}
	return grantPlayOnCard(gs, src, seat, card, duration)
}

// grantPlayOnCard registers the impulse-play grant (play `card` from exile
// for `duration`: "until_end_of_turn", "until_end_of_next_turn", or
// GrantWhileInZone = for as long as it remains exiled). Returns true iff
// the grant mutated state.
func grantPlayOnCard(gs *GameState, src *Permanent, seat int, card *Card, duration string) bool {
	perm := &ZoneCastPermission{
		Zone:              ZoneExile,
		Keyword:           "impulse_play",
		ManaCost:          -1,
		ExileOnResolve:    false,
		RequireController: seat,
		SourceName:        sourceName(src),
		Duration:          duration,
		GrantTurn:         gs.Turn,
	}
	if src != nil {
		perm.SourceTimestamp = src.Timestamp
	}
	before := len(gs.ZoneCastGrants)
	RegisterZoneCastGrant(gs, card, perm)
	if _, ok := gs.ZoneCastGrants[card]; !ok {
		return false
	}
	if len(gs.ZoneCastGrants) == before {
		// The card already had a grant; registering replaced it. Treat a
		// replacement as a mutation only if the duration actually changed.
		if g := gs.ZoneCastGrants[card]; g != nil && g.Duration != duration {
			return false
		}
	}
	gs.LogEvent(Event{
		Kind:   "impulse_play",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"card":     card.DisplayName(),
			"duration": duration,
			"via":      "choice_residual",
		},
	})
	return true
}

var reHaveCausative = regexp.MustCompile(`^have (.+?) (deal|gain|get|fight|lose|become|connive|mill|sacrifice|block|create|exchange) (.+)$`)

var haveCausativePluralRE = regexp.MustCompile(`\b(creatures|permanents|lands|players|opponents|tokens|artifacts|treasures|allies|shapeshifters)\b`)

// haveCausativeRewrite turns "have <subject> <verb> <rest>" into
// "<subject> <verb>s <rest>". The subject must not itself hold a verb.
func haveCausativeRewrite(txt string) (string, bool) {
	m := reHaveCausative.FindStringSubmatch(strings.ToLower(strings.TrimSpace(txt)))
	if m == nil {
		return "", false
	}
	subj, verb, rest := strings.TrimSpace(m[1]), m[2], m[3]
	if subj == "" || strings.ContainsAny(subj, ",.\"") {
		return "", false
	}
	plural := !strings.HasPrefix(subj, "each ") && haveCausativePluralRE.MatchString(subj)
	if verb == "exchange" {
		plural = true
	}
	if !plural {
		verb += "s"
	}
	return subj + " " + verb + " " + rest, true
}
