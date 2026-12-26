package gameengine

import (
	"math/bits"
	"regexp"
	"strings"
)

// land_spend_restriction.go — lands whose mana carries a spend restriction
// ("{T}: Add one mana of any color. Spend this mana only to cast an
// artifact spell." — Castle Doom, Ancient Ziggurat, Mishra's Workshop,
// Eldrazi Temple, Base Camp, Plaza of Heroes, ...).
//
// The plain-tap land profile used to count a restricted ability as
// ordinary mana, so Castle Doom's "any colour, artifact spells only" paid
// {U} for a creature (tape r13). A restricted ability is now kept out of
// the plain profile and recorded with a spend tag; tapping the land for it
// adds restricted mana (ColoredManaPool.Restricted), which the payment
// code spends only on a spell the tag allows.
//
// The tag is read from the ability's "spend this mana only to cast ..."
// text. Only the spell half is modelled: "... or activate abilities of
// artifacts" is not (an activation is paid with no source to check), so
// such mana never pays for an activation. A restriction the reader does
// not understand ("of the chosen type" — #1176, "kicked spells", "your
// second spell in a turn") leaves the ability as it was.

// spendSpellTagPrefix marks a restricted-mana tag read from a land:
// "spend_spell:" + alternatives joined by "|", each alternative the words
// the spell must all have, joined by "+" ("colorless+eldrazi").
const spendSpellTagPrefix = "spend_spell:"

// spellSpendPrefix marks a spend type that describes the spell being paid
// for (SpellSpendType); plain spend types ("creature", "activated") are
// unchanged.
const spellSpendPrefix = "spell:"

var (
	spendCastRE  = regexp.MustCompile(`^spend this mana only to cast (.+)$`)
	spendAltRE   = regexp.MustCompile(`,? or |, `)
	spendKwRE    = regexp.MustCompile(`^spell (?:that has|with) ([a-z]+)$`)
	spendWordsRE = regexp.MustCompile(`^[a-z]+(?: [a-z]+)?$`)
)

// spendUnknownWords make a restriction one the reader leaves alone.
var spendUnknownWords = map[string]bool{
	"chosen": true, "type": true, "kicked": true, "second": true, "your": true,
	"turn": true, "the": true, "spell": true, "spells": true, "that": true, "with": true,
}

// landSpendTag converts "spend this mana only to cast ..." into a tag, or
// "" when the restriction isn't one this reader models.
func landSpendTag(raw string) string {
	text := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	m := spendCastRE.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	clause := m[1]
	for _, cut := range []string{", and that spell", " or to activate", ", or to activate", " or activate"} {
		if i := strings.Index(clause, cut); i >= 0 {
			clause = clause[:i]
		}
	}
	clause = strings.TrimRight(clause, ", ")
	var alts []string
	for _, alt := range spendAltRE.Split(clause, -1) {
		alt = strings.TrimSpace(alt)
		alt = strings.TrimPrefix(strings.TrimPrefix(alt, "an "), "a ")
		if km := spendKwRE.FindStringSubmatch(alt); km != nil {
			alts = append(alts, "kw:"+km[1])
			continue
		}
		alt = strings.TrimSuffix(strings.TrimSuffix(alt, " spells"), " spell")
		if !spendWordsRE.MatchString(alt) {
			return ""
		}
		words := strings.Fields(alt)
		for _, w := range words {
			if spendUnknownWords[w] {
				return ""
			}
		}
		alts = append(alts, strings.Join(words, "+"))
	}
	if len(alts) == 0 {
		return ""
	}
	return spendSpellTagPrefix + strings.Join(alts, "|")
}

