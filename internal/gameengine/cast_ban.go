package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// cast_ban.go — one-shot "<players> can't cast <type> spells <duration>".
//
//	Single Combat     "Players can't cast creature or planeswalker spells
//	                   until the end of your next turn."
//	Silence           "Your opponents can't cast spells this turn."
//	Permission Denied "Your opponents can't cast noncreature spells this turn."
//	Calamity's Wake   "Players can't cast noncreature spells this turn."
//	Ranger-Captain of Eos  "Sacrifice this creature: Your opponents can't
//	                   cast noncreature spells this turn."
//	Innocuous Researcher   "... you can't cast spells until your next turn."
//
// These export as parsed_tail, opp_cant_cast, cant_cast_typed or a
// restriction modification, and none of them was enforced. A resolved ban
// is recorded on the game state and checked at SpellCapBlocksCast, the
// chokepoint every cast path and the AI's castable-card filters consult.

// CastBan is one recorded "can't cast" effect.
type CastBan struct {
	Controller int      // the player "you" / "your" refers to
	Scope      string   // "all", "opponents" or "you"
	AnyOf      []string // the spell must have one of these types (empty: any spell)
	NoneOf     []string // the spell must have none of these types ("noncreature")
	Until      string   // "this_turn", "your_next_turn", "end_of_your_next_turn"
	StartTurn  int
	Source     string
}

var reCastBan = regexp.MustCompile(`(players|each player|your opponents|each opponent|opponents|you) can't cast ([a-z ,]*?)\s*spells (this turn|until your next turn|until the end of your next turn)`)

var castBanTypeWords = map[string]bool{
	"creature": true, "planeswalker": true, "artifact": true, "enchantment": true,
	"instant": true, "sorcery": true, "land": true, "battle": true,
}

// parseCastBan reads a "... can't cast ... spells <duration>" sentence.
func parseCastBan(text string) (CastBan, bool) {
	m := reCastBan.FindStringSubmatch(strings.ToLower(text))
	if m == nil {
		return CastBan{}, false
	}
	var b CastBan
	switch m[1] {
	case "players", "each player":
		b.Scope = "all"
	case "you":
		b.Scope = "you"
	default:
		b.Scope = "opponents"
	}
	switch m[3] {
	case "this turn":
		b.Until = "this_turn"
	case "until your next turn":
		b.Until = "your_next_turn"
	default:
		b.Until = "end_of_your_next_turn"
	}
	types := strings.TrimSpace(m[2])
	if types != "" {
		for _, w := range strings.FieldsFunc(strings.ReplaceAll(types, " or ", ","), func(r rune) bool { return r == ',' || r == ' ' }) {
			if w == "" {
				continue
			}
			if strings.HasPrefix(w, "non") && castBanTypeWords[strings.TrimPrefix(strings.TrimPrefix(w, "non"), "-")] {
				b.NoneOf = append(b.NoneOf, strings.TrimPrefix(strings.TrimPrefix(w, "non"), "-"))
				continue
			}
			if !castBanTypeWords[w] {
				return CastBan{}, false
			}
			b.AnyOf = append(b.AnyOf, w)
		}
	}
	return b, true
}

// applyCastBanText records the ban a resolving sentence states. False when
// the sentence is not one.
func applyCastBanText(gs *GameState, src *Permanent, text string) bool {
	if gs == nil {
		return false
	}
	b, ok := parseCastBan(text)
	if !ok {
		return false
	}
	b.Controller = controllerSeat(src)
	b.StartTurn = gs.Turn
	b.Source = sourceName(src)
	gs.CastBans = append(gs.CastBans, b)
	gs.LogEvent(Event{
		Kind:   "cast_ban",
		Seat:   b.Controller,
		Source: b.Source,
		Details: map[string]interface{}{
			"scope": b.Scope, "any_of": strings.Join(b.AnyOf, ","),
			"none_of": strings.Join(b.NoneOf, ","), "until": b.Until,
		},
	})
	return true
}

// castBanFromAbilityText finds the "can't cast" sentence among src's
// abilities (cant_cast_typed drops the spell types the text names:
// Ranger-Captain of Eos's "noncreature").
func castBanFromAbilityText(gs *GameState, src *Permanent) bool {
	if src == nil || src.Card == nil || src.Card.AST == nil {
		return false
	}
	for _, ab := range src.Card.AST.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
		}
		if strings.Contains(raw, "can't cast") && applyCastBanText(gs, src, raw) {
			return true
		}
	}
	return false
}

func (b CastBan) applies(gs *GameState, seatIdx int, card *Card) bool {
	switch b.Scope {
	case "opponents":
		if seatIdx == b.Controller {
			return false
		}
	case "you":
		if seatIdx != b.Controller {
			return false
		}
	}
	if b.Until == "this_turn" && gs.Turn != b.StartTurn {
		return false
	}
	for _, t := range b.NoneOf {
		if card != nil && cardHasType(card, t) {
			return false
		}
	}
	if len(b.AnyOf) == 0 {
		return true
	}
	for _, t := range b.AnyOf {
		if card != nil && cardHasType(card, t) {
			return true
		}
	}
	return false
}

// castBanBlocks reports the source of a recorded ban forbidding seatIdx from
// casting card now.
func castBanBlocks(gs *GameState, seatIdx int, card *Card) (bool, string) {
	for _, b := range gs.CastBans {
		if b.applies(gs, seatIdx, card) {
			return true, b.Source
		}
	}
	return false, ""
}

// expireCastBans drops bans whose duration has ended. Called from
// ScanExpiredDurations: "this turn" ends at cleanup, "until your next
// turn" as that turn begins, "until the end of your next turn" at that
// turn's cleanup.
func expireCastBans(gs *GameState, step string) {
	if gs == nil || len(gs.CastBans) == 0 {
		return
	}
	kept := gs.CastBans[:0]
	for _, b := range gs.CastBans {
		ownNextTurn := gs.Active == b.Controller && gs.Turn > b.StartTurn
		expired := b.Controller < 0 || b.Controller >= len(gs.Seats) || gs.Seats[b.Controller] == nil || gs.Seats[b.Controller].Lost
		switch b.Until {
		case "this_turn":
			expired = expired || step == "cleanup" || gs.Turn != b.StartTurn
		case "your_next_turn":
			expired = expired || ownNextTurn
		case "end_of_your_next_turn":
			expired = expired || (ownNextTurn && step == "cleanup")
		}
		if !expired {
			kept = append(kept, b)
		}
	}
	gs.CastBans = kept
}
