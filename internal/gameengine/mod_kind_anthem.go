package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// Generic "anthem" modification kind — mass power/toughness modification
// (CR §613 P/T layer for statics; one-shot until-EOT pumps for spells).
//
//	"Creatures [you control | your opponents control | all creatures] get
//	 +X/+Y [until end of turn]."
//
// AST args = [pow, tough, ...scope/duration tokens]. Scope tokens:
//
//	"opponents" — creatures your opponents control
//	"all"       — all creatures
//	"other"     — creatures you control except the source (static only)
//	(default)   — creatures you control
//	"until_eot" — temporary (spell pump); absent on a static ability the
//	              effect is continuous.
//
// Before this handler the `anthem` kind fell through the inert default in
// both dispatch sites (193 cards corpus-wide silently did nothing):
//   - resolveModificationEffect (resolve_helpers.go) — SPELL / triggered
//     effects → applyAnthemSpellEffect (one-shot, until end of turn).
//   - registerASTStaticEffects (layers.go) — a permanent's STATIC ability →
//     registerGenericAnthemStatic (continuous §613 layer effect).
//
// The two paths never double-apply: a static ability is registered as a
// continuous effect; a spell/triggered effect is resolved once.

// anthemHasToken reports whether the anthem arg list contains the scope/
// duration token tok (e.g. "opponents", "all", "other", "until_eot").
func anthemHasToken(args []interface{}, tok string) bool {
	for _, a := range args {
		if s, ok := a.(string); ok && s == tok {
			return true
		}
	}
	return false
}

// anthemPredicate builds the creature filter for an anthem given the source's
// controller and (for the "other" scope) the source permanent. srcPerm may be
// nil on the spell path — "other" then degrades to "your creatures", which is
// harmless because spells don't use the "other" scope.
func anthemPredicate(srcController int, srcPerm *Permanent, args []interface{}) func(*GameState, *Permanent) bool {
	switch {
	case anthemHasToken(args, "all"):
		return func(_ *GameState, _ *Permanent) bool { return true }
	case anthemHasToken(args, "opponents"):
		return func(_ *GameState, t *Permanent) bool { return t.Controller != srcController }
	case anthemHasToken(args, "other"):
		return func(_ *GameState, t *Permanent) bool {
			return t.Controller == srcController && t != srcPerm
		}
	default:
		return func(_ *GameState, t *Permanent) bool { return t.Controller == srcController }
	}
}

// applyAnthemSpellEffect applies a one-shot (until end of turn) P/T change to
// every creature matching the anthem's scope. Used for spell- and trigger-
// resolved anthems. A spell pump always lasts until end of turn (CR §611.2c),
// whether or not the parser captured an explicit "until_eot" token.
func applyAnthemSpellEffect(gs *GameState, src *Permanent, args []interface{}) {
	if gs == nil {
		return
	}
	seat := controllerSeat(src)
	if seat < 0 {
		return
	}
	pow, tough := extractPT(args, 1, 1)
	pred := anthemPredicate(seat, src, args)
	affected := 0
	for _, s := range gs.Seats {
		if s == nil {
			continue
		}
		for _, p := range s.Battlefield {
			if p == nil || p.Card == nil || !p.IsCreature() {
				continue
			}
			if !pred(gs, p) {
				continue
			}
			p.Modifications = append(p.Modifications, Modification{
				Power:     pow,
				Toughness: tough,
				Duration:  "until_end_of_turn",
				Timestamp: gs.NextTimestamp(),
			})
			affected++
		}
	}
	if affected > 0 {
		gs.InvalidateCharacteristicsCache()
	}
	gs.LogEvent(Event{
		Kind:   "anthem",
		Seat:   seat,
		Source: sourceName(src),
		Details: map[string]interface{}{
			"power":     pow,
			"toughness": tough,
			"affected":  affected,
			"duration":  "until_end_of_turn",
		},
	})
}

// registerGenericAnthemStatic registers a continuous §613 P/T anthem for a
// permanent's static ability ("creatures you control get +X/+Y").
func registerGenericAnthemStatic(gs *GameState, p *Permanent, args []interface{}) {
	if gs == nil || p == nil || p.Card == nil {
		return
	}
	pow, tough := extractPT(args, 1, 1)
	pred := anthemPredicate(p.Controller, p, args)
	registerAnthemPT(gs, p, pow, tough, "ast-generic-anthem", pred)
}

// anthemKeywordTail returns the keywords granted by an anthem's "and gain
// <kw>" / "and have <kw>" tail ("creatures you control get +3/+3 and gain
// trample until end of turn", "creatures you control get +1/+1 and have
// flying and indestructible"). The exporter keeps only the P/T in the
// anthem's args, so the keyword lived only in the raw text and was dropped
// (#1191). Scope is the keyword-grant scaffold's ("you_control",
// "other_you_control", "all").
func anthemKeywordTail(raw string) (scope string, kws []string, ok bool) {
	r := strings.ToLower(strings.TrimSpace(raw))
	r = strings.TrimSuffix(strings.TrimSuffix(r, "."), " until end of turn")
	if !strings.Contains(r, " and gain ") && !strings.Contains(r, " and have ") {
		return "", nil, false
	}
	return detectKeywordGrantStatic(r)
}

// massBuffSpellBody repairs the exporter's typed body for "attacking
// creatures get +1/+0 and gain trample until end of turn" (Stampede, Rally
// the Forces, Volcanic Rush, #1191): a single Buff whose filter quantifier is
// "one" (so only one attacker was pumped) and no grant for the keyword
// tail. Any other effect, or raw text that isn't a mass "creatures ... get"
// pump, is returned unchanged. The AST is never mutated.
func massBuffSpellBody(eff gameast.Effect, raw string) gameast.Effect {
	b, ok := eff.(*gameast.Buff)
	if !ok || b == nil || b.Target.Targeted {
		return eff
	}
	r := strings.ToLower(strings.TrimSpace(raw))
	if !massBuffRawRE.MatchString(r) {
		return eff
	}
	fixed := *b
	if fixed.Target.Quantifier == "one" || fixed.Target.Quantifier == "" {
		fixed.Target.Quantifier = "each"
	}
	out := []gameast.Effect{&fixed}
	if kws := keywordTailWords(r); len(kws) > 0 {
		for _, kw := range kws {
			out = append(out, &gameast.GrantAbility{AbilityName: kw, Target: fixed.Target, Duration: "until_end_of_turn"})
		}
	}
	if len(out) == 1 {
		return out[0]
	}
	return &gameast.Sequence{Items: out}
}

var massBuffRawRE = regexp.MustCompile(`^(?:until end of turn, )?(?:attacking |blocking |other )?creatures (?:you control )?get [+-]\d+/[+-]\d+`)

// keywordTailWords returns the grantable keywords in an "and gain <kw>[,
// <kw>, and <kw>]" tail, whatever the subject.
func keywordTailWords(r string) []string {
	i := strings.Index(r, " and gain ")
	if i < 0 {
		return nil
	}
	tail := strings.TrimSuffix(strings.TrimSuffix(r[i+len(" and gain "):], "."), " until end of turn")
	if j := strings.IndexAny(tail, ".;\n\""); j >= 0 {
		tail = tail[:j]
	}
	tail = strings.ReplaceAll(tail, " and ", ",")
	var kws []string
	seen := map[string]bool{}
	for _, part := range strings.Split(tail, ",") {
		kw := strings.TrimSpace(part)
		if grantableKeywordVocab[kw] && !seen[kw] {
			seen[kw] = true
			kws = append(kws, kw)
		}
	}
	return kws
}
