package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// count_phrase.go — #1290 (remainder): amounts that count something.
//
// "You gain 1 life for each creature you control" (Folk Medicine),
// "you gain 2 life for each shrine you control" (Honden of Cleansing Fire),
// "each opponent loses X life and you gain X life, where X is the number of
// creatures in your party" (Malakir Blood-Priest), "draw cards equal to the
// number of elves you control". The exporter writes "var" for every one of
// these amounts, which evaluated to 0. astload now carries the counted
// phrase as ScalingAmount{kind: "count_phrase", args: [multiplier, phrase]}
// and this file counts it against the live game state.
//
// The phrase grammar is deliberately strict. A phrase it does not fully
// recognise returns ok=false, and the amount stays 0 exactly as before,
// rather than being counted as something it is not.

var (
	cpCounterOnSelfRE = regexp.MustCompile(
		`^([+\-0-9/a-z]*) ?counters? on (?:it|~|this [a-z]+)$`)
	cpGreatestAmongRE = regexp.MustCompile(
		`^greatest (power|toughness|mana value) among (?:other )?creatures you control$`)
	cpGraveyardRE = regexp.MustCompile(
		`^(?:([a-z\-]+) )?cards? in (your graveyard|all graveyards)$`)
	cpWithKeywordRE = regexp.MustCompile(
		`^(.+ you control) with (flying|vigilance|trample|haste|reach|deathtouch|lifelink|menace|defender|flash|hexproof|indestructible|first strike|double strike)$`)
	cpBattlefieldRE = regexp.MustCompile(
		`^([a-z\- ]+?) (you control|on the battlefield|your opponents control|an opponent controls|opponents control)$`)
)

// isCountedAmount: n is a count_phrase amount, whose 0 is a real 0.
func isCountedAmount(n *gameast.NumberOrRef) bool {
	sa, ok := n.ScalingVal()
	return ok && sa != nil && sa.ScalingKind == "count_phrase"
}

// isWholeHandAmount: the discard amount is "your hand" (astload binds
// "discard your hand" / "discards their hand" to it).
func isWholeHandAmount(n *gameast.NumberOrRef) bool {
	sa, ok := n.ScalingVal()
	return ok && sa != nil && sa.ScalingKind == "whole_hand"
}

var cpCardTypes = map[string]bool{
	"artifact": true, "battle": true, "creature": true, "enchantment": true,
	"instant": true, "land": true, "planeswalker": true, "sorcery": true,
	"kindred": true, "tribal": true,
}

var cpColorWords = map[string]string{
	"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G",
}

