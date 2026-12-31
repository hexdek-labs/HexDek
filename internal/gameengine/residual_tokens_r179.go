package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// residual_tokens_r179.go — the TOKEN-CREATION family of the raw-text
// residual matcher (resolveResidualByText, resolve_helpers.go).
//
// Four raw-text AST Modification kinds route into resolveResidualByText:
// parsed_effect_residual, parsed_tail, untyped_effect, if_intervening_tail.
// 10,393 corpus nodes reach it and only 470 hit an arm that mutates game
// state; the rest parse, reach the engine, and do nothing. 468 of those
// nodes (419 distinct texts) are token creation — "create a 1/1 white
// Soldier creature token", amass, the predefined artifact tokens.
//
// DELEGATION CONTRACT
//
// Every arm here routes through a canonical primitive. "Canonical-helper
// bypass" — a handler that mints tokens or places counters with a raw loop
// and so silently skips the §614 would_create_token doubler chain (Doubling
// Season / Parallel Lives / Anointed Procession) and the token_created /
// counter_placed triggers — is this repo's single largest historical bug
// class (~84 bugs in one audit round). Nothing in this file appends to a
// battlefield directly:
//
//	creature tokens    -> CreateDoubledTokens + CreateCreatureToken
//	predefined tokens  -> CreateDoubledTokens + Create{Treasure,Food,...}Token
//	amass              -> Amass (black 0/0 Army, counters via the §616 chain)
//	incubate           -> ResolveEffect(CreateToken) + PutCountersTriggered
//	token copies       -> ResolveEffect(CreateToken{IsCopyOf}) -> resolveCreateTokenCopy
//	keywords           -> SetKeywordFlags (layer-aware, invalidates the cache)
//	enters attacking   -> MarkEnteredAttacking + SetAttackerDefender
//
// RETURN CONTRACT
//
// true ONLY when game state was actually mutated. A recognized wording that
// cannot be executed faithfully returns FALSE so the node stays visible on
// the telemetry census — that is the whole point of the exercise. In
// particular this file deliberately refuses:
//
//   - tokens granted inline abilities (any body containing a quoted
//     ability). Minting an ability-less Mercenary token is a worse answer
//     than minting nothing, because the ability IS the card.
//   - "except ..." copy riders, characteristic-defining P/T, equipment /
//     aura tokens whose only function is the quoted text.
//   - compound clauses with a tail effect (", then attach this equipment to
//     it", ", then mill three cards"). See NOTES.md — sentence splitting
//     belongs in the dispatcher, not in each family handler.
//   - anaphoric counts ("that many", "two of those tokens instead") and
//     unrecognized count phrases.

// -----------------------------------------------------------------------------
// Entry point
// -----------------------------------------------------------------------------

// resolveTokensResidual recognizes and executes the token-creation family of
// raw-text residual bodies. Returns true only when it mutated game state.
func resolveTokensResidual(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil {
		return false
	}
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return false
	}

	s := normalizeResidualTokenText(raw)
	if s == "" {
		return false
	}

	// amass N <tribe> (CR keyword action; the canonical Amass primitive).
	if resolveResidualAmass(gs, src, seat, s) {
		return true
	}

	// incubate N.
	if resolveResidualIncubate(gs, src, seat, s) {
		return true
	}

	// "create a [tapped] token that's a copy of this creature" — the one
	// copy shape whose referent is unambiguous (the source itself).
	if resolveResidualSelfTokenCopy(gs, src, seat, s) {
		return true
	}

	// '... token with "This token's power and toughness are each equal to
	// the number of <noun> you control."' (Hallowed Haunting, Voice of
	// Resurgence, Doomed Artisan, Kalonian Twingrove + 2).
	if resolveResidualCDAToken(gs, src, seat, s) {
		return true
	}

	// The main grammar: "create <count> <p/t> <colors> <subtypes> <types>
	// token(s) [named N] [with <keywords>] [that's tapped and attacking]
	// [for each X | equal to X | , where x is X]".
	if spec, ok := parseResidualTokenSpec(s); ok {
		return mintResidualTokenSpec(gs, src, seat, spec)
	}

	// A comma list of DIFFERENT tokens in one clause ("create a 2/2 green
	// Wolf creature token, a 3/3 green Beast creature token, and a 4/4
	// green Beast creature token").
	return resolveResidualTokenList(gs, src, seat, s)
}

// resolveResidualTokenList handles "create <spec>, <spec>, and <spec>" by
// re-parsing each comma-separated clause through the same grammar. Every
// clause must parse, or nothing is created — a partially understood list
// would mint the wrong board.
func resolveResidualTokenList(gs *GameState, src *Permanent, seat int, s string) bool {
	if !strings.HasPrefix(s, "create ") {
		return false
	}
	body := strings.TrimPrefix(s, "create ")
	parts := strings.Split(body, ", ")
	if len(parts) < 2 {
		// "create a 1/1 green Squirrel creature token and a 0/3 blue Crab
		// creature token" — the two-item form uses a bare conjunction. Split
		// only on " and a/an " so a keyword list ("flying and vigilance") or
		// a color pair ("green and white") can never be torn apart.
		parts = reResidualTokenAndSplit.Split(body, -1)
		if len(parts) < 2 {
			return false
		}
		for i := 1; i < len(parts); i++ {
			parts[i] = "a " + parts[i]
		}
	}
	specs := make([]*residualTokenSpec, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "and "))
		if part == "" {
			return false
		}
		spec, ok := parseResidualTokenSpec("create " + part)
		if !ok {
			return false
		}
		specs = append(specs, spec)
	}
	minted := false
	for _, spec := range specs {
		if mintResidualTokenSpec(gs, src, seat, spec) {
			minted = true
		}
	}
	return minted
}

