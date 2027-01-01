package gameengine

// residual_zonemove_r179.go — the ZONE MOVEMENT lane of the raw-text
// residual matcher (`resolveResidualByText`, resolve_helpers.go).
//
// Four AST Modification kinds dump an unparsed oracle clause into the
// engine as raw text: parsed_effect_residual, parsed_tail, untyped_effect
// and if_intervening_tail. The great majority of those clauses match no
// arm in the matcher and the card silently does nothing. This file covers
// the return / exile / search / mill / tuck family.
//
// Two rules govern every arm here.
//
//  1. NO LOG-ONLY ARMS. resolveZoneMoveResidual returns true only when
//     the game state actually changed. Every arm delegates to a canonical
//     primitive (ResolveEffect over a gameast node, MoveCard, or
//     BouncePermanent/ExilePermanent via resolveBounce/resolveExile) and
//     then VERIFIES the move with a zone-occupancy witness
//     (zmZoneCounts). A recognized wording that could not execute —
//     empty graveyard, no legal target, fail-to-find — returns false so
//     the node stays visible on the residual telemetry census. The
//     precise bug class this file exists to remove is
//     `gs.LogEvent(...); return true` (see reResReturnFromGY, which logs
//     `return_from_gy` and returns nothing to anywhere).
//
//  2. NO HAND-ROLLED BATTLEFIELD EXITS. Zone movement is this engine's
//     most dangerous surface: ad-hoc `removePermanent(src)` + "insert
//     src.Card somewhere" has produced repeated card-duplication and
//     card-vanishing bugs (Dread 2026-05-08, Adric, God-Eternal Oketra
//     r47, Cerulean Sphinx r41). Nothing in this file removes a
//     permanent from the battlefield by hand. Battlefield exits go
//     through resolveBounce/resolveExile (→ BouncePermanent /
//     ExilePermanent, the canonical APIs that run the §614 replacement
//     chain, the commander-zone redirect, aura detach and LTB
//     triggers). Non-battlefield moves (graveyard → hand / battlefield /
//     library, library → anywhere) go through MoveCard or the
//     gameast Recurse / Reanimate / Tutor resolvers.
//
// Anything whose referent is not recoverable from the clause alone —
// "exile it instead", "put those cards onto the battlefield", "return it
// to the battlefield transformed" — is deliberately NOT matched. A
// replacement effect ("… instead") is not an effect at all and cannot be
// executed from a resolution-time residual.

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// resolveZoneMoveResidual is the lane entry point. Returns true only if
// game state was mutated.
func resolveZoneMoveResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	s := zmNormalize(raw)
	if s == "" {
		return false
	}

	// Compound arms are tried before the single-clause guard, because
	// they legitimately contain the ", then" / "you may" markers the
	// guard rejects.
	if zmSearchLibrary(gs, src, s) {
		return true
	}
	if zmMillThenRecur(gs, src, s) {
		return true
	}

	if zmUnexecutable(s) {
		return false
	}

	switch {
	case strings.HasPrefix(s, "return "):
		return zmReturnClause(gs, src, s)
	case strings.HasPrefix(s, "put "):
		return zmPutClause(gs, src, s)
	case strings.HasPrefix(s, "shuffle "):
		return zmShuffleClause(gs, src, s)
	case strings.HasPrefix(s, "exile "):
		return zmExileClause(gs, src, s)
	}
	return false
}

// ---------------------------------------------------------------------------
// Normalization and the unexecutable-wording guard
// ---------------------------------------------------------------------------

var zmSpaceRE = regexp.MustCompile(`\s+`)

func zmNormalize(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.Trim(s, "\"")
	s = strings.TrimRight(s, " .")
	s = zmSpaceRE.ReplaceAllString(s, " ")
	// The parser emits the curly apostrophe for some corpus rows.
	s = strings.ReplaceAll(s, "’", "'")
	return strings.TrimSpace(s)
}