// SpellSpendType describes card for restricted-mana checks: its types,
// supertypes and subtypes, colorless / multicolored, and the keywords a
// land restriction can name.
func SpellSpendType(card *Card) string {
	if card == nil {
		return "generic"
	}
	facts := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(card.TypeLine), func(r rune) bool { return r < 'a' || r > 'z' }) {
		facts[w] = true
	}
	for _, t := range card.Types {
		facts[strings.ToLower(t)] = true
	}
	var colors uint8
	for _, c := range card.Colors {
		colors |= colorLetterBit(c)
	}
	if len(card.Colors) == 0 {
		colors = manaSymbolColors(strings.ToLower(card.ManaCostString))
	}
	switch n := bits.OnesCount8(colors); {
	case n == 0:
		facts["colorless"] = true
	case n >= 2:
		facts["multicolored"] = true
	}
	for _, kw := range []string{"devoid", "freerunning"} {
		if CardHasKeyword(card, kw) {
			facts["kw:"+kw] = true
		}
	}
	if !facts["creature"] {
		facts["noncreature"] = true
	}
	var b strings.Builder
	b.WriteString(spellSpendPrefix)
	for f := range facts {
		b.WriteString(f)
		b.WriteByte(' ')
	}
	return b.String()
}

// spellTypeForPool is the spend type printed-cost payment uses: the coarse
// creature / noncreature split, or the full description when the pool
// holds restricted mana that may need it.
func spellTypeForPool(pool *ColoredManaPool, card *Card) string {
	if pool != nil && len(pool.Restricted) > 0 {
		return SpellSpendType(card)
	}
	if cardHasType(card, "creature") {
		return "creature"
	}
	return "noncreature"
}

// spendIs reports whether a spend type has the given fact. A plain spend
// type has exactly one fact, itself.
func spendIs(spellType, fact string) bool {
	if rest, ok := strings.CutPrefix(spellType, spellSpendPrefix); ok {
		for _, f := range strings.Fields(rest) {
			if f == fact {
				return true
			}
		}
		return false
	}
	return spellType == fact
}