// normalizeResidualTokenText lowercases, trims, and strips the trailing
// period plus a trailing " instead" (the if_intervening_tail replacement
// idiom: "...create two 1/1 white Soldier creature tokens instead").
func normalizeResidualTokenText(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	// The corpus occasionally carries an oracle-template bracket verbatim
	// ("create a [tapped] 1/1 white Spirit creature token with flying").
	s = strings.NewReplacer("[", "", "]", "").Replace(s)
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, " instead")
	return strings.TrimSpace(s)
}

// -----------------------------------------------------------------------------
// amass — CR keyword action, canonical Amass primitive
// -----------------------------------------------------------------------------

// "amass orcs 3", "amass zombies 2", "amass goblins 1".
var reResidualAmass = regexp.MustCompile(`^amass ([a-z]+) (\d+)$`)

func resolveResidualAmass(gs *GameState, src *Permanent, seat int, s string) bool {
	m := reResidualAmass.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n <= 0 {
		return false
	}
	// Oracle writes the tribe plural ("amass Orcs 3"); the Army token's
	// creature type is the singular.
	tribe := strings.TrimSuffix(m[1], "s")
	if tribe == "" {
		return false
	}
	army := Amass(gs, seat, n, tribe)
	if army == nil {
		return false
	}
	gs.LogEvent(Event{
		Kind:   "amass",
		Seat:   seat,
		Source: sourceName(src),
		Amount: n,
		Details: map[string]interface{}{
			"creature_type": tribe,
			"basis":         "residual_text",
		},
	})
	return true
}

// -----------------------------------------------------------------------------
// incubate
// -----------------------------------------------------------------------------

var reResidualIncubate = regexp.MustCompile(`^incubate (\d+)$`)

// resolveResidualIncubate mirrors the structured "incubate" modification case
// exactly (resolve_helpers.go): a colorless Incubator artifact token with N
// +1/+1 counters, counters routed through PutCountersTriggered so the §616
// doubler chain and the counter_placed trigger fire.
func resolveResidualIncubate(gs *GameState, src *Permanent, seat int, s string) bool {
	m := reResidualIncubate.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return false
	}
	before := len(gs.Seats[seat].Battlefield)
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count: *gameast.NumInt(1),
		Types: []string{"incubator", "artifact"},
	})
	bf := gs.Seats[seat].Battlefield
	if len(bf) <= before {
		return false
	}
	tok := bf[before]
	if tok == nil || !tok.IsToken() {
		return false
	}
	PutCountersTriggered(gs, tok, "+1/+1", n, src)
	gs.LogEvent(Event{
		Kind:    "incubate",
		Seat:    seat,
		Source:  sourceName(src),
		Amount:  n,
		Details: map[string]interface{}{"basis": "residual_text"},
	})
	return true
}

// -----------------------------------------------------------------------------
// "create a [tapped] token that's a copy of this creature"
// -----------------------------------------------------------------------------

var reResidualSelfCopy = regexp.MustCompile(
	`^create (?:a|an|one) (tapped )?token that'?s a copy of this (?:creature|permanent)$`)

// resolveResidualSelfTokenCopy handles the single copy wording whose referent
// is unambiguous: the source permanent itself. Every other copy shape in the
// corpus ("a copy of it", "of that creature", "of the exiled card", and every
// "except ..." rider) names an object this handler cannot resolve, so those
// return false.
func resolveResidualSelfTokenCopy(gs *GameState, src *Permanent, seat int, s string) bool {
	m := reResidualSelfCopy.FindStringSubmatch(s)
	if m == nil || src == nil || src.Card == nil {
		return false
	}
	if !src.IsCreature() {
		return false
	}
	before := len(gs.Seats[seat].Battlefield)
	// Self filter — resolveCreateTokenCopy's PickTarget resolves "self" to
	// the source permanent, then deep-copies its copiable values and fires
	// the full ETB cascade plus the §614 doubler chain.
	ResolveEffect(gs, src, &gameast.CreateToken{
		Count:    *gameast.NumInt(1),
		IsCopyOf: &gameast.Filter{Base: "self"},
		Tapped:   m[1] != "",
	})
	if len(gs.Seats[seat].Battlefield) <= before {
		return false
	}
	return true
}

// -----------------------------------------------------------------------------
// The main "create ... token" grammar
// -----------------------------------------------------------------------------

