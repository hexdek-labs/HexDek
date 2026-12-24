package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// remains_exiled_grant.go — "you may play/cast those cards for as long as
// they remain exiled" after a clause that exiled them (#1190).
//
// The parser splits these abilities: one sentence exiles (Thief of Sanity's
// "exile one of them face down", Psychic Theft's "exile that card",
// Brainstealer Dragon's "exile the top card of each opponent's library"),
// and the permission is a separate node: impulse_play (20 nodes),
// look_at_and_play_those (Mindleecher, Outrageous Robbery, Ixhel),
// play_lands_cast_spells_from (Elder Brain) or while_exiled_rider
// ("for as long as that card remains exiled, its owner may cast it").
//
// The impulse_play arm ignored the referent: it exiled the CONTROLLER's
// top library card and granted that one until end of turn, so the stolen
// card was never castable and the caster got an unrelated free card. The
// other three kinds had no resolve case at all.
//
// The referent is what THIS resolution exiled: each seat's exile pile is
// marked when ResolveStackTop starts (resolvingExileMarks), and the cards
// past the mark are "that card" / "those cards". The grant lasts while the
// card stays exiled (GrantWhileInZone): it outlives the source and does not
// revive if the card is exiled again later.

func exileMarks(gs *GameState) []int {
	if gs == nil {
		return nil
	}
	marks := make([]int, len(gs.Seats))
	for i, s := range gs.Seats {
		if s != nil {
			marks[i] = len(s.Exile)
		}
	}
	return marks
}

// exiledThisResolution returns the cards put into any exile pile since the
// innermost resolution began, in seat order. nil outside a resolution.
func exiledThisResolution(gs *GameState) []*Card {
	if gs == nil || len(gs.resolvingExileMarks) == 0 {
		return nil
	}
	marks := gs.resolvingExileMarks[len(gs.resolvingExileMarks)-1]
	var out []*Card
	for i, s := range gs.Seats {
		if s == nil || i >= len(marks) {
			continue
		}
		for j := marks[i]; j < len(s.Exile); j++ {
			if c := s.Exile[j]; c != nil {
				out = append(out, c)
			}
		}
	}
	return out
}

var (
	remainsExiledRE   = regexp.MustCompile(`\bremains? exiled\b`)
	withoutPayingRE   = regexp.MustCompile(`without paying (?:its|their) mana costs?`)
	anyTypeManaRE     = regexp.MustCompile(`mana of any type can be spent|spend mana as though it were mana of any (?:color|type)|spend colorless mana as though it were mana of any color`)
	castOnlyRE        = regexp.MustCompile(`\bcast\b`)
	playRE            = regexp.MustCompile(`\bplay\b`)
	ownerMayRE        = regexp.MustCompile(`\bits owner may\b|\btheir owners? may\b`)
	conditionalTailRE = regexp.MustCompile(` if (?:you control|it'?s|you'?ve|you have)\b`)
)

// isRemainsExiledGrant: the permission text is the "for as long as it
// remains exiled" family.
func isRemainsExiledGrant(text string) bool {
	return remainsExiledRE.MatchString(strings.ToLower(text))
}

// grantRemainsExiled grants play/cast permission on what this resolution
// exiled, per the permission text. Returns the number of cards granted.
func grantRemainsExiled(gs *GameState, src *Permanent, text string) int {
	return grantExiledThisResolution(gs, src, text, GrantWhileInZone)
}

// grantExiledThisResolution is grantRemainsExiled with an explicit grant
// lifetime ("until_end_of_turn", "until_end_of_next_turn", while_in_zone).
func grantExiledThisResolution(gs *GameState, src *Permanent, text, duration string) int {
	low := strings.ToLower(strings.TrimSpace(text))
	seat := controllerSeat(src)
	if gs == nil || seat < 0 || seat >= len(gs.Seats) {
		return 0
	}
	// A permission with a rider the grant cannot express ("if you control
	// a Kavu", "if it's a creature spell") is left alone rather than
	// granted unconditionally.
	if conditionalTailRE.MatchString(low) {
		return 0
	}
	free := withoutPayingRE.MatchString(low)
	anyColor := anyTypeManaRE.MatchString(low)
	castOnly := castOnlyRE.MatchString(low) && !playRE.MatchString(low)
	toOwner := ownerMayRE.MatchString(low)
	granted := 0
	for _, c := range exiledThisResolution(gs) {
		if c == nil {
			continue
		}
		if castOnly && cardHasTypeName(c, "land") {
			continue // "cast spells from among those cards": lands can't be cast
		}
		holder := seat
		if toOwner && c.Owner >= 0 && c.Owner < len(gs.Seats) {
			holder = c.Owner
		}
		perm := &ZoneCastPermission{
			Zone:              ZoneExile,
			Keyword:           "remains_exiled",
			ManaCost:          -1,
			RequireController: holder,
			SourceName:        sourceName(src),
			Duration:          duration,
			SpendAnyColor:     anyColor,
		}
		if duration != GrantWhileInZone {
			perm.GrantTurn = gs.Turn
		}
		if free {
			perm.ManaCost = 0
		}
		if src != nil {
			perm.SourceTimestamp = src.Timestamp
		}
		RegisterZoneCastGrant(gs, c, perm)
		granted++
	}
	gs.LogEvent(Event{
		Kind:   "permission_granted",
		Seat:   seat,
		Source: sourceName(src),
		Amount: granted,
		Details: map[string]interface{}{
			"permission": "play_exiled",
			"duration":   duration,
			"free":       free,
			"any_color":  anyColor,
			"to_owner":   toOwner,
		},
	})
	return granted
}