// zmUnexecutableMarkers are substrings that make a zone-move clause
// impossible to execute faithfully from the text alone. Each is a
// deliberate skip: the node stays on the residual census rather than
// being resolved wrongly.
var zmUnexecutableMarkers = []string{
	// Replacement effects, not effects. "exile it instead", "put it onto
	// the battlefield instead of putting it into your graveyard" — these
	// modify a zone change that is happening elsewhere; a resolution-time
	// handler has no event to replace.
	"instead",
	// Conditional / optional / costed clauses.
	"unless", " if ", "you may pay", "rather than",
	// Unbound or state-derived counts.
	"where x", " x ", "that many", "half ", "equal to", "for each",
	"total mana value", "total power", "different names", "different mana values",
	// Referents a bare clause cannot resolve.
	"those cards", "that card", "these cards", "the rest", "them to", "one of them",
	"from among", "this way", "exiled with", "chosen this way", "the chosen",
	"revealed this way", "milled this way", "put there", "outside the game",
	// Battlefield-entry modifiers with no primitive behind them here.
	"transformed", "face down", "face-down", "flipped", "attached to",
	"perpetually", " counter on", "with a finality", "and attacking",
	// Compound subjects / chained second effects.
	" and ", ", then ", ". then ", "except", "at random", "in any order",
	"in a random order", "separate them",
	// Zones this lane does not model.
	"command zone", "third from the top", "hand, and library",
}

