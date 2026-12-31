package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// copy_except.go — the "except ..." riders of a copy effect (CR 707.9):
//
//	Helm of the Host  "create a token that's a copy of equipped creature,
//	                   except the token isn't legendary"
//	Spark Double      "enter as a copy of a creature or planeswalker you
//	                   control, except it enters with an additional +1/+1
//	                   counter on it if it's a creature, it enters with an
//	                   additional loyalty counter on it if it's a
//	                   planeswalker, and it isn't legendary"
//
// A copy made without its rider kept the copied legend's supertype, so the
// legend rule put one of the two Krenkos in the graveyard at once.

// CopyExcept is the set of recognized riders.
type CopyExcept struct {
	NotLegendary      bool // "it/the token/the copy isn't legendary"
	PlusOneIfCreature bool // "an additional +1/+1 counter on it if it's a creature"
	LoyaltyIfWalker   bool // "an additional loyalty counter on it if it's a planeswalker"
	// "it's a Shapeshifter Rogue in addition to its other types" (Visage
	// Bandit, Glasspool Mimic, Copy Artifact, Sakashima's Student).
	AddTypes []string
}

var (
	reCopyExceptNotLegendary = regexp.MustCompile(`^(?:it|the token|the copy|they) (?:isn't|is not|aren't|are not|'s not|’s not) legendary$|^it's not legendary$|^they're not legendary$`)
	reCopyExceptPlusOne      = regexp.MustCompile(`^it enters with an additional \+1/\+1 counter on it(?: if it's a creature)?$`)
	reCopyExceptLoyalty      = regexp.MustCompile(`^it enters with an additional loyalty counter on it(?: if it's a planeswalker)?$`)
	reCopyExceptAddTypes     = regexp.MustCompile(`^it(?:'s| is) an? ([a-z ]+?) in addition to its other (?:creature )?types$`)
	reCopyExceptSplit        = regexp.MustCompile(`,\s*(?:and\s+)?|\s+and\s+`)
)

// ParseCopyExcept reads the riders after "except" in a copy sentence.
// all is false when some clause is not one of the recognized riders (the
// recognized ones are still returned); a sentence without "except" is
// (zero, true).
func ParseCopyExcept(raw string) (ex CopyExcept, all bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "’", "'")
	i := strings.Index(s, "except ")
	if i < 0 {
		return CopyExcept{}, true
	}
	tail := strings.TrimSuffix(strings.TrimSpace(s[i+len("except "):]), ".")
	// A following sentence ("That token gains haste") is not a rider.
	if j := strings.Index(tail, ". "); j >= 0 {
		tail = tail[:j]
	}
	all = true
	for _, cl := range reCopyExceptSplit.Split(tail, -1) {
		cl = strings.TrimSpace(cl)
		switch {
		case cl == "":
		case reCopyExceptNotLegendary.MatchString(cl):
			ex.NotLegendary = true
		case reCopyExceptPlusOne.MatchString(cl):
			ex.PlusOneIfCreature = true
		case reCopyExceptLoyalty.MatchString(cl):
			ex.LoyaltyIfWalker = true
		case reCopyExceptAddTypes.MatchString(cl):
			ex.AddTypes = append(ex.AddTypes, strings.Fields(reCopyExceptAddTypes.FindStringSubmatch(cl)[1])...)
		default:
			all = false
		}
	}
	return ex, all
}

// IsZero reports whether there is no rider to apply.
func (ex CopyExcept) IsZero() bool {
	return !ex.NotLegendary && !ex.PlusOneIfCreature && !ex.LoyaltyIfWalker && len(ex.AddTypes) == 0
}

// StripLegendary removes the legendary supertype from a copy's card (its
// copiable values; CR 707.9b).
func (ex CopyExcept) StripLegendary(c *Card) {
	if !ex.NotLegendary || c == nil {
		return
	}
	out := c.Types[:0:0]
	for _, t := range c.Types {
		if !strings.EqualFold(t, "legendary") {
			out = append(out, t)
		}
	}
	c.Types = out
	if c.TypeLine != "" {
		c.TypeLine = strings.TrimSpace(strings.Replace(c.TypeLine, "Legendary ", "", 1))
	}
}

// Apply applies the riders to p, which has just become (or entered as) the
// copy: the supertype, then the extra counters it enters with.
func (ex CopyExcept) Apply(gs *GameState, p *Permanent) {
	if p == nil || p.Card == nil {
		return
	}
	ex.StripLegendary(p.Card)
	for _, t := range ex.AddTypes {
		if !cardHasType(p.Card, t) {
			p.Card.Types = append(p.Card.Types, t)
		}
		addTypeToTypeLine(p.Card, t)
	}
	if gs != nil {
		gs.InvalidateCharacteristicsCache()
		if ex.PlusOneIfCreature && gs.IsCreatureOf(p) {
			PutCountersTriggered(gs, p, "+1/+1", 1, p)
		}
		if ex.LoyaltyIfWalker && gs.HasTypeOf(p, "planeswalker") {
			PutCountersTriggered(gs, p, "loyalty", 1, p)
		}
	}
}

// abilityRawForEffect is the raw text of the ability on card whose effect
// tree holds e (by identity), or "".
func abilityRawForEffect(card *Card, e gameast.Effect) string {
	if card == nil || card.AST == nil || e == nil {
		return ""
	}
	for _, ab := range card.AST.Abilities {
		var root gameast.Effect
		raw := ""
		switch a := ab.(type) {
		case *gameast.Triggered:
			root, raw = a.Effect, a.Raw
		case *gameast.Activated:
			root, raw = a.Effect, a.Raw
		}
		if root != nil && effectTreeHolds(root, e) {
			return raw
		}
	}
	return ""
}

func effectTreeHolds(root, e gameast.Effect) bool {
	if root == e {
		return true
	}
	switch v := root.(type) {
	case *gameast.Sequence:
		for _, it := range v.Items {
			if effectTreeHolds(it, e) {
				return true
			}
		}
	case *gameast.Conditional:
		return effectTreeHolds(v.Body, e) || (v.ElseBody != nil && effectTreeHolds(v.ElseBody, e))
	case *gameast.Choice:
		for _, it := range v.Options {
			if effectTreeHolds(it, e) {
				return true
			}
		}
	case *gameast.Optional_:
		return effectTreeHolds(v.Body, e)
	}
	return false
}

var copyExceptCardTypes = map[string]bool{"artifact": true, "enchantment": true, "creature": true,
	"land": true, "planeswalker": true, "battle": true, "kindred": true, "tribal": true}

// addTypeToTypeLine adds t to the card's type line (where the layer system
// reads subtypes): a card type before the dash, a subtype after it.
func addTypeToTypeLine(c *Card, t string) {
	word := strings.ToUpper(t[:1]) + t[1:]
	front, subs, hasDash := strings.Cut(c.TypeLine, " — ")
	for _, w := range strings.Fields(strings.ToLower(front + " " + subs)) {
		if w == strings.ToLower(t) {
			return
		}
	}
	if copyExceptCardTypes[strings.ToLower(t)] {
		front = strings.TrimSpace(front + " " + word)
	} else {
		subs = strings.TrimSpace(subs + " " + word)
		hasDash = true
	}
	if hasDash && subs != "" {
		c.TypeLine = front + " — " + subs
	} else {
		c.TypeLine = front
	}
}
