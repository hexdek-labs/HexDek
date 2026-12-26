package gameengine

import (
	"regexp"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// resolveLifeDrawResidual — r179 coverage for the card-draw / discard / life
// family of raw-text AST residuals (parsed_effect_residual, parsed_tail,
// untyped_effect, if_intervening_tail), all of which funnel into
// resolveResidualByText.
//
// Scope discipline (deliberate, see NOTES.md):
//
//   - Every pattern here is ANCHORED AT BOTH ENDS. A prefix match that
//     executes the first clause and silently drops the rest would hide the
//     dropped clause from the telemetry census, which is the exact failure
//     mode this work exists to remove. "draw a card, then transform this
//     creature" therefore does NOT match — it stays false and stays visible.
//
//   - A pattern is only implemented when the amount is DETERMINATE from the
//     text alone. "draw x cards", "you gain that much life", "you gain life
//     equal to its toughness" all reference a value the raw string does not
//     carry; guessing a number is worse than reporting non-coverage, so they
//     return false.
//
//   - Nothing here logs-and-returns-true. Every true is backed by a call to a
//     canonical primitive (gs.drawOne / GainLife / LoseLife / discardN /
//     DiscardCard) against a validated seat with a positive amount. The
//     primitives own the §614 replacement chains and the life_gained /
//     life_lost / card_drawn trigger fan-out; a raw Seat.Life write would
//     skip all of it.
//
// Returns true iff game state was mutated.
// ---------------------------------------------------------------------------

var (
	// ldNum is the shared count token: a numeral or an English number word.
	ldNum = `(\d+|an?|one|two|three|four|five|six|seven|eight|nine|ten)`

	// "draw a card" / "you draw two cards" / "draw three cards instead" /
	// "draw an additional card" / "you may draw a card".
	reLDDraw = regexp.MustCompile(`(?i)^(you )?(may )?draw ` + ldNum +
		` (?:additional )?cards?(?: instead)?\.?$`)

	// "you gain 2 life" / "you gain 4 life instead".
	reLDGainLife = regexp.MustCompile(`(?i)^you gain ` + ldNum + ` life(?: instead)?\.?$`)

	// "you lose 2 life".
	reLDLoseLife = regexp.MustCompile(`(?i)^you lose ` + ldNum + ` life\.?$`)

	// "each opponent loses N life" / "... and you gain M life" (Vengeful
	// Dead, Cruel Celebrant) and "you draw N cards and you lose M life"
	// (Midnight Entourage, Undead Augur): the drain / Phyrexian-draw
	// shapes of the "this creature or another <X> dies" triggers.
	reLDEachOppLoses = regexp.MustCompile(`(?i)^each opponent loses ` + ldNum + ` life(?: and you gain ` + ldNum + ` life)?\.?$`)
	reLDDrawAndLose  = regexp.MustCompile(`(?i)^(?:you )?draw ` + ldNum + ` cards? and you lose ` + ldNum + ` life\.?$`)

	// "you lose half your life, rounded up". The rounding direction must be
	// stated explicitly — an unqualified "half your life" is left unmatched
	// rather than guessed.
	reLDLoseHalf = regexp.MustCompile(`(?i)^you lose half your life,? rounded (up|down)\.?$`)

	// "you lose all but 1 life".
	reLDLoseAllBut = regexp.MustCompile(`(?i)^you lose all but ` + ldNum + ` life\.?$`)

	// "discard a card" / "you discard two cards". Bare count only; "discard
	// any number of cards" and "discard it" are excluded on purpose.
	reLDDiscard = regexp.MustCompile(`(?i)^(?:you )?discard ` + ldNum + ` cards?\.?$`)

	// "discard your hand".
	reLDDiscardHand = regexp.MustCompile(`(?i)^discard your hand\.?$`)

	// "discard your hand, then draw seven cards" / "discard your hand and
	// draw four cards". Distinct from reResDiscardDraw ("discard N cards,
	// then draw that many") — here the draw count is a stated literal and
	// does not depend on how many cards were actually pitched.
	reLDDiscardHandDraw = regexp.MustCompile(`(?i)^discard your hand[,.]? (?:then |and )draw ` +
		ldNum + ` cards?\.?$`)

	// Looting: "draw a card, then discard a card" / "draw two cards, then
	// discard one of them" / "draw two cards. then you may discard two cards".
	reLDDrawDiscard = regexp.MustCompile(`(?i)^(?:you )?draw ` + ldNum +
		` cards?[,.] (?:then )?(?:you may )?discard ` + ldNum + ` (of them|cards?)\.?$`)

	// "draw a card, then you lose life equal to the number of cards in your
	// hand" (and the gain-life twin). Determinate: the count is the hand size
	// AFTER the draw.
	reLDDrawThenHandSizeLife = regexp.MustCompile(`(?i)^draw ` + ldNum +
		` cards?,? (?:then )?you (gain|lose) life equal to the number of cards in your hand\.?$`)
)

// ldCount parses a numeral or English number word. "a"/"an"/"one" are 1.
func ldCount(s string) (int, bool) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	if s == "an" {
		return 1, true
	}
	return wordToInt(s)
}