func zmUnexecutable(s string) bool {
	for _, m := range zmUnexecutableMarkers {
		if strings.Contains(s, m) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Mutation witness
// ---------------------------------------------------------------------------

// zmZoneCounts snapshots the per-seat zone occupancy vector. Any real
// zone move inside this lane changes at least one entry: battlefield →
// hand, graveyard → battlefield, library → hand, graveyard → library,
// battlefield → exile all shift two counts (a token leaving the
// battlefield shifts one). Arms use it as the "did I actually mutate
// game state" witness so a recognized-but-inert clause returns false.
func zmZoneCounts(gs *GameState) []int {
	out := make([]int, 0, len(gs.Seats)*6+1)
	for _, s := range gs.Seats {
		if s == nil {
			out = append(out, -1, -1, -1, -1, -1, -1)
			continue
		}
		out = append(out,
			len(s.Battlefield), len(s.Hand), len(s.Library),
			len(s.Graveyard), len(s.Exile), len(s.CommandZone))
	}
	out = append(out, len(gs.Stack))
	return out
}

func zmCountsEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// zmWitness runs fn and reports whether the zone-occupancy vector moved.
func zmWitness(gs *GameState, fn func()) bool {
	before := zmZoneCounts(gs)
	fn()
	return !zmCountsEqual(before, zmZoneCounts(gs))
}

// ---------------------------------------------------------------------------
// Subject parsing: "<quantifier> [target] <noun> [control] [mana value]"
// ---------------------------------------------------------------------------

// zmSubject is a parsed noun phrase.
type zmSubject struct {
	Filter gameast.Filter
	Count  int  // upper bound; meaningless when All
	All    bool // "all" / "each" / "any number of"
}

var zmManaValueRE = regexp.MustCompile(`^(.*?) with mana value (\d+) or (less|greater)$`)

// zmParseSubject parses a noun phrase into a filter. cardSide selects the
// card-type vocabulary (graveyard/library queries) over the
// battlefield-permanent vocabulary. Returns ok=false for any phrase whose
// noun or quantifier this lane does not model.
func zmParseSubject(phrase string, cardSide bool) (zmSubject, bool) {
	s := strings.TrimSpace(phrase)
	if s == "" {
		return zmSubject{}, false
	}
	out := zmSubject{Count: 1}
	quant := "one"

	switch {
	case strings.HasPrefix(s, "any number of "):
		s, out.All, quant = strings.TrimPrefix(s, "any number of "), true, "all"
	case strings.HasPrefix(s, "all "):
		s, out.All, quant = strings.TrimPrefix(s, "all "), true, "all"
	case strings.HasPrefix(s, "each "):
		s, out.All, quant = strings.TrimPrefix(s, "each "), true, "all"
	case strings.HasPrefix(s, "one or two "):
		s, out.Count, quant = strings.TrimPrefix(s, "one or two "), 2, "up_to_n"
	case strings.HasPrefix(s, "up to "):
		rest := strings.TrimPrefix(s, "up to ")
		word, tail, found := strings.Cut(rest, " ")
		n, ok := wordToInt(word)
		if !found || !ok || n <= 0 {
			return zmSubject{}, false
		}
		s, out.Count, quant = tail, n, "up_to_n"
	default:
		word, tail, found := strings.Cut(s, " ")
		if n, ok := wordToInt(word); ok && found {
			switch word {
			case "a", "an":
				s, out.Count, quant = tail, 1, "one"
			default:
				s, out.Count, quant = tail, n, "n"
			}
		}
	}

	s = strings.TrimPrefix(s, "target ")
	// "another"/"other" carry an exclusion this lane does not model
	// (the pick must skip the source); refuse rather than over-target.
	if strings.HasPrefix(s, "another ") || strings.HasPrefix(s, "other ") {
		return zmSubject{}, false
	}
	// "the" is only ever a referent here ("the exiled cards", "the
	// chosen card"); those are already refused by zmUnexecutable, but
	// keep the guard local too.
	if strings.HasPrefix(s, "the ") || strings.HasPrefix(s, "this ") ||
		strings.HasPrefix(s, "that ") || strings.HasPrefix(s, "those ") {
		return zmSubject{}, false
	}

	// Control suffix.
	switch {
	case strings.HasSuffix(s, " you control"):
		s = strings.TrimSuffix(s, " you control")
		out.Filter.YouControl = true
	case strings.HasSuffix(s, " your opponents control"):
		s = strings.TrimSuffix(s, " your opponents control")
		out.Filter.OpponentControls = true
	case strings.HasSuffix(s, " an opponent controls"):
		s = strings.TrimSuffix(s, " an opponent controls")
		out.Filter.OpponentControls = true
	case strings.HasSuffix(s, " you don't control"):
		// Modelled by neither filter flag — refuse.
		return zmSubject{}, false
	}

	// Per-card mana-value constraint ("creature card with mana value 3 or
	// less"). Aggregate forms ("total mana value") are refused by the
	// unexecutable guard.
	if m := zmManaValueRE.FindStringSubmatch(s); m != nil {
		n, ok := wordToInt(m[2])
		if !ok {
			return zmSubject{}, false
		}
		op := "<="
		if m[3] == "greater" {
			op = ">="
		}
		s = strings.TrimSpace(m[1])
		mv := n
		out.Filter.ManaValueOp = op
		out.Filter.ManaValue = &mv
	}

	base, extra, ok := zmNounToBase(s, cardSide)
	if !ok {
		return zmSubject{}, false
	}
	out.Filter.Base = base
	out.Filter.Extra = append(out.Filter.Extra, extra...)
	out.Filter.Quantifier = quant
	if quant == "n" || quant == "up_to_n" {
		out.Filter.Count = gameast.NumInt(out.Count)
	}
	return out, true
}

// zmBattlefieldNouns maps a battlefield noun phrase to a matchesPermanent
// base. Only shapes the permanent-side filter matcher actually understands
// are listed.
var zmBattlefieldNouns = map[string]string{
	"creature": "creature", "creatures": "creature",
	"permanent": "permanent", "permanents": "permanent",
	"nonland permanent": "nonland permanent", "nonland permanents": "nonland permanent",
	"noncreature permanent": "noncreature permanent", "noncreature permanents": "noncreature permanent",
	"nontoken permanent": "nontoken permanent", "nontoken permanents": "nontoken permanent",
	"artifact": "artifact", "artifacts": "artifact",
	"enchantment": "enchantment", "enchantments": "enchantment",
	"land": "land", "lands": "land",
	"planeswalker": "planeswalker", "planeswalkers": "planeswalker",
	"creature or planeswalker":      "creature or planeswalker",
	"creatures or planeswalkers":    "creature or planeswalker",
	"artifact or creature":          "artifact or creature",
	"artifacts and/or creatures":    "artifact or creature",
	"artifact and/or creature":      "artifact or creature",
	"creature or enchantment":       "creature or enchantment",
	"creatures and/or enchantments": "creature or enchantment",
	"artifact or enchantment":       "artifact or enchantment",
	"creature or land":              "creature or land",
	"aura":                          "aura",
	"auras":                         "aura",
	"equipment":                     "equipment",
}

// zmCardNouns maps a card-type noun phrase (graveyard / library queries)
// to a cardMatchesTutorFilter base.
var zmCardNouns = map[string]string{
	"card": "card", "cards": "card",
	"creature card": "creature", "creature cards": "creature",
	"land card": "land", "land cards": "land",
	"basic land card": "basic land", "basic land cards": "basic land",
	"permanent card": "permanent", "permanent cards": "permanent",
	"artifact card": "artifact", "artifact cards": "artifact",
	"enchantment card": "enchantment", "enchantment cards": "enchantment",
	"planeswalker card": "planeswalker", "planeswalker cards": "planeswalker",
	"instant card": "instant", "instant cards": "instant",
	"sorcery card": "sorcery", "sorcery cards": "sorcery",
	"instant or sorcery card":        "instant or sorcery",
	"instant or sorcery cards":       "instant or sorcery",
	"creature or land card":          "creature or land",
	"creature or land cards":         "creature or land",
	"creature or planeswalker card":  "creature or planeswalker",
	"creature or planeswalker cards": "creature or planeswalker",
	"artifact or enchantment card":   "artifact or enchantment",
	"artifact or enchantment cards":  "artifact or enchantment",
	"aura or equipment card":         "aura or equipment",
	"aura or equipment cards":        "aura or equipment",
	"aura card":                      "aura", "aura cards": "aura",
	"equipment card": "equipment", "equipment cards": "equipment",
	"nonland card": "nonland", "nonland cards": "nonland",
	"nonland permanent card":  "nonland permanent",
	"nonland permanent cards": "nonland permanent",
}

// zmNounToBase resolves a bare noun phrase to a filter base plus any
// leading state adjectives (tapped / untapped / attacking) that
// matchesPermanent honors as Extra.
func zmNounToBase(noun string, cardSide bool) (string, []string, bool) {
	n := strings.TrimSpace(noun)
	var extra []string
	for {
		switch {
		case strings.HasPrefix(n, "tapped "):
			n, extra = strings.TrimPrefix(n, "tapped "), append(extra, "tapped")
			continue
		case strings.HasPrefix(n, "untapped "):
			n, extra = strings.TrimPrefix(n, "untapped "), append(extra, "untapped")
			continue
		case strings.HasPrefix(n, "attacking "):
			n, extra = strings.TrimPrefix(n, "attacking "), append(extra, "attacking")
			continue
		case strings.HasPrefix(n, "nontoken "):
			// "return all nontoken creatures to their owners' hands"
			// (Perplexing Test; tape r12 g1104 #278).
			n, extra = strings.TrimPrefix(n, "nontoken "), append(extra, "nontoken")
			continue
		}
		break
	}
	// "all creature tokens" (Perplexing Test): the token-ness is a
	// matchesPermanent Extra; the noun before it is the base.
	if !cardSide {
		if t, ok := strings.CutSuffix(n, " tokens"); ok {
			n, extra = t, append(extra, "token")
		} else if t, ok := strings.CutSuffix(n, " token"); ok {
			n, extra = t, append(extra, "token")
		}
	}
	// A state adjective means a battlefield object; refuse it on the
	// card side where it has no meaning.
	if cardSide && len(extra) > 0 {
		return "", nil, false
	}
	table := zmBattlefieldNouns
	if cardSide {
		table = zmCardNouns
	}
	base, ok := table[n]
	if !ok {
		return "", nil, false
	}
	return base, extra, true
}

// ---------------------------------------------------------------------------
// "return ..." — bounce, recurse, reanimate
// ---------------------------------------------------------------------------

var (
	zmSelfRefs = map[string]bool{
		"~": true, "this card": true, "this creature": true,
		"this permanent": true, "this equipment": true, "this artifact": true,
		"this enchantment": true, "this land": true, "this aura": true,
	}
	zmOwnersHandRE = regexp.MustCompile(`^(?:its|their|the)\s+owners?'?s?\s+hands?$`)
)

// zmReturnClause handles "return <subject> [from <zone>] to <dest>".
func zmReturnClause(gs *GameState, src *Permanent, s string) bool {
	body := strings.TrimPrefix(s, "return ")
	idx := strings.LastIndex(body, " to ")
	if idx < 0 {
		return false
	}
	head, dest := body[:idx], body[idx+len(" to "):]
	subject, fromZone := head, ""
	if fi := strings.LastIndex(head, " from "); fi >= 0 {
		subject, fromZone = head[:fi], head[fi+len(" from "):]
	}
	subject = strings.TrimSpace(subject)
	dest = strings.TrimSpace(dest)
	dest = strings.TrimSuffix(dest, " under your control")

	isHand := zmOwnersHandRE.MatchString(dest) || dest == "your hand" || dest == "their hand"
	tapped := dest == "the battlefield tapped"
	isBattlefield := dest == "the battlefield" || tapped

	switch fromZone {
	case "":
		// Battlefield → owner's hand. The only bare-referent form this
		// lane accepts is the SOURCE itself ("return ~ to its owner's
		// hand"); any other "it"/"that card" has no recoverable referent.
		if !isHand {
			return false
		}
		if zmSelfRefs[subject] {
			return zmWitness(gs, func() {
				ResolveEffect(gs, src, &gameast.Bounce{
					Target: gameast.Filter{Base: "self"},
					To:     "owners_hand",
				})
			})
		}
		sub, ok := zmParseSubject(subject, false)
		if !ok {
			return false
		}
		return zmWitness(gs, func() {
			ResolveEffect(gs, src, &gameast.Bounce{Target: sub.Filter, To: "owners_hand"})
		})

	case "your graveyard":
		sub, ok := zmParseSubject(subject, true)
		if !ok {
			return false
		}
		switch {
		case isHand && dest != "their hand":
			return zmRecurseN(gs, src, sub, "hand")
		case isBattlefield:
			return zmReanimateN(gs, src, sub, tapped)
		}
		return false

	case "an opponent's graveyard", "a graveyard", "their graveyard":
		// Only the graveyard → that player's own hand shape is safe here:
		// the destination seat is unambiguous and MoveCard is the
		// canonical non-battlefield mover.
		if dest != "their hand" {
			return false
		}
		sub, ok := zmParseSubject(subject, true)
		if !ok {
			return false
		}
		return zmMoveFromGraveyards(gs, src, sub, gs.Opponents(src.Controller), "hand", "residual_return_opp_gy_to_hand")
	}
	return false
}

// zmRecurseN pulls up to N matching cards out of the controller's
// graveyard into hand via the canonical gameast.Recurse resolver
// (MoveCard under the hood).
func zmRecurseN(gs *GameState, src *Permanent, sub zmSubject, dest string) bool {
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	n := sub.Count
	if sub.All {
		n = len(gs.Seats[seat].Graveyard)
	}
	moved := false
	for i := 0; i < n; i++ {
		did := zmWitness(gs, func() {
			ResolveEffect(gs, src, &gameast.Recurse{
				Query:       sub.Filter,
				FromZone:    "your_graveyard",
				Destination: dest,
			})
		})
		if !did {
			break
		}
		moved = true
	}
	return moved
}

// zmReanimateN returns up to N matching cards from the controller's
// graveyard to the battlefield via the canonical gameast.Reanimate
// resolver (which refuses non-permanent cards per CR 304.4 / 307.1 and
// runs the InstanceID uniqueness gate).
func zmReanimateN(gs *GameState, src *Permanent, sub zmSubject, tapped bool) bool {
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}
	destination := "battlefield"
	if tapped {
		destination = "battlefield_tapped"
	}
	n := sub.Count
	if sub.All {
		n = len(gs.Seats[seat].Graveyard)
	}
	moved := false
	for i := 0; i < n; i++ {
		did := zmWitness(gs, func() {
			ResolveEffect(gs, src, &gameast.Reanimate{
				Query:       sub.Filter,
				FromZone:    "your_graveyard",
				Destination: destination,
			})
		})
		if !did {
			break
		}
		moved = true
	}
	return moved
}

// zmMoveFromGraveyards moves matching cards out of the listed seats'
// graveyards through MoveCard — the universal non-battlefield zone-change
// entry point (§614 replacements, commander redirect, trigger dispatch).
// Each seat's own cards go to that seat's copy of `toZone`.
func zmMoveFromGraveyards(gs *GameState, src *Permanent, sub zmSubject, seats []int, toZone, reason string) bool {
	remaining := sub.Count
	if sub.All {
		remaining = 1 << 30
	}
	moved := false
	for _, seat := range seats {
		if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
			continue
		}
		// Snapshot before iterating — MoveCard mutates the slice.
		gy := append([]*Card(nil), gs.Seats[seat].Graveyard...)
		for _, c := range gy {
			if remaining <= 0 {
				return moved
			}
			if c == nil || !cardMatchesFilter(c, sub.Filter) {
				continue
			}
			if zmWitness(gs, func() {
				MoveCard(gs, c, seat, "graveyard", toZone, reason)
			}) {
				moved = true
				remaining--
			}
		}
	}
	return moved
}