// remainsExiledStaticKinds are the bare permission statics the parser
// emits with empty args and the sentence only in Raw.
var remainsExiledStaticKinds = map[string]bool{
	"look_at_and_play_those":      true,
	"play_lands_cast_spells_from": true,
	"while_exiled_rider":          true,
	"for_each_rider":              true,
}

// remainsExiledStaticEffect turns such a static into a resolvable sentence
// carrying its raw text, or nil.
func remainsExiledStaticEffect(st *gameast.Static) gameast.Effect {
	if st == nil || st.Modification == nil || !remainsExiledStaticKinds[st.Modification.ModKind] {
		return nil
	}
	// "For each card exiled this way, …" loads with a for_each Condition:
	// the grant already covers every card the resolution exiled. Any other
	// condition is a real gate the grant cannot express.
	if st.Condition != nil && st.Condition.Kind != "for_each" {
		return nil
	}
	if !isRemainsExiledGrant(st.Raw) {
		return nil
	}
	return &gameast.ModificationEffect{ModKind: "remains_exiled_grant", Args: []interface{}{st.Raw}}
}

// resolvingAbilityRaw is the printed text of the innermost resolving
// triggered or activated ability ("" for a spell or outside resolution).
func resolvingAbilityRaw(gs *GameState) string {
	if gs == nil || len(gs.resolvingItems) == 0 {
		return ""
	}
	item := gs.resolvingItems[len(gs.resolvingItems)-1]
	if item == nil {
		return ""
	}
	if item.Trigger != nil {
		return item.Trigger.Raw
	}
	if item.Source != nil && item.Source.Card != nil && item.Source.Card.AST != nil &&
		item.AbilityIdx >= 0 && item.AbilityIdx < len(item.Source.Card.AST.Abilities) {
		if a, ok := item.Source.Card.AST.Abilities[item.AbilityIdx].(*gameast.Activated); ok {
			return a.Raw
		}
	}
	return ""
}

var exileTopOfPlayersLibraryRE = regexp.MustCompile(`exile the top (card|two cards|three cards|four cards|five cards|(\d+) cards) of (?:each opponent's|each player's|target player's|target opponent's|that player's|their) library`)

// exileTopOfPlayersLibraryCount reads "exile the top N card(s) of <player>'s
// library" off an ability's text.
func exileTopOfPlayersLibraryCount(raw string) (int, bool) {
	m := exileTopOfPlayersLibraryRE.FindStringSubmatch(strings.ToLower(raw))
	if m == nil {
		return 0, false
	}
	switch m[1] {
	case "card":
		return 1, true
	case "two cards":
		return 2, true
	case "three cards":
		return 3, true
	case "four cards":
		return 4, true
	case "five cards":
		return 5, true
	}
	n := 0
	for _, ch := range m[2] {
		n = n*10 + int(ch-'0')
	}
	return n, n > 0
}

// impulseReferentRE: an impulse_play permission whose object is a card an
// earlier clause exiled ("you may cast that card this turn", "you may play
// the exiled cards until the end of your next turn", "you may play them
// this turn").
//
// Only the plain shape: an alternative cost ("by paying life …", "by
// discarding a card rather than …") or a condition ("if it's a spell with
// …") is not expressible as a grant and keeps the old behaviour.
var impulseReferentRE = regexp.MustCompile(`^you may (?:cast|play) (?:that card|those cards|the exiled cards?|them|it|that spell)(?: without paying (?:its|their) mana costs?)?(?: this turn| until end of turn| until the end of your next turn)(?: without paying (?:its|their) mana costs?)?(?:,? and (?:mana of any type can be spent|you may spend mana as though it were mana of any (?:color|type)) to cast (?:it|them|that spell|those spells))?\.?$`)

// impulseGrantDuration reads the lifetime off a "this turn" / "until the end
// of your next turn" permission.
func impulseGrantDuration(text string) string {
	if strings.Contains(strings.ToLower(text), "next turn") {
		return "until_end_of_next_turn"
	}
	return "until_end_of_turn"
}