// spendSpellTagAllows checks a land's spend tag against a spend type.
func spendSpellTagAllows(tag, spellType string) bool {
	if !strings.HasPrefix(spellType, spellSpendPrefix) {
		// Not a described spell (an activation, or a caller with only
		// the coarse type): the mana can't be shown to be allowed.
		if spellType == "creature" || spellType == "artifact" || spellType == "instant" ||
			spellType == "sorcery" || spellType == "planeswalker" {
			for _, alt := range strings.Split(tag, "|") {
				if alt == spellType {
					return true
				}
			}
		}
		return false
	}
	for _, alt := range strings.Split(tag, "|") {
		ok := true
		for _, w := range strings.Split(alt, "+") {
			if !spendIs(spellType, w) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// landSpendAbility is one plain-tap mana ability whose mana carries a
// spend restriction.
type landSpendAbility struct {
	mask      uint8    // colours it can add (any-colour: every bit)
	anyColor  bool     // "one mana of any color"
	colorless bool     // it adds {C}
	bundle    []string // the fixed mana one tap adds ({C}{C}{C}), if fixed
	payLife   int
	tag       string
}

// SpendRestrictedLand: the land has a mana ability whose mana carries a
// spend restriction the engine models.
func SpendRestrictedLand(c *Card) bool {
	return len(cachedLandManaProfile(c).spend) > 0
}

// spendCandidates: the cards a speculative land tap is made for — the
// spell being paid for, or the hand and command zone.
func spendCandidates(seat *Seat, spell *Card) []*Card {
	if spell != nil {
		return []*Card{spell}
	}
	var out []*Card
	for _, c := range seat.Hand {
		if c != nil && !cardHasType(c, "land") {
			out = append(out, c)
		}
	}
	for _, c := range seat.CommandZone {
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

// tapLandForRestrictedMana taps land for one of its restricted abilities
// when a candidate spell may spend that mana and it does better than the
// land's best unrestricted tap (unrestrictedScore, -1 when it has none).
// Returns true when it tapped.
func tapLandForRestrictedMana(gs *GameState, seat *Seat, land *Permanent, spell *Card, unrestrictedScore int) bool {
	if LandManaOverridden(gs, land) {
		return false
	}
	abilities := cachedLandManaProfile(land.Card).spend
	if len(abilities) == 0 {
		return false
	}
	pool := EnsureTypedPool(seat)
	floating := [6]int{pool.W, pool.U, pool.B, pool.R, pool.G, pool.C}
	var bestAb *landSpendAbility
	bestColor, bestScore, bestN := "", -1, 0
	for i := range abilities {
		ab := &abilities[i]
		var want [6]int
		eligible := false
		for _, c := range spendCandidates(seat, spell) {
			if !RestrictionAllows(ab.tag, SpellSpendType(c), false) {
				continue
			}
			eligible = true
			for slot, n := range ParseCostRequirements(c.ManaCostString).Pure {
				want[slot] = max(want[slot], n)
			}
		}
		if !eligible {
			continue
		}
		n := max(1, len(ab.bundle))
		color, score := "", 0
		for slot, col := range []string{"W", "U", "B", "R", "G", "C"} {
			if (slot == manaSlotC && !ab.colorless) || (slot != manaSlotC && ab.mask&(1<<slot) == 0) {
				continue
			}
			if s := max(0, want[slot]-floating[slot]); color == "" || s > score {
				color, score = col, s
			}
		}
		if color == "" {
			continue
		}
		if score > bestScore || (score == bestScore && n > bestN) {
			bestAb, bestColor, bestScore, bestN = ab, color, score, n
		}
	}
	if bestAb == nil {
		return false
	}
	// The unrestricted tap wins a tie unless the restricted one makes more
	// mana (Eldrazi Temple's {C}{C} for an Eldrazi).
	if unrestrictedScore >= 0 && (bestScore < unrestrictedScore || (bestScore == unrestrictedScore && bestN <= 1)) {
		return false
	}
	land.Tapped = true
	name := land.Card.DisplayName()
	if bestAb.payLife > 0 {
		applyLandTapPain(gs, seat, land, 0, bestAb.payLife)
	}
	switch {
	case len(bestAb.bundle) > 0:
		for _, c := range bestAb.bundle {
			AddRestrictedMana(gs, seat, 1, c, bestAb.tag, name)
		}
	case bestAb.anyColor:
		AddRestrictedMana(gs, seat, 1, "", bestAb.tag, name)
	default:
		AddRestrictedMana(gs, seat, 1, bestColor, bestAb.tag, name)
	}
	return true
}

// spendablePoolFor folds the restricted mana that may pay for card into
// the ordinary buckets (any-colour restricted mana as Any) and drops the
// rest.
func spendablePoolFor(pool *ColoredManaPool, card *Card) ColoredManaPool {
	eff := ColoredManaPool{W: pool.W, U: pool.U, B: pool.B, R: pool.R, G: pool.G, C: pool.C, Any: pool.Any}
	st := SpellSpendType(card)
	for _, r := range pool.Restricted {
		if r.Amount <= 0 || !RestrictionAllows(r.Restriction, st, false) {
			continue
		}
		switch strings.ToUpper(r.Color) {
		case "W":
			eff.W += r.Amount
		case "U":
			eff.U += r.Amount
		case "B":
			eff.B += r.Amount
		case "R":
			eff.R += r.Amount
		case "G":
			eff.G += r.Amount
		case "C":
			eff.C += r.Amount
		default:
			eff.Any += r.Amount
		}
	}
	return eff
}

// SpendableManaFor: the pool's mana that can pay for card (restricted
// mana counts only when its restriction allows card).
func SpendableManaFor(pool *ColoredManaPool, card *Card) int {
	if pool == nil {
		return 0
	}
	n := pool.Total()
	if len(pool.Restricted) == 0 {
		return n
	}
	st := SpellSpendType(card)
	for _, r := range pool.Restricted {
		if !RestrictionAllows(r.Restriction, st, false) {
			n -= r.Amount
		}
	}
	return n
}