type residualTokenSpec struct {
	// countLiteral is the printed count ("two 1/1 ..." -> 2). Overridden by
	// countPhrase / countFromX when those are set.
	countLiteral int
	countPhrase  string // "for each X" / "equal to X" body
	countFromX   bool   // "create x ... tokens, where x is ..."

	name      string
	legendary bool

	pt    [2]int
	ptX   bool // "an x/x ... token, where x is ..."
	xExpr string

	colors    []string // W/U/B/R/G, empty = colorless
	cardTypes []string // creature + artifact/enchantment/land
	subtypes  []string
	keywords  []string

	tapped    bool
	attacking bool

	// predefined names one of the built-in artifact tokens; when set the
	// creature grammar fields above are unused.
	predefined string
}

var (
	// Head/tail split at the literal word "token"/"tokens".
	reResidualTokenSplit = regexp.MustCompile(`^create (.+?) tokens?\b(.*)$`)

	// "<name>, a legendary 3/3 green and white Wolf creature token" — the
	// named-token idiom puts the name first. Greedy on purpose: "voja,
	// friend to elves, a legendary 3/3 ..." must keep the whole name.
	reResidualTokenNamePrefix = regexp.MustCompile(`^(.*), an? (.+)$`)

	reResidualTokenPT = regexp.MustCompile(`^(\d+|x)/(\d+|x)(?: |$)`)

	reResidualTokenAndSplit = regexp.MustCompile(` and an? `)

	// Tail clause recognizers, tried in order until the tail is consumed.
	reResidualTailNamed = regexp.MustCompile(
		`^named (.+?)(?: with | that'?s | that are |, where x is | where x is | equal to | for each |$)`)
	reResidualTailWith = regexp.MustCompile(
		`^with (.+?)(?: that'?s | that are |, where x is | where x is | equal to | for each |$)`)
	reResidualTailTappedAttacking = regexp.MustCompile(
		`^that(?:'?s| are) tapped and attacking(?: that player or a planeswalker they control| that opponent| that player)?(?: |$)`)
	reResidualTailTapped    = regexp.MustCompile(`^that(?:'?s| are) tapped(?: |$)`)
	reResidualTailAllCol    = regexp.MustCompile(`^that(?:'?s| are) all colors(?: |$)`)
	reResidualTailColors    = regexp.MustCompile(`^that(?:'?s| are) ([a-z, ]+)$`)
	reResidualTailAttacking = regexp.MustCompile(`^that(?:'?s| are) attacking(?: that player or a planeswalker they control| that opponent| that player)?(?: |$)`)
	reResidualTailForEach   = regexp.MustCompile(`^for each (.+)$`)
	reResidualTailEqualTo   = regexp.MustCompile(`^equal to (.+)$`)
	reResidualTailWhereX    = regexp.MustCompile(`^,? ?where x is (.+)$`)

	// Count words the grammar accepts in the leading slot.
	residualCountWords = map[string]int{
		"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4,
		"five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
		"ten": 10, "eleven": 11, "twelve": 12,
	}

	// CR §205.3 card types the grammar understands. Anything else in the
	// type run is treated as a subtype.
	residualCardTypes = map[string]bool{
		"artifact": true, "creature": true, "enchantment": true,
		"land": true, "planeswalker": true, "battle": true,
	}

	residualColorWords = map[string]string{
		"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
	}

	// Keywords the engine can actually grant through SetKeywordFlags. A
	// token whose printed keyword is NOT in this set returns false rather
	// than minting a token that silently lacks it.
	residualGrantableKeywords = map[string]bool{
		"flying": true, "trample": true, "vigilance": true, "haste": true,
		"lifelink": true, "deathtouch": true, "menace": true, "reach": true,
		"first strike": true, "double strike": true, "hexproof": true,
		"indestructible": true, "defender": true, "flash": true,
		"shroud": true, "prowess": true, "changeling": true, "infect": true,
		"wither": true, "intimidate": true, "fear": true, "skulk": true,
		"horsemanship": true, "shadow": true, "flanking": true,
	}

	// Predefined artifact tokens with a canonical Create*Token primitive.
	residualPredefinedTokens = map[string]string{
		"treasure":   "Treasure Token",
		"food":       "Food Token",
		"clue":       "Clue Token",
		"blood":      "Blood Token",
		"map":        "Map Token",
		"junk":       "Junk Token",
		"powerstone": "Powerstone Token",
		"gold":       "Gold Token",
		"lander":     "Lander Token",
	}

	// Substrings that disqualify a body outright. Each names a construct
	// this handler cannot execute faithfully; see the RETURN CONTRACT note.
	residualTokenRejectSubstrings = []string{
		`"`,                                 // any inline granted ability
		" except ",                          // copy riders
		"copy of", "copies of", "copy that", // copy shapes with an unresolvable referent
		" attached to",
		", then ", ". then ", " and then ", " and attach ", " and name it",
		" of those tokens", "that many",
		" if you ", " if this ", " if {", " if the ", " otherwise",
		" at random",
		"power and toughness are each equal", "base power and toughness",
		" plus ", " and/or ",
		"all triggered abilities",
		" and conjure ", " and transform ", " and manifest ", " and investigate",
		" and populate", " then populate", " then investigate", " then mill",
		"equip {", "crew ", "annihilator ",
	}
)