// ---------------------------------------------------------------------------
// "put <subject> from your graveyard on top of / on the bottom of your library"
// ---------------------------------------------------------------------------

var zmPutGyToLibRE = regexp.MustCompile(
	`^put (.+?) from your graveyard on (?:the )?(top|bottom) of your library$`)

func zmPutClause(gs *GameState, src *Permanent, s string) bool {
	m := zmPutGyToLibRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	sub, ok := zmParseSubject(m[1], true)
	if !ok {
		return false
	}
	toZone := "library_top"
	if m[2] == "bottom" {
		toZone = "library_bottom"
	}
	return zmMoveFromGraveyards(gs, src, sub, []int{src.Controller}, toZone, "residual_gy_to_library")
}

// ---------------------------------------------------------------------------
// "shuffle <subject> from your graveyard into your library"
// ---------------------------------------------------------------------------

var zmShuffleGyRE = regexp.MustCompile(
	`^shuffle (.+?) from your graveyard into your library$`)

func zmShuffleClause(gs *GameState, src *Permanent, s string) bool {
	m := zmShuffleGyRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	sub, ok := zmParseSubject(m[1], true)
	if !ok {
		return false
	}
	// Cards go to the library (MoveCard), then the library is shuffled,
	// which is why the placement index is irrelevant here.
	//
	// r179 — this carried a CR number that says libraries are kept face
	// down and players can't reorder them: related subject, wrong claim,
	// since it is not the randomization rule. Removed rather than guessed
	// at, and the digits are deliberately not repeated here — the
	// internal/crcite scanners read any rule number in a comment as a
	// citation, so writing it to explain it would re-create it.
	if !zmMoveFromGraveyards(gs, src, sub, []int{src.Controller}, "library_bottom", "residual_shuffle_gy_into_library") {
		return false
	}
	shuffleLibrary(gs, src.Controller)
	return true
}

