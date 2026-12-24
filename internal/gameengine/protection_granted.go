package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Granted and subtype protection (#1220).
//
// protectionProfile reads protection off the permanent's Flags and its
// PRINTED keywords only, and only two qualities: colours and card types. A
// lord that grants "protection from black" through a layer-6 effect (the
// keyword lands in the effective Keywords) was invisible to it, and
// "protection from Dogs / Assassins / Rats / Gorgons" (a creature type) was
// not modelled at all.
//
// protectionProfileGS adds both: with a GameState it also reads the
// effective keywords, and it returns a third axis, the creature subtypes
// the permanent has protection from. The gs-less paths keep their old
// answer.

// protectionProfileGS is protectionProfile plus granted ("protection from
// …" in the effective keywords) and subtype protection. The returned maps
// may be nil and must not be written to.
func protectionProfileGS(gs *GameState, p *Permanent) (colors, types, subtypes map[string]struct{}) {
	colors, types = protectionProfile(p)
	if p == nil {
		return colors, types, nil
	}
	// protectionProfile allocates fresh maps on every call, so adding to
	// them here never writes into shared state.
	add := func(axis *map[string]struct{}, k string) {
		if *axis == nil {
			*axis = map[string]struct{}{}
		}
		(*axis)[k] = struct{}{}
	}
	read := func(text string) {
		low := strings.ToLower(strings.TrimSpace(text))
		_, rest, ok := strings.Cut(low, "protection from ")
		if !ok {
			return
		}
		rest = strings.TrimSuffix(rest, ".")
		rest = strings.ReplaceAll(rest, ", and from ", ",")
		rest = strings.ReplaceAll(rest, " and from ", ",")
		rest = strings.ReplaceAll(rest, ", from ", ",")
		for _, q := range strings.Split(rest, ",") {
			q = strings.TrimSpace(q)
			switch {
			case q == "":
			case q == "everything":
				add(&colors, "*")
			case q == "each color" || q == "all colors":
				for _, l := range []string{"W", "U", "B", "R", "G"} {
					add(&colors, l)
				}
			case colorWords[q] != "":
				add(&colors, colorWords[q])
			default:
				if key, ok := protectionTypeKey(q); ok {
					add(&types, key)
					continue
				}
				// A single word that is not a colour or card type is a
				// creature type ("dogs", "assassins", "rats").
				if !strings.Contains(q, " ") {
					if subtypes == nil {
						subtypes = map[string]struct{}{}
					}
					subtypes[q] = struct{}{}
				}
			}
		}
	}
	if gs != nil {
		for _, kw := range GetEffectiveCharacteristics(gs, p).Keywords {
			if strings.Contains(strings.ToLower(kw), "protection from ") {
				read(kw)
			}
		}
	}
	if p.Card != nil && p.Card.AST != nil {
		for _, ab := range p.Card.AST.Abilities {
			if kw, ok := ab.(*gameast.Keyword); ok && strings.EqualFold(kw.Name, "protection") {
				read(kw.Raw)
			}
		}
	}
	return colors, types, subtypes
}

// protectionTypeKey maps a printed card-type quality ("creatures",
// "artifacts") to the key the types axis uses.
func protectionTypeKey(q string) (string, bool) {
	for _, tw := range protectionTypeWords {
		if q == tw.printed {
			return tw.key, true
		}
	}
	return "", false
}

// sourceHasProtectedSubtype: the source is of a creature type the
// protected permanent has protection from.
func sourceHasProtectedSubtype(gs *GameState, source *Permanent, subtypes map[string]struct{}) bool {
	if len(subtypes) == 0 || source == nil {
		return false
	}
	var chars *Characteristics
	if gs != nil {
		chars = GetEffectiveCharacteristics(gs, source)
	}
	for q := range subtypes {
		for _, sub := range singularCandidates(q) {
			if hasSubtypeWord(source, chars, sub) {
				return true
			}
		}
	}
	return false
}

// cardHasProtectedSubtype is the card-side form, for a spell or an
// ability's source card.
func cardHasProtectedSubtype(c *Card, subtypes map[string]struct{}) bool {
	if len(subtypes) == 0 || c == nil {
		return false
	}
	tl := strings.ToLower(c.TypeLine)
	if i := strings.Index(tl, "—"); i >= 0 {
		tl = tl[i+len("—"):]
	} else if i := strings.Index(tl, " - "); i >= 0 {
		tl = tl[i+3:]
	} else {
		tl = ""
	}
	words := strings.Fields(tl)
	for q := range subtypes {
		for _, sub := range singularCandidates(q) {
			for _, w := range words {
				if w == sub {
					return true
				}
			}
			for _, t := range c.Types {
				if strings.EqualFold(t, sub) {
					return true
				}
			}
		}
	}
	return false
}