// parseResidualTokenSpec parses a normalized "create ... token" body. It is
// deliberately strict: anything it cannot account for returns ok=false.
func parseResidualTokenSpec(s string) (*residualTokenSpec, bool) {
	if !strings.HasPrefix(s, "create ") {
		return nil, false
	}
	for _, bad := range residualTokenRejectSubstrings {
		if strings.Contains(s, bad) {
			return nil, false
		}
	}

	m := reResidualTokenSplit.FindStringSubmatch(s)
	if m == nil {
		return nil, false
	}
	head, tail := m[1], strings.TrimSpace(m[2])

	spec := &residualTokenSpec{countLiteral: 1}
	if !parseResidualTokenTail(spec, tail) {
		return nil, false
	}
	if !parseResidualTokenHead(spec, head) {
		return nil, false
	}

	// An x-count or an x/x P/T with no "where x is" phrase reads the X
	// paid for the ability that triggered it (mintResidualTokenSpec
	// refuses when there is none).
	// Predefined artifact tokens carry no P/T, colors or subtypes.
	if spec.predefined != "" {
		if spec.pt != [2]int{0, 0} || spec.ptX || len(spec.colors) > 0 ||
			len(spec.keywords) > 0 || spec.legendary {
			return nil, false
		}
		return spec, true
	}
	// Everything else must be a creature token: a noncreature token's whole
	// function is the quoted ability this handler already refused.
	hasCreature := false
	for _, t := range spec.cardTypes {
		if t == "creature" {
			hasCreature = true
		}
	}
	if !hasCreature {
		return nil, false
	}
	return spec, true
}

// parseResidualTokenHead consumes "<count> <tapped> <legendary> <p/t>
// <colors> <subtypes> <cardtypes>" (plus the leading "<name>, a ..." idiom).
func parseResidualTokenHead(spec *residualTokenSpec, head string) bool {
	head = strings.TrimSpace(head)
	if head == "" {
		return false
	}

	// Leading count word, or the "<name>, a ..." idiom when there is none.
	fields := strings.Fields(head)
	if _, isCount := residualCountWords[fields[0]]; !isCount && fields[0] != "x" {
		if _, err := strconv.Atoi(fields[0]); err != nil {
			nm := reResidualTokenNamePrefix.FindStringSubmatch(head)
			if nm == nil {
				return false
			}
			spec.name = strings.TrimSpace(nm[1])
			head = strings.TrimSpace(nm[2])
			fields = strings.Fields(head)
			if len(fields) == 0 {
				return false
			}
		}
	}

	// Count slot.
	switch {
	case fields[0] == "x":
		spec.countFromX = true
		fields = fields[1:]
	default:
		if n, ok := residualCountWords[fields[0]]; ok {
			spec.countLiteral = n
			fields = fields[1:]
		} else if n, err := strconv.Atoi(fields[0]); err == nil {
			if n <= 0 {
				return false
			}
			spec.countLiteral = n
			fields = fields[1:]
		}
	}
	if len(fields) == 0 {
		return false
	}

	// "a number of <desc> tokens equal to <phrase>" — the count lives in the
	// tail, which parseResidualTokenTail already captured.
	if len(fields) >= 2 && fields[0] == "number" && fields[1] == "of" {
		if spec.countPhrase == "" {
			return false
		}
		fields = fields[2:]
		if len(fields) == 0 {
			return false
		}
	}

	// Leading supertype / state modifiers, in any order.
	for len(fields) > 0 {
		switch {
		case fields[0] == "tapped":
			spec.tapped = true
			fields = fields[1:]
			if len(fields) >= 2 && fields[0] == "and" && fields[1] == "attacking" {
				spec.attacking = true
				fields = fields[2:]
			}
		case fields[0] == "legendary":
			spec.legendary = true
			fields = fields[1:]
		default:
			goto modsDone
		}
	}
modsDone:
	if len(fields) == 0 {
		return false
	}

	// Predefined artifact token? ("a treasure", "a tapped powerstone")
	if len(fields) == 1 {
		if _, ok := residualPredefinedTokens[fields[0]]; ok {
			spec.predefined = fields[0]
			return true
		}
	}

	// P/T.
	rest := strings.Join(fields, " ")
	if pm := reResidualTokenPT.FindStringSubmatch(rest); pm != nil {
		if pm[1] == "x" || pm[2] == "x" {
			if pm[1] != pm[2] {
				return false // "x/1" and friends — not a shape we model
			}
			spec.ptX = true
		} else {
			p, err1 := strconv.Atoi(pm[1])
			t, err2 := strconv.Atoi(pm[2])
			if err1 != nil || err2 != nil {
				return false
			}
			spec.pt = [2]int{p, t}
		}
		fields = fields[1:]
	}
	if len(fields) == 0 {
		return false
	}

	// Colors: a run of color words joined by "and" / commas, or "colorless".
	for len(fields) > 0 {
		w := strings.TrimSuffix(fields[0], ",")
		if letter, ok := residualColorWords[w]; ok {
			spec.colors = appendUniqueColor(spec.colors, letter)
			fields = fields[1:]
			if len(fields) > 0 && fields[0] == "and" {
				// Only consume the conjunction when a color follows it.
				if len(fields) > 1 {
					nw := strings.TrimSuffix(fields[1], ",")
					if _, ok := residualColorWords[nw]; ok {
						fields = fields[1:]
					}
				}
			}
			continue
		}
		if w == "colorless" {
			fields = fields[1:]
			continue
		}
		break
	}
	if len(fields) == 0 {
		return false
	}

	// Remaining run: subtypes + card types, all plain words.
	sawCardType := false
	for _, w := range fields {
		if w == "" {
			return false
		}
		if !isResidualPlainWord(w) {
			return false
		}
		if residualCardTypes[w] {
			spec.cardTypes = append(spec.cardTypes, w)
			sawCardType = true
			continue
		}
		if w == "snow" || w == "basic" {
			continue
		}
		// A structural word here means the grammar mis-parsed; bail rather
		// than guess a subtype.
		if residualStructuralWords[w] {
			return false
		}
		// Subtypes precede the card-type run; a subtype after one means an
		// unexpected shape.
		if sawCardType {
			return false
		}
		spec.subtypes = append(spec.subtypes, w)
	}
	return sawCardType
}