// ---------------------------------------------------------------------------
// "exile ..."
// ---------------------------------------------------------------------------

var zmExileLibTopRE = regexp.MustCompile(
	`^exile the top (card|\w+ cards) of your library$`)

func zmExileClause(gs *GameState, src *Permanent, s string) bool {
	// "exile the top card / the top three cards of your library" — the
	// library_top base that resolveExile knows how to drive.
	if m := zmExileLibTopRE.FindStringSubmatch(s); m != nil {
		n := 1
		if m[1] != "card" {
			word := strings.TrimSuffix(m[1], " cards")
			v, ok := wordToInt(word)
			if !ok || v <= 0 {
				return false
			}
			n = v
		}
		return zmWitness(gs, func() {
			ResolveEffect(gs, src, &gameast.Exile{
				Target: gameast.Filter{Base: "library_top", Count: gameast.NumInt(n)},
			})
		})
	}

	body := strings.TrimPrefix(s, "exile ")

	// "exile all opponents' graveyards" (Kaya's Guile), "exile each
	// opponent's graveyard", "exile all graveyards", "exile target
	// player's graveyard": every card in those graveyards, through
	// MoveCard.
	if seats, ok := zmWholeGraveyardSeats(gs, src, body); ok {
		return zmMoveFromGraveyards(gs, src, zmSubject{All: true}, seats, "exile", "residual_exile_graveyard")
	}

	// "exile <subject> from your graveyard" — graveyard exit, MoveCard.
	if head, ok := strings.CutSuffix(body, " from your graveyard"); ok {
		sub, parsed := zmParseSubject(head, true)
		if !parsed {
			return false
		}
		return zmMoveFromGraveyards(gs, src, sub, []int{src.Controller}, "exile", "residual_exile_from_gy")
	}

	// "exile <subject>" — battlefield permanents, via resolveExile →
	// ExilePermanent (the canonical battlefield-exit API).
	sub, parsed := zmParseSubject(body, false)
	if !parsed {
		return false
	}
	return zmWitness(gs, func() {
		ResolveEffect(gs, src, &gameast.Exile{Target: sub.Filter})
	})
}