// evalCountPhrase counts phrase for src's controller.
func evalCountPhrase(gs *GameState, src *Permanent, phrase string) (int, bool) {
	if gs == nil || src == nil {
		return 0, false
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0, false
	}
	p := strings.TrimSpace(strings.ToLower(phrase))
	p = strings.TrimSuffix(p, ".")
	p = strings.TrimPrefix(p, "the ")
	p = strings.TrimPrefix(p, "number of ")
	p = strings.TrimSpace(p)

	switch p {
	case "creatures those opponents control", "creatures those players control", "creatures that player controls":
		// Call the Coppercoats: the players the spell targets.
		return countCreaturesOfTargetedPlayers(gs), true
	case "opponent you have", "opponents you have":
		return residualLiveOpponents(gs, seat), true
	case "opponents who control more lands than you", "opponents who control more creatures than you":
		// Priest of the Blessed Graf / Keeper of the Accord family.
		land := strings.Contains(p, "lands")
		mine := cpCountByType(gs, seat, land)
		n := 0
		for _, opp := range gs.LivingOpponents(seat) {
			if cpCountByType(gs, opp, land) > mine {
				n++
			}
		}
		return n, true
	case "player", "players":
		n := 0
		for i := range gs.Seats {
			if gs.Seats[i] != nil && !SeatHasLeftGame(gs, i) {
				n++
			}
		}
		return n, true
	case "creature in your party", "creatures in your party":
		return CountParty(gs, seat), true
	case "card in your hand", "cards in your hand":
		return len(gs.Seats[seat].Hand), true
	case "card in your library", "cards in your library":
		return len(gs.Seats[seat].Library), true
	case "your life total":
		return gs.Seats[seat].Life, true
	case "experience counter you have", "experience counters you have":
		return gs.Seats[seat].Flags["experience_counters"], true
	case "creature that died this turn", "creatures that died this turn":
		return gs.TurnDeaths, true
	case "nontoken creature that died this turn", "nontoken creatures that died this turn":
		// Rise of the Dread Marn (tape r11 g1003/g1004): unread, the
		// count fell to the 1-token default with no creature dead.
		return gs.TurnNontokenDeaths, true
	case "token you created this turn", "tokens you created this turn",
		"token you've created this turn", "tokens you've created this turn":
		// Thalisse, Reverent Medium (tape r10 g902): unrecognised, the
		// amount fell to the 1-token default and made a Spirit at X=0.
		return gs.Seats[seat].Turn.TokensCreated, true
	case "spell you've cast this turn", "spells you've cast this turn":
		return gs.Seats[seat].Turn.SpellsCast, true
	case "card you've discarded this turn", "cards you've discarded this turn":
		return gs.Seats[seat].Turn.Discarded, true
	case "life you've lost this turn":
		return gs.Seats[seat].Turn.LifeLost, true
	case "amount of life you gained this turn", "life you gained this turn":
		return gs.Seats[seat].Turn.LifeGained, true
	case "color among permanents you control", "colors among permanents you control":
		return forEachDistinctColors(gs, seat, false), true
	case "different kinds of counters among permanents you control":
		kinds := map[string]bool{}
		for _, q := range gs.Seats[seat].Battlefield {
			if q == nil || q.PhasedOut {
				continue
			}
			for k, v := range q.Counters {
				if v > 0 {
					kinds[k] = true
				}
			}
		}
		return len(kinds), true
	}
	if strings.HasPrefix(p, "your devotion to ") {
		return residualDevotion(gs, seat, strings.TrimPrefix(p, "your devotion to "))
	}
	if m := cpGreatestAmongRE.FindStringSubmatch(p); m != nil {
		other := strings.Contains(p, "among other ")
		best := 0
		for _, q := range gs.Seats[seat].Battlefield {
			if q == nil || q.PhasedOut || !gs.IsCreatureOf(q) || (other && q == src) {
				continue
			}
			v := 0
			switch m[1] {
			case "power":
				v = gs.PowerOf(q)
			case "toughness":
				v = gs.ToughnessOf(q)
			default:
				v = q.ManaValue()
			}
			if v > best {
				best = v
			}
		}
		return best, true
	}
	if m := cpCounterOnSelfRE.FindStringSubmatch(p); m != nil {
		kind := strings.TrimSpace(m[1])
		if kind == "" {
			n := 0
			for _, v := range src.Counters {
				n += v
			}
			return n, true
		}
		return forEachCounterTotal(src, kind), true
	}
	if m := cpGraveyardRE.FindStringSubmatch(p); m != nil {
		word := m[1]
		seats := []int{seat}
		if m[2] == "all graveyards" {
			seats = seats[:0]
			for i := range gs.Seats {
				seats = append(seats, i)
			}
		}
		n := 0
		for _, i := range seats {
			if i < 0 || i >= len(gs.Seats) || gs.Seats[i] == nil {
				continue
			}
			for _, c := range gs.Seats[i].Graveyard {
				if c != nil && (word == "" || cardHasTypeWord(c, word)) {
					n++
				}
			}
		}
		return n, true
	}
	// "attacking creature(s)" with no controller named: every attacker.
	if strings.HasPrefix(p, "attacking ") && !strings.Contains(p, " control") {
		p += " on the battlefield"
	}
	// "<noun> you control with <keyword>" (Alert Heedbonder: "creature you
	// control with vigilance").
	keyword := ""
	if m := cpWithKeywordRE.FindStringSubmatch(p); m != nil {
		p, keyword = m[1], m[2]
	}
	if m := cpBattlefieldRE.FindStringSubmatch(p); m != nil {
		pred, ok := cpPermanentPredicate(gs, src, m[1])
		if ok && keyword != "" {
			inner := pred
			pred = func(q *Permanent) bool { return inner(q) && gs.HasKeywordOf(q, keyword) }
		}
		if !ok {
			return 0, false
		}
		var seats []int
		switch m[2] {
		case "you control":
			seats = []int{seat}
		case "on the battlefield":
			for i := range gs.Seats {
				seats = append(seats, i)
			}
		default:
			seats = gs.Opponents(seat)
		}
		n := 0
		for _, i := range seats {
			if i < 0 || i >= len(gs.Seats) || gs.Seats[i] == nil {
				continue
			}
			for _, q := range gs.Seats[i].Battlefield {
				if q != nil && !q.PhasedOut && pred(q) {
					n++
				}
			}
		}
		return n, true
	}
	return 0, false
}

