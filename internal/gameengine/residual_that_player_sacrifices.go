package gameengine

import (
	"regexp"
	"strings"
)

// residual_that_player_sacrifices.go — "At the beginning of each player's
// upkeep, that player sacrifices a monocolored creature of their choice."
// (Defiler of Souls; tape r7 g604: never happened.) The clause exports as
// an untyped_effect; a dozen upkeep / end-step cards use the shape
// ("that player sacrifices a creature / a land / an artifact / a non-Elf
// creature / a green or white permanent of their choice").
//
// "That player" is the trigger's recorded player when there is one, and
// otherwise the active player (the player whose step it is, for the
// "each player's upkeep" family). The player chooses: ChooseForcedSacrifice.

var reResThatPlayerSacrifices = regexp.MustCompile(`^that player sacrifices (?:a|an) (.+?) of their choice\.?$`)

// reResGroupSacrifices is the edict said of a group: "each opponent
// sacrifices a creature of their choice" (Kaya's Guile's mode), "each
// player sacrifices a land". Each of those players chooses and sacrifices
// one (CR 701.21a).
// reResTargetSacrifices is the targeted edict: "target opponent
// sacrifices a creature of their choice" (Pharika's Libation, Silverquill
// Command, Extract the Truth's modes). The caster picks the player (an
// opponent with a matching permanent, the one with the most), who chooses.
var reResTargetSacrifices = regexp.MustCompile(`^target (opponent|player) sacrifices (?:a|an) (.+?)(?: of their choice)?\.?$`)

var reResGroupSacrifices = regexp.MustCompile(`^each (opponent|player) sacrifices (?:a|an) (.+?)(?: of their choice)?\.?$`)

var sacNouns = map[string]bool{"creature": true, "land": true, "artifact": true, "enchantment": true, "planeswalker": true, "permanent": true}

// sacFilterFromPhrase turns "monocolored creature", "non-elf creature",
// "artifact, creature, or land", "green or white permanent", "nonland,
// nontoken permanent" into a predicate. ok=false for anything else.
func sacFilterFromPhrase(gs *GameState, phrase string) (func(*Permanent) bool, bool) {
	p := strings.ReplaceAll(strings.ToLower(phrase), ",", " ")
	words := strings.Fields(p)
	if len(words) == 0 {
		return nil, false
	}
	var types, colors, notWords []string
	mono, nontoken := false, false
	for _, w := range words {
		switch {
		case w == "or":
		case sacNouns[w]:
			types = append(types, w)
		case colorWords[w] != "":
			colors = append(colors, colorWords[w])
		case w == "monocolored":
			mono = true
		case w == "nontoken":
			nontoken = true
		case strings.HasPrefix(w, "non-") && len(w) > 4:
			notWords = append(notWords, w[4:])
		case strings.HasPrefix(w, "non") && len(w) > 3:
			notWords = append(notWords, w[3:])
		default:
			return nil, false
		}
	}
	if len(types) == 0 {
		return nil, false
	}
	return func(q *Permanent) bool {
		if q == nil || q.Card == nil || q.PhasedOut {
			return false
		}
		typeOK := false
		for _, t := range types {
			if t == "permanent" || gs.HasTypeOf(q, t) {
				typeOK = true
				break
			}
		}
		if !typeOK {
			return false
		}
		if nontoken && q.IsToken() {
			return false
		}
		for _, n := range notWords {
			if gs.HasTypeOf(q, n) || gs.HasSubtypeOf(q, n) || cardHasType(q.Card, n) {
				return false
			}
		}
		cols := GetEffectiveCharacteristics(gs, q).Colors
		if mono && len(cols) != 1 {
			return false
		}
		if len(colors) > 0 {
			hit := false
			for _, c := range cols {
				for _, want := range colors {
					if strings.EqualFold(c, want) || colorWords[strings.ToLower(c)] == want {
						hit = true
					}
				}
			}
			if !hit {
				return false
			}
		}
		return true
	}, true
}

func resolveThatPlayerSacrificesResidual(gs *GameState, src *Permanent, raw string) bool {
	low := strings.ToLower(strings.TrimSpace(raw))
	if g := reResTargetSacrifices.FindStringSubmatch(low); g != nil && gs != nil {
		match, ok := sacFilterFromPhrase(gs, g[2])
		if !ok {
			return false
		}
		best, most := -1, 0
		for _, opp := range gs.Opponents(controllerSeat(src)) {
			n := 0
			for _, q := range gs.Seats[opp].Battlefield {
				if match(q) {
					n++
				}
			}
			if n > most {
				best, most = opp, n
			}
		}
		if best >= 0 {
			forcedSacrifice(gs, src, best, match)
		}
		return true
	}
	if g := reResGroupSacrifices.FindStringSubmatch(low); g != nil && gs != nil {
		match, ok := sacFilterFromPhrase(gs, g[2])
		if !ok {
			return false
		}
		seats := gs.Opponents(controllerSeat(src))
		if g[1] == "player" {
			seats = APNAPOrder(gs)
		}
		for _, seat := range seats {
			if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
				continue
			}
			forcedSacrifice(gs, src, seat, match)
		}
		return true
	}
	m := reResThatPlayerSacrifices.FindStringSubmatch(low)
	if m == nil || gs == nil {
		return false
	}
	match, ok := sacFilterFromPhrase(gs, m[1])
	if !ok {
		return false
	}
	seat, _, has := resolvingTriggerEvent(gs)
	if !has || seat < 0 {
		seat = gs.Active
	}
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil || gs.Seats[seat].Lost {
		return true
	}
	forcedSacrifice(gs, src, seat, match)
	return true
}

// forcedSacrifice has seat choose and sacrifice one of its permanents
// matching match (ChooseForcedSacrifice).
func forcedSacrifice(gs *GameState, src *Permanent, seat int, match func(*Permanent) bool) {
	var cands []*Permanent
	for _, q := range gs.Seats[seat].Battlefield {
		if match(q) {
			cands = append(cands, q)
		}
	}
	if v := ChooseForcedSacrifice(gs, seat, cands, sourceName(src)); v != nil {
		SacrificePermanent(gs, v, sourceName(src))
	}
}