// ---------------------------------------------------------------------------
// "search your library for <query>, [reveal ...,] put <it> <dest>[, then shuffle]"
// ---------------------------------------------------------------------------

var zmSearchRE = regexp.MustCompile(
	`^search your library for (.+?), ` +
		`(?:reveal (?:it|them|that card|those cards), )?` +
		`put (?:it|them|that card|those cards) ` +
		`(onto the battlefield tapped|onto the battlefield|into your hand|into your graveyard)` +
		`(?:, then shuffle)?$`)

func zmSearchLibrary(gs *GameState, src *Permanent, s string) bool {
	m := zmSearchRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	// The query half must still be a shape we model; "and/or" compounds,
	// "with different names", "that share a land type" and "where x is …"
	// all fail zmParseSubject and stay on the census.
	sub, ok := zmParseSubject(m[1], true)
	if !ok {
		return false
	}
	var dest string
	switch m[2] {
	case "onto the battlefield":
		dest = "battlefield"
	case "onto the battlefield tapped":
		dest = "battlefield_tapped"
	case "into your hand":
		dest = "hand"
	case "into your graveyard":
		dest = "graveyard"
	default:
		return false
	}
	count := sub.Count
	if sub.All {
		count = 0
	}
	tutor := &gameast.Tutor{
		Query:        sub.Filter,
		Destination:  dest,
		ShuffleAfter: true,
		Optional:     sub.All || sub.Filter.Quantifier == "up_to_n",
	}
	if count > 0 {
		tutor.Count = *gameast.NumInt(count)
	}
	return zmWitness(gs, func() { ResolveEffect(gs, src, tutor) })
}