// cpPermanentPredicate parses "[adjectives] <noun>" — "other creature",
// "nontoken artifact", "attacking elf", "black creature", "forest",
// "shrine". Every word must be understood, or ok=false.
func cpPermanentPredicate(gs *GameState, src *Permanent, np string) (func(*Permanent) bool, bool) {
	words := strings.Fields(np)
	if len(words) == 0 {
		return nil, false
	}
	noun := words[len(words)-1]
	var preds []func(*Permanent) bool
	for _, w := range words[:len(words)-1] {
		switch w {
		case "other":
			preds = append(preds, func(q *Permanent) bool { return q != src })
		case "nontoken":
			preds = append(preds, func(q *Permanent) bool { return !q.IsToken() })
		case "attacking":
			preds = append(preds, func(q *Permanent) bool { return q.IsAttacking() })
		case "tapped":
			preds = append(preds, func(q *Permanent) bool { return q.Tapped })
		case "equipped":
			// "the number of equipped creatures you control" (Barret
			// Wallace, Jor Kadeen): an Equipment is attached to it.
			preds = append(preds, func(q *Permanent) bool { return permanentIsEquipped(gs, q) })
		case "enchanted":
			preds = append(preds, func(q *Permanent) bool { return permanentIsEnchanted(gs, q) })
		case "untapped":
			preds = append(preds, func(q *Permanent) bool { return !q.Tapped })
		case "nonbasic":
			preds = append(preds, func(q *Permanent) bool { return !gs.HasSupertypeOf(q, "basic") })
		case "legendary", "basic", "snow":
			sup := w
			preds = append(preds, func(q *Permanent) bool { return gs.HasSupertypeOf(q, sup) })
		case "colorless":
			preds = append(preds, func(q *Permanent) bool { return len(gs.ColorsOf(q)) == 0 })
		case "multicolored":
			preds = append(preds, func(q *Permanent) bool { return len(gs.ColorsOf(q)) > 1 })
		default:
			code, ok := cpColorWords[w]
			if !ok {
				// A card-type adjective ("artifact creature").
				if t := cpSingular(w); cpCardTypes[t] {
					preds = append(preds, func(q *Permanent) bool { return gs.HasTypeOf(q, t) })
					continue
				}
				return nil, false
			}
			preds = append(preds, func(q *Permanent) bool {
				for _, c := range gs.ColorsOf(q) {
					if strings.EqualFold(c, code) {
						return true
					}
				}
				return false
			})
		}
	}
	var base func(*Permanent) bool
	switch sing := cpSingular(noun); {
	case sing == "permanent":
		base = func(*Permanent) bool { return true }
	case sing == "token":
		base = func(q *Permanent) bool { return q.IsToken() }
	case cpCardTypes[sing]:
		base = func(q *Permanent) bool { return gs.HasTypeOf(q, sing) }
	default:
		if !isResidualPlainWord(noun) || residualStructuralWords[noun] {
			return nil, false
		}
		base = func(q *Permanent) bool { return permanentHasSubtypeNoun(gs, q, noun) }
	}
	return func(q *Permanent) bool {
		if !base(q) {
			return false
		}
		for _, f := range preds {
			if !f(q) {
				return false
			}
		}
		return true
	}, true
}

// cpSingular strips a plural "s" ("creatures" -> "creature"). Subtype
// nouns are matched by pluralizing the permanent's own subtypes instead,
// so this is used only for card-type words.
func cpSingular(w string) string {
	if w == "sorceries" {
		return "sorcery"
	}
	return strings.TrimSuffix(w, "s")
}

// permanentHasSubtypeNoun: q has a subtype whose singular or plural form
// is noun ("elf"/"elves", "plains", "shrine"/"shrines").
func permanentHasSubtypeNoun(gs *GameState, q *Permanent, noun string) bool {
	// A changeling is every creature type (CR 702.73a), and a creature
	// that is the chosen type by its own ability has that type: Krenko
	// counts Changeling Outcast among "Goblins you control".
	if ct, ok := creatureTypeForNoun(noun); ok && permIsCreatureTypeByAbility(q, ct) {
		return true
	}
	ch := GetEffectiveCharacteristics(gs, q)
	// Subtypes come from the type line; a token built without one carries
	// its subtypes in Types, so read both.
	for _, list := range [][]string{ch.Subtypes, ch.Types} {
		for _, sub := range list {
			s := strings.ToLower(sub)
			if cpCardTypes[s] {
				continue
			}
			if s == noun || pluralizeCreatureType(s) == noun || s+"es" == noun {
				return true
			}
		}
	}
	return false
}

// cardHasTypeWord: card c (in a graveyard) has the exact card type or
// subtype word, singular or plural ("creature", "instants", "elf").
func cardHasTypeWord(c *Card, word string) bool {
	sing := cpSingular(word)
	for _, t := range c.Types {
		low := strings.ToLower(t)
		if low == word || low == sing || pluralizeCreatureType(low) == word {
			return true
		}
	}
	return false
}

// cpCountByType counts the lands (land=true) or creatures seat controls.
func cpCountByType(gs *GameState, seat int, land bool) int {
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut {
			continue
		}
		if (land && p.IsLand()) || (!land && p.IsCreature()) {
			n++
		}
	}
	return n
}

// creatureTypeForNoun maps a printed type noun ("goblins", "elves",
// "goblin") to the creature type it names, if it names one.
func creatureTypeForNoun(noun string) (string, bool) {
	noun = strings.ToLower(strings.TrimSpace(noun))
	if isCreatureTypeWord(noun) {
		return noun, true
	}
	for w := range creatureTypeWords {
		if pluralizeCreatureType(w) == noun {
			return w, true
		}
	}
	return "", false
}

// countCreaturesOfTargetedPlayers counts the creatures controlled by the
// players the resolving spell or ability targets.
func countCreaturesOfTargetedPlayers(gs *GameState) int {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return 0
	}
	it := gs.resolvingItems[len(gs.resolvingItems)-1]
	if it == nil {
		return 0
	}
	n := 0
	seen := map[int]bool{}
	for _, t := range it.Targets {
		if t.Kind != TargetKindSeat || seen[t.Seat] || t.Seat < 0 || t.Seat >= len(gs.Seats) {
			continue
		}
		seen[t.Seat] = true
		n += countCreaturesControlled(gs, t.Seat)
	}
	return n
}
