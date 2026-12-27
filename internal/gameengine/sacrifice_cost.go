package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// sacrifice_cost.go — what an activation's "Sacrifice ..." cost actually
// asks for (CR 602.1b, costs are paid in full).
//
// The exported Cost.Sacrifice filter loses most of the phrase: "sacrifice
// ~" exports base "thing", "sacrifice another creature" exports base
// "another" with no noun, "sacrifice three Rats" exports base "rats" with
// count 3, and matchesSacrificeFilter treated every unknown base as "any
// permanent" and paid a single victim. So Hope of Ghirapur sacrificed some
// other permanent (a land, say) instead of itself, Zimone and Dina
// sacrificed themselves for "another creature", and Rat King, Verminister
// paid "three Rats" with one non-Rat. The cost text is still in the
// ability's raw string, so it is read from there.

// sacrificeSpec is a fully-understood sacrifice cost.
type sacrificeSpec struct {
	self          bool // "sacrifice ~" / "sacrifice this creature"
	count         int  // how many permanents
	excludeSource bool // "another" / "other"
	attached      bool // "sacrifice enchanted/equipped creature"
	// chosenType: "... of the chosen type" (Etchings of the Chosen, Doom
	// Cannon): the victim must be the source's chosen creature type.
	chosenType bool
	match      func(gs *GameState, p *Permanent) bool
}

var (
	reSacClause = regexp.MustCompile(`(?:^|,\s*)sacrifice\s+(.+?)(?:,\s*(?:\{|pay |discard |exile |remove |tap |put |return |mill |reveal )|$)`)
	reSacSelf   = regexp.MustCompile(`^(?:~|it|this (?:creature|artifact|enchantment|land|permanent|aura|equipment|vehicle|token|card))$`)
	reSacCount  = regexp.MustCompile(`^(a|an|one|two|three|four|five|six|seven|eight|nine|ten)\s+(?:(other)\s+)?(.+)$`)
	reSacOther  = regexp.MustCompile(`^(another|other)\s+(.+)$`)
)

var sacrificeCardTypes = map[string]string{
	"creature": "creature", "creatures": "creature",
	"artifact": "artifact", "artifacts": "artifact",
	"land": "land", "lands": "land",
	"enchantment": "enchantment", "enchantments": "enchantment",
	"planeswalker": "planeswalker", "planeswalkers": "planeswalker",
	"permanent": "permanent", "permanents": "permanent",
	"token": "token", "tokens": "token",
}

var sacrificeColorWords = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// sacrificeCostText returns the cost half of an activated ability's raw
// text: everything before the first ':' that is not inside a quote.
func sacrificeCostText(raw string) string {
	raw = strings.ToLower(raw)
	inQuote := false
	for i, r := range raw {
		switch r {
		case '"':
			inQuote = !inQuote
		case ':':
			if !inQuote {
				return raw[:i]
			}
		}
	}
	return ""
}

// parseSacrificeSpec reads the sacrifice cost from an activated ability's
// raw text. ok is false when the cost isn't fully understood; callers then
// fall back to the exported filter.
func parseSacrificeSpec(raw string) (sacrificeSpec, bool) {
	cost := sacrificeCostText(raw)
	if cost == "" {
		return sacrificeSpec{}, false
	}
	m := reSacClause.FindStringSubmatch(cost)
	if m == nil {
		return sacrificeSpec{}, false
	}
	phrase := strings.TrimSpace(m[1])
	if reSacSelf.MatchString(phrase) {
		return sacrificeSpec{self: true, count: 1}, true
	}
	if phrase == "enchanted creature" || phrase == "equipped creature" {
		return sacrificeSpec{attached: true, count: 1}, true
	}
	spec := sacrificeSpec{count: 1}
	// "a creature of the chosen type" (tape r19 g1806: Etchings of the
	// Chosen, Spirit chosen, sacrificed Teysa, a Human Advisor).
	if rest, ok := strings.CutSuffix(phrase, " of the chosen type"); ok {
		spec.chosenType = true
		phrase = rest
	}
	if mm := reSacOther.FindStringSubmatch(phrase); mm != nil {
		spec.excludeSource = true
		phrase = mm[2]
	} else if mm := reSacCount.FindStringSubmatch(phrase); mm != nil {
		n, ok := wordToInt(mm[1])
		if !ok {
			return sacrificeSpec{}, false
		}
		spec.count = n
		spec.excludeSource = mm[2] != ""
		phrase = mm[3]
	} else {
		return sacrificeSpec{}, false
	}
	match, ok := parseSacrificeNoun(phrase)
	if !ok {
		return sacrificeSpec{}, false
	}
	spec.match = match
	return spec, true
}