var residualStructuralWords = map[string]bool{
	"of": true, "the": true, "that": true, "with": true, "where": true,
	"equal": true, "for": true, "each": true, "number": true, "and": true,
	"to": true, "a": true, "an": true, "this": true, "it": true,
	"its": true, "named": true, "x": true, "or": true, "in": true,
	"you": true, "your": true, "their": true, "they": true, "token": true,
	"tokens": true, "instead": true, "control": true, "have": true,
}

func isResidualPlainWord(w string) bool {
	for _, r := range w {
		if (r < 'a' || r > 'z') && r != '-' {
			return false
		}
	}
	return len(w) > 0
}

func appendUniqueColor(cs []string, c string) []string {
	for _, x := range cs {
		if x == c {
			return cs
		}
	}
	return append(cs, c)
}

// parseResidualTokenTail consumes everything after the word "token"/"tokens".
// Returns false on any clause it does not recognize.
func parseResidualTokenTail(spec *residualTokenSpec, tail string) bool {
	t := strings.TrimSpace(tail)
	for t != "" {
		switch {
		case strings.HasPrefix(t, ","):
			if m := reResidualTailWhereX.FindStringSubmatch(t); m != nil {
				spec.xExpr = strings.TrimSpace(m[1])
				return true
			}
			return false

		case reResidualTailTappedAttacking.MatchString(t):
			spec.tapped = true
			spec.attacking = true
			t = strings.TrimSpace(reResidualTailTappedAttacking.ReplaceAllString(t, ""))

		case reResidualTailAttacking.MatchString(t):
			spec.attacking = true
			t = strings.TrimSpace(reResidualTailAttacking.ReplaceAllString(t, ""))

		case reResidualTailTapped.MatchString(t):
			spec.tapped = true
			t = strings.TrimSpace(reResidualTailTapped.ReplaceAllString(t, ""))

		case reResidualTailAllCol.MatchString(t):
			spec.colors = []string{"W", "U", "B", "R", "G"}
			t = strings.TrimSpace(reResidualTailAllCol.ReplaceAllString(t, ""))

		case strings.HasPrefix(t, "named "):
			m := reResidualTailNamed.FindStringSubmatch(t)
			if m == nil {
				return false
			}
			spec.name = strings.TrimSpace(strings.TrimSuffix(m[1], ","))
			t = strings.TrimSpace(t[len("named ")+len(m[1]):])

		case strings.HasPrefix(t, "with "):
			m := reResidualTailWith.FindStringSubmatch(t)
			if m == nil {
				return false
			}
			kws, ok := parseResidualKeywordList(m[1])
			if !ok {
				return false
			}
			spec.keywords = append(spec.keywords, kws...)
			t = strings.TrimSpace(t[len("with ")+len(m[1]):])

		case strings.HasPrefix(t, "for each "):
			m := reResidualTailForEach.FindStringSubmatch(t)
			if m == nil {
				return false
			}
			spec.countPhrase = strings.TrimSpace(m[1])
			return true

		case strings.HasPrefix(t, "equal to "):
			m := reResidualTailEqualTo.FindStringSubmatch(t)
			if m == nil {
				return false
			}
			spec.countPhrase = strings.TrimSpace(m[1])
			return true

		case strings.HasPrefix(t, "where x is "):
			spec.xExpr = strings.TrimSpace(strings.TrimPrefix(t, "where x is "))
			return true

		case reResidualTailColors.MatchString(t):
			// "that are red, green, and white" — a trailing color clause.
			m := reResidualTailColors.FindStringSubmatch(t)
			colors, ok := parseResidualColorList(m[1])
			if !ok {
				return false
			}
			for _, c := range colors {
				spec.colors = appendUniqueColor(spec.colors, c)
			}
			t = strings.TrimSpace(t[len(m[0]):])

		default:
			return false
		}
	}
	return true
}

