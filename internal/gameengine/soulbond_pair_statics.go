package gameengine

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// soulbond_pair_statics.go — what a soulbond creature gives the pair.
//
// Soulbond pairing itself works (keywords_batch2.go), but the static that
// says what the pair gets — "As long as this creature is paired with
// another creature, each of those creatures gets +4/+4" (Wolfir
// Silverheart), "... both creatures have flying" (Wingcrafter) — exports as
// a raw-text conditional_static that nothing read. A paired Wolfir
// Silverheart and its partner dealt their printed damage (tape r3 g203
// #1179-#1183). 24 cards carry the clause in the 2026-10 export; this
// handles the 13 whose grant is a P/T bonus or evergreen keywords (the
// quoted-ability grants are the #1297 machinery).
//
// The effects are §613 continuous effects whose predicate re-reads the
// pairing every time characteristics are computed: the soulbond creature
// and the creature it is paired with, while the pair lasts.

var soulbondPairRE = regexp.MustCompile(`^as long as (?:this creature|~) is paired with another creature, (?:each of those creatures gets \+(\d+)/\+(\d+)|both creatures have (.+))$`)

// soulbondPartner returns the creature src is paired with, or nil.
func soulbondPartner(gs *GameState, src *Permanent) *Permanent {
	if gs == nil || src == nil || !IsPaired(src) {
		return nil
	}
	stamp := src.Flags["paired_timestamp"]
	for _, seat := range gs.Seats {
		if seat == nil {
			continue
		}
		for _, p := range seat.Battlefield {
			if p != nil && p != src && p.Timestamp == stamp && p.Flags != nil &&
				p.Flags["paired_timestamp"] == src.Timestamp {
				return p
			}
		}
	}
	return nil
}

// registerSoulbondPairStatics registers the pair grant of a soulbond
// creature. Called from RegisterContinuousEffectsForPermanent.
func registerSoulbondPairStatics(gs *GameState, p *Permanent) {
	if gs == nil || p == nil || p.Card == nil || p.Card.AST == nil {
		return
	}
	src := p
	pred := func(gs *GameState, t *Permanent) bool {
		if t == nil || !IsPaired(src) {
			return false
		}
		if t == src {
			return true
		}
		return soulbondPartner(gs, src) == t
	}
	for i, ab := range p.Card.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "conditional_static" {
			continue
		}
		m := soulbondPairRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		disc := itoaLayers(i)
		if m[1] != "" {
			pow, _ := strconv.Atoi(m[1])
			tough, _ := strconv.Atoi(m[2])
			registerAnthemPT(gs, p, pow, tough, "soulbond-pair-pt-"+disc, pred)
			continue
		}
		for _, kw := range parseAttachmentKeywords(m[3]) {
			registerKeywordGrant(gs, p, kw, "soulbond-pair-kw-"+disc+"-"+kw, pred)
		}
	}
}