// parseSacrificeNoun turns "creature or artifact", "nontoken creature",
// "non-eldrazi creature", "white creatures", "snow land", "treasures",
// "goblin" into a matcher. Anything else is refused.
func parseSacrificeNoun(phrase string) (func(*GameState, *Permanent) bool, bool) {
	var alts []func(*GameState, *Permanent) bool
	// "two other artifacts and/or creatures" (Mondrak, Keskit): each
	// victim may be either kind.
	phrase = strings.ReplaceAll(phrase, " and/or ", " or ")
	for _, alt := range strings.Split(phrase, " or ") {
		words := strings.Fields(strings.TrimSpace(alt))
		if len(words) == 0 {
			return nil, false
		}
		var conds []func(*GameState, *Permanent) bool
		head := words[len(words)-1]
		if t, ok := sacrificeCardTypes[head]; ok {
			conds = append(conds, sacrificeTypeCond(t))
		} else {
			sub := singularSacrificeNoun(head)
			if sub == "" {
				return nil, false
			}
			conds = append(conds, func(_ *GameState, p *Permanent) bool { return permHasSubtypeLoose(p, sub) })
		}
		for _, w := range words[:len(words)-1] {
			c, ok := sacrificeModifierCond(w)
			if !ok {
				return nil, false
			}
			conds = append(conds, c)
		}
		alts = append(alts, func(gs *GameState, p *Permanent) bool {
			for _, c := range conds {
				if !c(gs, p) {
					return false
				}
			}
			return true
		})
	}
	return func(gs *GameState, p *Permanent) bool {
		for _, a := range alts {
			if a(gs, p) {
				return true
			}
		}
		return false
	}, true
}

func sacrificeTypeCond(t string) func(*GameState, *Permanent) bool {
	switch t {
	case "creature":
		return func(gs *GameState, p *Permanent) bool {
			if gs != nil {
				return gs.IsCreatureOf(p)
			}
			return p.IsCreature()
		}
	case "artifact":
		return func(_ *GameState, p *Permanent) bool { return p.IsArtifact() }
	case "land":
		return func(_ *GameState, p *Permanent) bool { return p.IsLand() }
	case "enchantment":
		return func(_ *GameState, p *Permanent) bool { return p.IsEnchantment() }
	case "planeswalker":
		return func(_ *GameState, p *Permanent) bool { return p.IsPlaneswalker() }
	case "token":
		return func(_ *GameState, p *Permanent) bool { return p.IsToken() }
	}
	return func(*GameState, *Permanent) bool { return true } // permanent
}

func sacrificeModifierCond(w string) (func(*GameState, *Permanent) bool, bool) {
	if col, ok := sacrificeColorWords[w]; ok {
		return func(_ *GameState, p *Permanent) bool { return cardHasColor(p.Card, col) }, true
	}
	switch w {
	case "nontoken":
		return func(_ *GameState, p *Permanent) bool { return !p.IsToken() }, true
	case "token":
		return func(_ *GameState, p *Permanent) bool { return p.IsToken() }, true
	case "nonland", "non-land":
		return func(_ *GameState, p *Permanent) bool { return !p.IsLand() }, true
	case "noncreature", "non-creature":
		return func(gs *GameState, p *Permanent) bool { return !gs.IsCreatureOf(p) }, true
	case "nonartifact", "non-artifact":
		return func(_ *GameState, p *Permanent) bool { return !p.IsArtifact() }, true
	case "artifact":
		return func(_ *GameState, p *Permanent) bool { return p.IsArtifact() }, true
	case "enchantment":
		return func(_ *GameState, p *Permanent) bool { return p.IsEnchantment() }, true
	case "legendary":
		return func(_ *GameState, p *Permanent) bool { return cardHasType(p.Card, "legendary") }, true
	case "basic", "snow":
		want := w
		return func(_ *GameState, p *Permanent) bool { return cardHasType(p.Card, want) }, true
	case "untapped":
		return func(_ *GameState, p *Permanent) bool { return !p.Tapped }, true
	case "tapped":
		return func(_ *GameState, p *Permanent) bool { return p.Tapped }, true
	}
	if strings.HasPrefix(w, "non-") && len(w) > 4 {
		sub := singularSacrificeNoun(strings.TrimPrefix(w, "non-"))
		if sub == "" {
			return nil, false
		}
		return func(_ *GameState, p *Permanent) bool { return !permHasSubtypeLoose(p, sub) }, true
	}
	// A subtype used as a modifier ("goblin creature", "snow mountain"):
	if sub := singularSacrificeNoun(w); sub != "" {
		return func(_ *GameState, p *Permanent) bool { return permHasSubtypeLoose(p, sub) }, true
	}
	return nil, false
}