// parseResidualKeywordList splits "flying and vigilance" / "flying, vigilance,
// and trample" and requires every entry to be grantable.
func parseResidualKeywordList(s string) ([]string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false
	}
	s = strings.ReplaceAll(s, ", and ", ", ")
	s = strings.ReplaceAll(s, " and ", ", ")
	var out []string
	for _, part := range strings.Split(s, ",") {
		kw := strings.TrimSpace(part)
		if kw == "" {
			continue
		}
		if !residualGrantableKeywords[kw] {
			return nil, false
		}
		out = append(out, kw)
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func parseResidualColorList(s string) ([]string, bool) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ", and ", ", ")
	s = strings.ReplaceAll(s, " and ", ", ")
	var out []string
	for _, part := range strings.Split(s, ",") {
		w := strings.TrimSpace(part)
		if w == "" {
			continue
		}
		letter, ok := residualColorWords[w]
		if !ok {
			return nil, false
		}
		out = append(out, letter)
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

// -----------------------------------------------------------------------------
// Count resolution
// -----------------------------------------------------------------------------

var (
	reResidualCountNumber = regexp.MustCompile(`^(\d+)$`)
	// "<kind> counters on it/this creature/this artifact/~" — the kind is
	// optional ("for each counter on it" = every counter).
	reResidualCounterOnSelf = regexp.MustCompile(
		`^(?:number of )?([+\-0-9/a-z]*) ?counters? on (?:it|this creature|this artifact|this permanent|this enchantment|~)$`)
)

// residualTokenCount resolves a count phrase to a number. Returns ok=false for
// anything it does not recognize, which makes the whole clause return false and
// stay on the census.
func residualTokenCount(gs *GameState, src *Permanent, seat int, phrase string) (int, bool) {
	p := strings.TrimSpace(strings.ToLower(phrase))
	p = strings.TrimSuffix(p, ".")
	if p == "" {
		return 0, false
	}
	if n, ok := residualCountWords[p]; ok {
		return n, true
	}
	if m := reResidualCountNumber.FindStringSubmatch(p); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return 0, false
		}
		return n, true
	}

	// Strip a leading article so "the number of X" and "number of X" agree.
	p = strings.TrimPrefix(p, "the ")

	switch {
	case p == "opponent you have" || p == "opponents you have" ||
		p == "number of opponents you have":
		return residualLiveOpponents(gs, seat), true

	case strings.HasPrefix(p, "your devotion to "):
		return residualDevotion(gs, seat, strings.TrimPrefix(p, "your devotion to "))

	case p == "greatest power among creatures you control":
		return residualGreatestAmongCreatures(gs, seat, true), true
	case p == "greatest toughness among creatures you control":
		return residualGreatestAmongCreatures(gs, seat, false), true
	case p == "total power of creatures you control" || p == "total toughness of creatures you control":
		// Ghalta, Volcanic Salvo, The Pride of Hull Clade.
		power := strings.HasPrefix(p, "total power")
		n := 0
		for _, q := range gs.Seats[seat].Battlefield {
			if q == nil || !gs.IsCreatureOf(q) {
				continue
			}
			if power {
				n += maxZero(gs.PowerOf(q))
			} else {
				n += maxZero(gs.ToughnessOf(q))
			}
		}
		return n, true

	case p == "its power" || p == "this creature's power" || p == "~'s power":
		if src == nil {
			return 0, false
		}
		return maxZero(src.Power()), true
	case p == "its toughness" || p == "this creature's toughness":
		if src == nil {
			return 0, false
		}
		return maxZero(src.Toughness()), true

	case p == "creature that died this turn" || p == "creatures that died this turn" ||
		p == "number of creatures that died this turn":
		return gs.TurnDeaths, true

	case p == "experience counter you have" || p == "experience counters you have" ||
		p == "number of experience counters you have":
		return gs.Seats[seat].Flags["experience_counters"], true

	case p == "card in your hand" || p == "cards in your hand" ||
		p == "number of cards in your hand":
		return len(gs.Seats[seat].Hand), true
	}

	// "<kind> counter(s) on <the source>" — +1/+1, charge, quest, …
	if m := reResidualCounterOnSelf.FindStringSubmatch(p); m != nil {
		if src == nil {
			return 0, false
		}
		kind := strings.TrimSpace(m[1])
		if kind == "" {
			n := 0
			for _, v := range src.Counters {
				n += v
			}
			return n, true
		}
		return src.Counters[kind], true
	}

	// "<noun> you control" — "for each forest you control" and the
	// "number of <noun> you control" shape share one resolver.
	noun, isControl := residualControlNoun(p)
	if isControl {
		pred, ok := residualNounPredicate(noun)
		if !ok {
			return 0, false
		}
		n := 0
		for _, q := range gs.Seats[seat].Battlefield {
			if q != nil && !q.PhasedOut && pred(q) {
				n++
			}
		}
		return n, true
	}

	// Fall back to the proven self-calculated-P/T count resolver, which
	// already covers "cards in your hand", graveyard counts and life total.
	// It expects a "number of ..." shape, so normalize one in.
	probe := strings.ReplaceAll(p, " card in your ", " cards in your ")
	if !strings.Contains(probe, "number of ") {
		probe = "number of " + probe
	}
	if fn, ok := parseSelfCalcCount(probe); ok && src != nil {
		return maxZero(fn(gs, src)), true
	}
	return 0, false
}

// residualControlNoun pulls "<noun>" out of "<noun> you control" (with the
// optional "number of " wrapper).
func residualControlNoun(p string) (string, bool) {
	s := strings.TrimPrefix(p, "number of ")
	if !strings.HasSuffix(s, " you control") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimSuffix(s, " you control")), true
}

