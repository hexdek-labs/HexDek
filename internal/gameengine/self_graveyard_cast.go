package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// self_graveyard_cast.go — a card's own "You may cast this card from your
// graveyard [as long as you control a Zombie]" (Gravecrawler, Scourge of
// Nel Toth's kin, Haakon's "but not from anywhere else", Kess-style "or
// from exile"). The static parses to Modification{cast_from_gy} and
// nothing turned it into permission, so the card could never be cast from
// the graveyard (CR 601.3: a player casts a spell only when a rule or
// effect allows it). The permission is read while the card is in its
// owner's graveyard and its condition holds, the way top-of-library
// casting is (top_of_library_cast.go). Shapes with an alternative cost
// ("by paying ...", "by discarding ...") or a condition not read here stay
// closed.

const selfGraveyardGrantSource = "self_graveyard_cast"

var reSelfGraveyardCast = regexp.MustCompile(`^you may cast this card from your graveyard(?: or from exile)?(?:, but not from anywhere else)?(?: as long as you control (?:a|an) ([a-z ]+?)(?: permanent| creature)?)?(?:\. if you do, .*)?$`)

// selfGraveyardCastCondition returns (allowed-by-text, condition subject,
// also from exile).
func selfGraveyardCastCondition(c *Card) (bool, string, bool) {
	if c == nil || c.AST == nil {
		return false, "", false
	}
	for _, ab := range c.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "cast_from_gy" {
			continue
		}
		text := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(modArgString(st.Modification.Args, 0))), ".")
		if m := reSelfGraveyardCast.FindStringSubmatch(text); m != nil {
			return true, m[1], strings.Contains(text, "or from exile")
		}
	}
	return false, "", false
}

// controlsPermanentOfKind: "a Zombie", "a black or green" (permanent).
func controlsPermanentOfKind(gs *GameState, seat int, kind string) bool {
	if kind == "" {
		return true
	}
	words := strings.Split(strings.ReplaceAll(kind, " or ", ","), ",")
	for _, p := range gs.Seats[seat].Battlefield {
		if p == nil || p.PhasedOut {
			continue
		}
		for _, w := range words {
			w = strings.TrimSpace(w)
			if w == "" {
				continue
			}
			if l := colorLetterFromWord(w); l != "" {
				for _, c := range gs.ColorsOf(p) {
					if strings.EqualFold(c, l) {
						return true
					}
				}
				continue
			}
			if gs.HasTypeOf(p, w) || gs.HasSubtypeOf(p, w) {
				return true
			}
		}
	}
	return false
}

func colorLetterFromWord(w string) string {
	return map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}[w]
}

// selfGraveyardGrant registers or removes the card's own graveyard-cast
// permission as its zone and condition change.
func selfGraveyardGrant(gs *GameState, card *Card) {
	if gs == nil || card == nil || card.Owner < 0 || card.Owner >= len(gs.Seats) || gs.Seats[card.Owner] == nil {
		return
	}
	existing := gs.ZoneCastGrants[card]
	ok, kind, fromExile := selfGraveyardCastCondition(card)
	zone := ""
	for _, c := range gs.Seats[card.Owner].Graveyard {
		if c == card {
			zone = ZoneGraveyard
		}
	}
	if zone == "" && fromExile {
		for _, c := range gs.Seats[card.Owner].Exile {
			if c == card {
				zone = ZoneExile
			}
		}
	}
	if !ok || zone == "" || !controlsPermanentOfKind(gs, card.Owner, kind) {
		if existing != nil && existing.SourceName == selfGraveyardGrantSource {
			RemoveZoneCastGrant(gs, card)
		}
		return
	}
	if existing != nil {
		if existing.SourceName == selfGraveyardGrantSource && existing.Zone != zone {
			existing.Zone = zone
		}
		return
	}
	perm := &ZoneCastPermission{Zone: zone, Keyword: "static_graveyard_cast", ManaCost: -1, RequireController: card.Owner, SourceName: selfGraveyardGrantSource}
	RegisterZoneCastGrant(gs, card, perm)
}