// ---------------------------------------------------------------------------
// "mill N cards, then [you may] return <subject> from your graveyard to <dest>"
// ---------------------------------------------------------------------------

var zmMillThenRE = regexp.MustCompile(
	`^mill (\w+) cards?[,.] then (?:you may )?return (.+?) ` +
		`from your graveyard to (your hand|the battlefield tapped|the battlefield)$`)

func zmMillThenRecur(gs *GameState, src *Permanent, s string) bool {
	m := zmMillThenRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	n, ok := wordToInt(m[1])
	if !ok || n <= 0 {
		return false
	}
	sub, ok := zmParseSubject(m[2], true)
	if !ok {
		return false
	}
	// Self-mill first (CR mill = library → graveyard, routed through
	// resolveMill so the §614 mill doublers apply), then the recursion.
	milled := zmWitness(gs, func() {
		ResolveEffect(gs, src, &gameast.Mill{
			Count:  *gameast.NumInt(n),
			Target: gameast.Filter{Base: "you"},
		})
	})
	var recurred bool
	if m[3] == "your hand" {
		recurred = zmRecurseN(gs, src, sub, "hand")
	} else {
		recurred = zmReanimateN(gs, src, sub, m[3] == "the battlefield tapped")
	}
	return milled || recurred
}

// zmWholeGraveyardSeats reads "all opponents' graveyards" / "each
// opponent's graveyard" / "all graveyards" / "each player's graveyard" /
// "target player's graveyard" / "target opponent's graveyard" / "your
// graveyard" into the seats whose whole graveyard the clause names. A
// targeted player is the opponent with the most cards in their graveyard.
func zmWholeGraveyardSeats(gs *GameState, src *Permanent, body string) ([]int, bool) {
	ctrl := src.Controller
	switch body {
	case "all opponents' graveyards", "each opponent's graveyard":
		return gs.Opponents(ctrl), true
	case "all graveyards", "each player's graveyard":
		return APNAPOrder(gs), true
	case "your graveyard":
		return []int{ctrl}, true
	case "target player's graveyard", "target opponent's graveyard":
		best, most := -1, -1
		for _, o := range gs.Opponents(ctrl) {
			if n := len(gs.Seats[o].Graveyard); n > most {
				best, most = o, n
			}
		}
		if best < 0 {
			return nil, false
		}
		return []int{best}, true
	}
	return nil, false
}