// residualNounPredicate maps a battlefield noun to a predicate. Card types and
// the nouns nounToPermPredicate already knows come from there; everything else
// falls back to a creature-subtype match, which is correct by construction for
// the tribal nouns the corpus uses (shrine, saproling, plant, rat, zubera, …).
func residualNounPredicate(noun string) (func(*Permanent) bool, bool) {
	n := strings.TrimSpace(noun)
	nonToken := false
	for {
		switch {
		case strings.HasPrefix(n, "other "):
			n = strings.TrimPrefix(n, "other ")
			continue
		case strings.HasPrefix(n, "nontoken "):
			nonToken = true
			n = strings.TrimPrefix(n, "nontoken ")
			continue
		}
		break
	}
	if n == "" {
		return nil, false
	}

	var base func(*Permanent) bool
	switch n {
	case "basic land", "basic lands":
		base = func(p *Permanent) bool {
			return p.IsLand() && p.Card != nil && cardHasType(p.Card, "basic")
		}
	case "legendary creature", "legendary creatures":
		base = func(p *Permanent) bool { return p.IsCreature() && p.IsLegendary() }
	case "tapped creature", "tapped creatures":
		base = func(p *Permanent) bool { return p.IsCreature() && p.Tapped }
	default:
		if pred, ok := nounToPermPredicate(n); ok {
			base = pred
		} else {
			sing := strings.TrimSuffix(n, "s")
			if !isResidualPlainWord(sing) || residualStructuralWords[sing] {
				return nil, false
			}
			base = func(p *Permanent) bool {
				return p.Card != nil && cardHasSubtype(p.Card, sing)
			}
		}
	}
	if !nonToken {
		return base, true
	}
	return func(p *Permanent) bool { return base(p) && !p.IsToken() }, true
}

func residualDevotion(gs *GameState, seat int, color string) (int, bool) {
	switch strings.TrimSpace(color) {
	case "white":
		return DevotionToWhite(gs, seat), true
	case "blue":
		return DevotionToBlue(gs, seat), true
	case "black":
		return DevotionToBlack(gs, seat), true
	case "red":
		return DevotionToRed(gs, seat), true
	case "green":
		return DevotionToGreen(gs, seat), true
	}
	return 0, false
}

func residualLiveOpponents(gs *GameState, seat int) int {
	n := 0
	for i := range gs.Seats {
		if i == seat || gs.Seats[i] == nil {
			continue
		}
		if SeatHasLeftGame(gs, i) {
			continue
		}
		n++
	}
	return n
}

func residualGreatestAmongCreatures(gs *GameState, seat int, power bool) int {
	best := 0
	for _, q := range gs.Seats[seat].Battlefield {
		if q == nil || !q.IsCreature() || q.PhasedOut {
			continue
		}
		v := q.Toughness()
		if power {
			v = q.Power()
		}
		if v > best {
			best = v
		}
	}
	return best
}