// ldDrawN performs n draws for seat through the canonical gs.drawOne and
// returns the cards that were actually drawn. A draw from an empty library
// is NOT skipped: drawOne sets AttemptedEmptyDraw, which is the §704 loss
// state being armed, so a short library still mutates game state. The
// returned slice is therefore shorter than n in that case — callers that
// chain off the drawn cards ("discard one of them") must use the slice, not n.
func ldDrawN(gs *GameState, seat, n int) []*Card {
	drawn := make([]*Card, 0, n)
	for i := 0; i < n; i++ {
		if c, ok := gs.drawOne(seat); ok && c != nil {
			drawn = append(drawn, c)
		}
	}
	return drawn
}

func resolveLifeDrawResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	s := gs.Seats[seat]
	raw = strings.TrimSpace(raw)
	srcName := sourceName(src)

	// --- draw N -------------------------------------------------------
	if m := reLDDraw.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[3])
		if !ok || n <= 0 {
			return false
		}
		// "you may draw" — drawing is pure upside EXCEPT from an empty
		// library, where taking the optional draw would arm the §704 loss
		// state for no gain. Declining mutates nothing, so report false and
		// leave the node on the census rather than claiming a no-op as work.
		if m[2] != "" && len(s.Library) == 0 {
			return false
		}
		drawn := ldDrawN(gs, seat, n)
		gs.LogEvent(Event{Kind: "draw", Seat: seat, Target: seat, Source: srcName, Amount: len(drawn)})
		return true
	}

	// --- each opponent loses N life [and you gain M life] ---------------
	if m := reLDEachOppLoses.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		if !ok || n <= 0 {
			return false
		}
		gain := 0
		if m[2] != "" {
			if gain, ok = ldCount(m[2]); !ok {
				return false
			}
		}
		for i, o := range gs.Seats {
			if i == seat || o == nil || o.Lost || o.LeftGame {
				continue
			}
			LoseLife(gs, i, n, srcName)
		}
		if gain > 0 {
			GainLife(gs, seat, gain, srcName)
		}
		return true
	}

	// --- you draw N cards and you lose M life ---------------------------
	if m := reLDDrawAndLose.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		lose, ok2 := ldCount(m[2])
		if !ok || !ok2 || n <= 0 || lose <= 0 {
			return false
		}
		drawn := ldDrawN(gs, seat, n)
		gs.LogEvent(Event{Kind: "draw", Seat: seat, Target: seat, Source: srcName, Amount: len(drawn)})
		LoseLife(gs, seat, lose, srcName)
		return true
	}

	// --- you gain N life ----------------------------------------------
	if m := reLDGainLife.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		if !ok || n <= 0 {
			return false
		}
		GainLife(gs, seat, n, srcName)
		return true
	}

	// --- you lose N life ------------------------------------------------
	if m := reLDLoseLife.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		if !ok || n <= 0 {
			return false
		}
		LoseLife(gs, seat, n, srcName)
		return true
	}

	// --- you lose half your life, rounded up/down -----------------------
	if m := reLDLoseHalf.FindStringSubmatch(raw); m != nil {
		life := s.Life
		if life <= 0 {
			return false
		}
		var n int
		if strings.EqualFold(m[1], "up") {
			n = life - life/2
		} else {
			n = life / 2
		}
		if n <= 0 {
			return false
		}
		LoseLife(gs, seat, n, srcName)
		return true
	}

	// --- you lose all but N life ----------------------------------------
	if m := reLDLoseAllBut.FindStringSubmatch(raw); m != nil {
		keep, ok := ldCount(m[1])
		if !ok {
			return false
		}
		n := s.Life - keep
		if n <= 0 {
			return false
		}
		LoseLife(gs, seat, n, srcName)
		return true
	}

	// --- discard your hand, then draw N ---------------------------------
	// Checked before the bare "discard your hand" arm: both are anchored, so
	// they cannot both match, but keeping the longer shape first documents
	// the intent.
	if m := reLDDiscardHandDraw.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		if !ok || n < 0 {
			return false
		}
		discarded := discardN(gs, seat, len(s.Hand), "")
		drawn := ldDrawN(gs, seat, n)
		if discarded == 0 && len(drawn) == 0 && len(s.Library) > 0 {
			return false
		}
		gs.LogEvent(Event{Kind: "discard_draw", Seat: seat, Source: srcName, Amount: len(drawn)})
		return true
	}

	// --- discard your hand ----------------------------------------------
	if reLDDiscardHand.MatchString(raw) {
		if len(s.Hand) == 0 {
			return false
		}
		n := discardN(gs, seat, len(s.Hand), "")
		gs.LogEvent(Event{Kind: "discard", Seat: seat, Source: srcName, Amount: n})
		return true
	}

	// --- discard N ------------------------------------------------------
	// Discard is from HAND. (The already-fixed reResDiscardDraw bug milled
	// the library top instead; discardN -> DiscardCard is the hand path.)
	if m := reLDDiscard.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		if !ok || n <= 0 || len(s.Hand) == 0 {
			return false
		}
		moved := discardN(gs, seat, n, "")
		if moved == 0 {
			return false
		}
		gs.LogEvent(Event{Kind: "discard", Seat: seat, Source: srcName, Amount: moved})
		return true
	}

	// --- draw N, then discard M (looting / rummage-after-draw) ----------
	if m := reLDDrawDiscard.FindStringSubmatch(raw); m != nil {
		dn, ok1 := ldCount(m[1])
		mn, ok2 := ldCount(m[2])
		if !ok1 || !ok2 || dn <= 0 || mn <= 0 {
			return false
		}
		drawn := ldDrawN(gs, seat, dn)
		if strings.EqualFold(m[3], "of them") {
			// "discard one of them" is restricted to the cards just drawn —
			// discardN would take hand[0], which is usually an older card.
			for i := 0; i < mn && i < len(drawn); i++ {
				DiscardCard(gs, drawn[i], seat)
			}
		} else {
			discardN(gs, seat, mn, "")
		}
		gs.LogEvent(Event{Kind: "draw_discard", Seat: seat, Source: srcName, Amount: len(drawn)})
		return true
	}

	// --- draw N, then gain/lose life equal to hand size -----------------
	if m := reLDDrawThenHandSizeLife.FindStringSubmatch(raw); m != nil {
		n, ok := ldCount(m[1])
		if !ok || n <= 0 {
			return false
		}
		ldDrawN(gs, seat, n)
		amount := len(s.Hand) // after the draw, per the printed ordering
		if amount <= 0 {
			// The draw itself already mutated state (hand gain, or the empty
			// -library loss flag), so this is still handled.
			return true
		}
		if strings.EqualFold(m[2], "gain") {
			GainLife(gs, seat, amount, srcName)
		} else {
			LoseLife(gs, seat, amount, srcName)
		}
		return true
	}

	return false
}