// singularSacrificeNoun maps a (possibly plural) subtype noun to its
// singular spelling. Returns "" for words that aren't plausible subtypes
// (articles, "of", "named", ...), which makes the caller refuse.
func singularSacrificeNoun(w string) string {
	switch w {
	case "", "a", "an", "the", "of", "named", "chosen", "type", "with", "that", "you", "control", "and":
		return ""
	}
	irregular := map[string]string{"elves": "elf", "dwarves": "dwarf", "wolves": "wolf", "foxes": "fox", "mice": "mouse", "fungi": "fungus", "sphinxes": "sphinx", "octopi": "octopus", "pegasi": "pegasus"}
	if s, ok := irregular[w]; ok {
		return s
	}
	for _, r := range w {
		if (r < 'a' || r > 'z') && r != '\'' {
			return ""
		}
	}
	switch {
	case strings.HasSuffix(w, "ies") && len(w) > 4:
		return strings.TrimSuffix(w, "ies") + "y"
	case strings.HasSuffix(w, "ss"):
		return w
	case strings.HasSuffix(w, "s") && len(w) > 3:
		return strings.TrimSuffix(w, "s")
	}
	return w
}

// FindSacrificeVictims picks the permanents an activated ability's
// sacrifice cost will take, or nil when the cost can't be paid. The Hat's
// SacrificeChooser picks among candidates one at a time. Abilities whose
// raw cost text isn't understood fall back to the exported filter (one
// victim, the legacy behaviour).
func FindSacrificeVictims(gs *GameState, seatIdx int, source *Permanent, ab *gameast.Activated) []*Permanent {
	if gs == nil || ab == nil || ab.Cost.Sacrifice == nil || seatIdx < 0 || seatIdx >= len(gs.Seats) || gs.Seats[seatIdx] == nil {
		return nil
	}
	spec, ok := parseSacrificeSpec(ab.Raw)
	if !ok {
		if base := strings.ToLower(ab.Cost.Sacrifice.Base); base == "thing" {
			// "sacrifice ~" whose raw we could not read: still the source.
			spec, ok = sacrificeSpec{self: true, count: 1}, true
		}
	}
	if !ok {
		if v := FindSacrificeTarget(gs, seatIdx, source, ab.Cost.Sacrifice); v != nil {
			return []*Permanent{v}
		}
		return nil
	}
	seat := gs.Seats[seatIdx]
	if spec.attached {
		if source != nil && source.AttachedTo != nil && source.AttachedTo.Controller == seatIdx {
			for _, p := range seat.Battlefield {
				if p == source.AttachedTo {
					return []*Permanent{p}
				}
			}
		}
		return nil
	}
	if spec.self {
		for _, p := range seat.Battlefield {
			if p == source {
				return []*Permanent{p}
			}
		}
		return nil
	}
	var candidates []*Permanent
	sourceMatches := false
	for _, p := range seat.Battlefield {
		if p == nil || p.Card == nil || p.PhasedOut {
			continue
		}
		if spec.excludeSource && p == source {
			continue
		}
		if spec.chosenType && (source == nil || source.ChosenCreatureType == "" ||
			!PermanentIsCreatureType(gs, p, source.ChosenCreatureType)) {
			continue
		}
		if spec.match(gs, p) {
			if p == source {
				// The source may pay its own cost ("Sacrifice three
				// Rats" on Rat King), but only as the last resort: the
				// default pick takes candidates in order.
				sourceMatches = true
				continue
			}
			candidates = append(candidates, p)
		}
	}
	if sourceMatches {
		candidates = append(candidates, source)
	}
	if len(candidates) < spec.count {
		return nil
	}
	chooser, _ := seat.Hat.(SacrificeChooser)
	var victims []*Permanent
	for len(victims) < spec.count {
		pick := candidates[0]
		if chooser != nil && len(candidates) > 1 {
			if p := chooser.ChooseSacrifice(gs, seatIdx, source, "activation_cost", candidates); p != nil {
				for _, c := range candidates {
					if c == p {
						pick = p
						break
					}
				}
			}
		}
		victims = append(victims, pick)
		rest := candidates[:0:0]
		for _, c := range candidates {
			if c != pick {
				rest = append(rest, c)
			}
		}
		candidates = rest
	}
	return victims
}