func maxZero(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// -----------------------------------------------------------------------------
// Minting
// -----------------------------------------------------------------------------

// mintResidualTokenSpec turns a parsed spec into real permanents through the
// canonical primitives. Returns true only when at least one token entered.
func mintResidualTokenSpec(gs *GameState, src *Permanent, seat int, spec *residualTokenSpec) bool {
	// Resolve X first — both the count slot and the P/T slot may read it.
	xVal := 0
	if spec.xExpr != "" {
		v, ok := residualTokenCount(gs, src, seat, spec.xExpr)
		if !ok {
			return false
		}
		xVal = v
	} else if spec.countFromX || spec.ptX {
		// "When you cycle this card, create an X/X ... token": X is the
		// value paid for the cycling cost (CR 107.3). Undefined otherwise.
		if gs.Flags[flagXLocked] != 1 {
			return false
		}
		xVal = gs.Flags["x"]
	}

	count := spec.countLiteral
	switch {
	case spec.countPhrase != "":
		per, ok := residualTokenCount(gs, src, seat, spec.countPhrase)
		if !ok {
			return false
		}
		count = spec.countLiteral * per
	case spec.countFromX:
		count = xVal
	}
	if count <= 0 {
		// A legal zero — the effect resolved and created nothing. Nothing was
		// mutated, so the census answer is "not handled": returning true here
		// would be the log-and-claim bug this file exists to remove.
		return false
	}

	if spec.predefined != "" {
		return mintResidualPredefined(gs, src, seat, spec, count)
	}

	pow, tough := spec.pt[0], spec.pt[1]
	if spec.ptX {
		pow, tough = xVal, xVal
	}

	types := make([]string, 0, 4+len(spec.subtypes))
	if spec.legendary {
		types = append(types, "legendary")
	}
	types = append(types, spec.cardTypes...)
	types = append(types, spec.subtypes...)

	name := spec.name
	if name == "" {
		name = residualTokenDisplayName(spec)
	}
	typeLine := residualTokenTypeLine(spec)

	created := CreateDoubledTokens(gs, seat, count, src, func() *Permanent {
		return CreateCreatureToken(gs, seat, capitalizeWords(name), types, pow, tough)
	})
	if len(created) == 0 {
		return false
	}

	attackDefender := -1
	if spec.attacking {
		attackDefender = residualAttackDefender(gs, seat)
	}
	for _, tok := range created {
		if tok == nil || tok.Card == nil {
			continue
		}
		tok.Card.TypeLine = typeLine
		if len(spec.colors) > 0 {
			tok.Card.Colors = append([]string(nil), spec.colors...)
		}
		if len(spec.keywords) > 0 {
			SetKeywordFlags(gs, tok, spec.keywords...)
		}
		if spec.tapped {
			tok.Tapped = true
		}
		// CR: an effect that puts a creature onto the battlefield attacking
		// bypasses declare-attackers. Only meaningful while a combat is
		// live — outside combat the token simply enters (tapped, if the
		// wording says so) and the attacking clause does nothing.
		if spec.attacking && attackDefender >= 0 {
			MarkEnteredAttacking(tok)
			SetAttackerDefender(tok, attackDefender)
		}
	}
	gs.InvalidateCharacteristicsCache()

	gs.LogEvent(Event{
		Kind:   "create_token",
		Seat:   seat,
		Source: sourceName(src),
		Amount: len(created),
		Details: map[string]interface{}{
			"basis":     "residual_text",
			"types":     types,
			"pt":        [2]int{pow, tough},
			"colors":    spec.colors,
			"keywords":  spec.keywords,
			"tapped":    spec.tapped,
			"attacking": spec.attacking && attackDefender >= 0,
		},
	})
	return true
}

// mintResidualPredefined routes the built-in artifact tokens through their
// canonical Create*Token primitive, wrapped in the §614 doubler chain.
func mintResidualPredefined(gs *GameState, src *Permanent, seat int,
	spec *residualTokenSpec, count int) bool {
	wantName, ok := residualPredefinedTokens[spec.predefined]
	if !ok {
		return false
	}
	created := CreateDoubledTokens(gs, seat, count, src, func() *Permanent {
		bf := gs.Seats[seat].Battlefield
		before := len(bf)
		switch spec.predefined {
		case "treasure":
			CreateTreasureToken(gs, seat)
		case "food":
			CreateFoodToken(gs, seat)
		case "clue":
			CreateClueToken(gs, seat)
		case "blood":
			CreateBloodToken(gs, seat)
		case "map":
			CreateMapToken(gs, seat)
		case "junk":
			CreateJunkToken(gs, seat)
		case "powerstone":
			CreatePowerstoneToken(gs, seat)
		case "gold":
			CreateGoldToken(gs, seat)
		case "lander":
			CreateLanderToken(gs, seat)
		default:
			return nil
		}
		bf = gs.Seats[seat].Battlefield
		if len(bf) <= before {
			return nil
		}
		if p := bf[before]; p != nil && p.Card != nil && p.Card.Name == wantName {
			return p
		}
		return nil
	})
	if len(created) == 0 {
		return false
	}
	if spec.tapped {
		for _, tok := range created {
			if tok != nil {
				tok.Tapped = true
			}
		}
	}
	gs.LogEvent(Event{
		Kind:   "create_token",
		Seat:   seat,
		Source: sourceName(src),
		Amount: len(created),
		Details: map[string]interface{}{
			"basis":  "residual_text",
			"token":  wantName,
			"tapped": spec.tapped,
		},
	})
	return true
}

// residualAttackDefender picks the seat a newly minted attacking token is
// attacking: the defender of an attacker its controller already has, else -1
// when no combat is live (the attacking clause is then a no-op).
func residualAttackDefender(gs *GameState, seat int) int {
	for _, q := range gs.Seats[seat].Battlefield {
		if q == nil || !q.IsAttacking() {
			continue
		}
		if d, ok := AttackerDefender(q); ok && d >= 0 && d != seat {
			return d
		}
	}
	// No attacker of ours carries a defender — check whether a combat is
	// live at all before inventing one.
	live := false
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, q := range s.Battlefield {
			if q != nil && q.IsAttacking() {
				live = true
				break
			}
		}
		if live {
			break
		}
	}
	if !live {
		return -1
	}
	for i := range gs.Seats {
		if i != seat && gs.Seats[i] != nil && !SeatHasLeftGame(gs, i) {
			return i
		}
	}
	return -1
}

// residualTokenDisplayName builds "Human Soldier Token" style names from the
// parsed subtypes, falling back to the card types.
func residualTokenDisplayName(spec *residualTokenSpec) string {
	parts := spec.subtypes
	if len(parts) == 0 {
		parts = spec.cardTypes
	}
	if len(parts) == 0 {
		return "Token"
	}
	return capitalizeWords(strings.Join(parts, " ")) + " Token"
}

// residualTokenTypeLine builds a printed type line so TypeLine-based readers
// (permanentHasSubtype, the tribal-lord predicates) see the subtypes.
func residualTokenTypeLine(spec *residualTokenSpec) string {
	var head []string
	head = append(head, "Token")
	if spec.legendary {
		head = append(head, "Legendary")
	}
	for _, t := range spec.cardTypes {
		head = append(head, capitalize(t))
	}
	line := strings.Join(head, " ")
	if len(spec.subtypes) > 0 {
		line += " — " + capitalizeWords(strings.Join(spec.subtypes, " "))
	}
	return line
}

func capitalizeWords(s string) string {
	fields := strings.Fields(s)
	for i, f := range fields {
		fields[i] = capitalize(f)
	}
	return strings.Join(fields, " ")
}
