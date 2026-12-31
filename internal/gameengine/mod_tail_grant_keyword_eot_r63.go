package gameengine

// mod_tail_grant_keyword_eot_r63.go — generic runtime handler for the
// "<subject> gains <keyword(s)> until end of turn" parsed_tail cluster
// (~105 cards: 72 instant/sorcery standalone — Heroic Intervention, The
// Crowd Goes Wild, Dinosaur Stampede, Undercity Uprising, Rally at the
// Hornburg, … — plus the keyword-grant ARMS of modal Charms/Commands like
// Mardu Charm, Atarka's Command, Valorous Stance, which route here via the
// modal handler's per-mode fallback).
//
// Genuine runtime-handler gap (NOT a parser gap): the consumer
// infrastructure already exists — combat reads these keywords via
// p.HasKeyword (combat.go: trample/deathtouch/lifelink/first strike/double
// strike/vigilance/haste/menace/flying), destroy/SBA read
// p.IsIndestructible (which reads GrantedAbilities), targeting reads
// hexproof via p.HasKeyword — and GrantedAbilities is cleared at end of
// turn (phases.go:401). Only the text→grant step was missing, so these
// spells did NOTHING. We append the granted keyword(s) to the chosen
// creatures' GrantedAbilities (the proven Bloodrush pattern: until-EOT,
// auto-cleaned), honored by every existing p.HasKeyword consumer.
//
// Conservative:
//   - whitelisted single-word evergreen/known keywords only (skip
//     "protection from <X>" and other arg-bearing grants → stay inert);
//   - buffs go to the controller's OWN creatures (every grantable keyword
//     here is beneficial/protective, so own-creature targeting is always
//     the correct, safe line — never a downside);
//   - unrecognized subjects / no legal creature → return false (inert),
//     never mis-resolve.

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// reTailGrantKw captures the keyword list in "... gains <kws> until end of
// turn". The subject is the text preceding "gain(s)".
var reTailGrantKw = regexp.MustCompile(`(?i)\bgains?\s+([a-z, ]+?)\s+until end of turn\b`)

// grantableKeywords are single-word (no-argument) keywords that the engine's
// p.HasKeyword / IsIndestructible consumers honor when present on
// GrantedAbilities. Arg-bearing grants ("protection from X", "ward {2}")
// are intentionally excluded — they need parsing the engine doesn't do here.
var grantableKeywords = map[string]bool{
	"flying": true, "first strike": true, "double strike": true,
	"deathtouch": true, "lifelink": true, "vigilance": true,
	"trample": true, "haste": true, "menace": true, "reach": true,
	"hexproof": true, "indestructible": true, "shroud": true,
	"defender": true, "intimidate": true, "fear": true, "wither": true,
	"infect": true, "skulk": true, "flanking": true, "horsemanship": true,
	"unblockable": true, "lure": true,
}

// resolveGrantKeywordEOTText recognizes "<subject> gains <kw(s)> until end of
// turn" and grants the whitelisted keyword(s) to the controller's creatures
// for the turn. Returns true iff it granted ≥1 keyword to ≥1 creature.
func resolveGrantKeywordEOTText(gs *GameState, src *Permanent, raw string) bool {
	if gs == nil || src == nil {
		return false
	}
	// "<subject> get +X/+Y and gain <kw> until end of turn" carries a P/T
	// change this arm would drop; leave it to resolvePTKeywordResidual,
	// which applies both to the same creatures (#1191).
	if plan, ok := parsePTKeywordClause(raw); ok && plan.HasPT {
		return false
	}
	low := strings.ToLower(strings.TrimSpace(raw))
	// "Until end of turn, <subject> gains <keywords>." is the same grant
	// with the duration written first.
	if rest, ok := strings.CutPrefix(low, "until end of turn, "); ok && !strings.Contains(rest, "until end of turn") {
		low = strings.TrimSuffix(rest, ".") + " until end of turn"
	}
	// "... until end of turn if <condition>" (Odric, Lunarch Marshal;
	// Majestic Myriarch): read the condition when the engine can answer
	// it, otherwise leave the sentence unresolved.
	var cond *gameast.Condition
	if i := strings.Index(low, " until end of turn if "); i >= 0 {
		cond = parseConditionText(strings.TrimSuffix(low[i+len(" until end of turn if "):], "."))
		if cond == nil || !StaticConditionIsEvaluable(cond) {
			return false
		}
		low = low[:i] + " until end of turn"
	}
	mm := reTailGrantKw.FindStringSubmatchIndex(low)
	if mm == nil {
		return false
	}
	kwList := low[mm[2]:mm[3]]
	kws := parseGrantableKeywords(kwList)
	if len(kws) == 0 || len(kws) != grantListLen(kwList) {
		// An unknown word in the keyword list ("gains flying and becomes
		// a Bird") is part of the sentence this arm can't do: stay
		// unresolved rather than grant half of it.
		return false
	}
	// Nothing but punctuation may follow "until end of turn": "... until
	// end of turn and loses defender" / ", then ..." is more sentence.
	if rest := strings.Trim(low[mm[1]:], " .;"); rest != "" {
		return false
	}
	// Subject = the clause preceding "gains".
	subject := strings.TrimSpace(low[:mm[0]])
	if grantSubjectHasOtherClause(subject) {
		return false
	}
	// Conservative guard: if the clause carries trigger/conditional framing
	// ("whenever …", "when …", "at the beginning …", "if …", "as long as
	// …"), this is a triggered/conditional ability the parser failed to
	// structure — NOT an unconditional one-shot grant. Granting it now would
	// ignore the trigger/condition. Stay inert (parser gap, not ours).
	for _, frame := range []string{"whenever", "when ", "at the beginning", "as long as"} {
		if strings.Contains(subject, frame) {
			return false
		}
	}
	if strings.HasPrefix(subject, "if ") || strings.Contains(subject, " if ") {
		return false
	}
	if cond != nil && !evalCondition(gs, src, cond) {
		gs.LogEvent(Event{Kind: "grant_keyword_eot", Seat: controllerSeat(src), Source: sourceName(src),
			Details: map[string]interface{}{"keywords": kws, "targets": 0, "condition": false}})
		return true
	}
	targets := pickGrantSubjects(gs, src, subject)
	if len(targets) == 0 {
		// A mass subject with nothing to grant to ("Ally creatures you
		// control" with no Ally) resolved correctly: nothing happens.
		if strings.Contains(subject, "creatures") && strings.Contains(subject, "you control") {
			gs.LogEvent(Event{Kind: "grant_keyword_eot", Seat: controllerSeat(src), Source: sourceName(src),
				Details: map[string]interface{}{"keywords": kws, "targets": 0}})
			return true
		}
		return false
	}

	granted := 0
	for _, p := range targets {
		for _, kw := range kws {
			if !permHasGranted(p, kw) {
				p.GrantedAbilities = append(p.GrantedAbilities, kw)
				granted++
			}
		}
	}
	if granted == 0 {
		return false
	}
	gs.InvalidateCharacteristicsCache()
	gs.LogEvent(Event{
		Kind:   "grant_keyword_eot",
		Seat:   controllerSeat(src),
		Source: sourceName(src),
		Amount: len(targets),
		Details: map[string]interface{}{
			"keywords": kws,
			"targets":  len(targets),
		},
	})
	return true
}

// grantListLen counts the items of a keyword list ("menace, lifelink, and
// haste" is three).
func grantListLen(s string) int {
	s = strings.ReplaceAll(s, " and ", ", ")
	n := 0
	for _, p := range strings.Split(s, ",") {
		if strings.TrimSpace(p) != "" {
			n++
		}
	}
	return n
}

// grantSubjectHasOtherClause reports a subject that carries another
// clause of the sentence ("target creature becomes a 0/1 and", "it loses
// defender and", "until end of turn, target creature gets +1/+1 and"):
// granting only the keywords would drop the P/T, type or ability change.
func grantSubjectHasOtherClause(subject string) bool {
	// Text before the last comma is framing the exporter left in the
	// clause (the rest of a trigger condition, "this turn,", "during your
	// turn,"); the subject is what follows it.
	if i := strings.LastIndex(subject, ", "); i >= 0 {
		subject = subject[i+2:]
	}
	// "you may have <subject> gain ..." is still a plain grant.
	subject = strings.TrimPrefix(strings.TrimPrefix(subject, "you may "), "have ")
	if strings.HasSuffix(subject, " and") || strings.HasSuffix(subject, ",") || strings.HasPrefix(subject, "and ") {
		return true
	}
	padded := " " + subject + " "
	for _, verb := range []string{" becomes ", " become ", " loses ", " lose ", " gets ", " get ", " has ", " have ",
		" is ", " are ", " can't ", " deals ", " deal ", " untap ", " tap ", " sacrifice ", " put ", " return ",
		" draw ", " switch ", " fights ", " fight ", " until end of turn "} {
		if strings.Contains(padded, verb) {
			return true
		}
	}
	return false
}

// parseGrantableKeywords splits "menace, lifelink, and haste" into the
// whitelisted single-word keywords, dropping any non-whitelisted token.
func parseGrantableKeywords(s string) []string {
	s = strings.ReplaceAll(s, " and ", ", ")
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		k := strings.TrimSpace(p)
		if grantableKeywords[k] {
			out = append(out, k)
		}
	}
	return out
}

// pickGrantSubjects maps the subject clause to the controller's creature(s)
// that receive the grant. Conservative: own creatures only.
//   - "creatures you control" / bare "creatures" / "<N> or more creatures" /
//     "<color/type> creatures you control" → all (matching) own creatures;
//   - "target creature [you control]" / "~" / "this/that creature" / "it" →
//     the controller's highest-power creature (single buff).
func pickGrantSubjects(gs *GameState, src *Permanent, subject string) []*Permanent {
	seat := controllerSeat(src)
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return nil
	}
	bf := gs.Seats[seat].Battlefield

	// Mass grant: "creatures you control [...]" / "creatures gain" (when the
	// subject is plural "creatures ..."). Require "you control" OR a plain
	// "creatures" subject to stay own-only and avoid opponent-mass matches.
	if strings.Contains(subject, "creatures you control") ||
		strings.HasPrefix(subject, "creatures") ||
		(strings.Contains(subject, "creatures") && strings.Contains(subject, "you control")) {
		// Optional color filter ("white creatures you control").
		color := leadingColorWord(subject)
		// Optional creature type ("Ally creatures you control" —
		// Highland Berserker, Joraga Bard): only creatures of that type.
		ctype := leadingCreatureTypeWord(subject)
		var out []*Permanent
		for _, p := range bf {
			if p == nil || p.PhasedOut || !gs.IsCreatureOf(p) {
				continue
			}
			if color != "" && !permHasColor(gs, p, color) {
				continue
			}
			if ctype != "" && !gs.HasTypeOf(p, ctype) {
				continue
			}
			out = append(out, p)
		}
		return out
	}

	// "<Subtype>s you control" ("Humans you control gain hexproof and
	// indestructible until end of turn" — Jirina, Dauntless General; tape
	// r6 g502): own creatures of that creature type.
	if m := reSubtypeYouControl.FindStringSubmatch(subject); m != nil && !grantNonSubtypeNouns[m[1]] {
		var out []*Permanent
		for _, p := range bf {
			if p == nil || p.PhasedOut || !gs.IsCreatureOf(p) {
				continue
			}
			if p == src && strings.HasPrefix(subject, "other ") {
				continue
			}
			for _, sub := range singularCandidates(m[1]) {
				if gs.HasTypeOf(p, sub) {
					out = append(out, p)
					break
				}
			}
		}
		return out
	}

	// Single-target grant: pick own highest-power creature.
	if strings.Contains(subject, "creature") || subject == "~" ||
		strings.Contains(subject, "this creature") || strings.Contains(subject, "that creature") ||
		strings.HasSuffix(subject, " it") || subject == "it" {
		var best *Permanent
		bestPow := -1
		for _, p := range bf {
			if p == nil || p.PhasedOut || !gs.IsCreatureOf(p) {
				continue
			}
			if pw := gs.PowerOf(p); pw > bestPow {
				bestPow, best = pw, p
			}
		}
		if best != nil {
			return []*Permanent{best}
		}
	}
	return nil
}

var reSubtypeYouControl = regexp.MustCompile(`^(?:other )?([a-z]+s) you control$`)

// grantNonSubtypeNouns are plural nouns before "you control" that are not
// creature types; their grants stay unhandled here.
var grantNonSubtypeNouns = map[string]bool{
	"permanents": true, "artifacts": true, "enchantments": true, "lands": true,
	"planeswalkers": true, "tokens": true, "nontokens": true, "battles": true,
}

func permHasGranted(p *Permanent, kw string) bool {
	if p == nil {
		return false
	}
	for _, a := range p.GrantedAbilities {
		if a == kw {
			return true
		}
	}
	return false
}

// leadingColorWord returns a WUBRG color word if the subject names one
// ("white creatures you control"), else "".
// leadingCreatureTypeWord is the single word right before "creatures" in
// a mass subject when it names a creature type rather than a color, a
// quantifier or a state ("ally creatures you control" -> "ally").
func leadingCreatureTypeWord(subject string) string {
	i := strings.Index(subject, " creatures")
	if i <= 0 {
		return ""
	}
	words := strings.Fields(subject[:i])
	if len(words) == 0 {
		return ""
	}
	w := words[len(words)-1]
	switch w {
	case "white", "blue", "black", "red", "green", "colorless", "multicolored", "monocolored",
		"other", "all", "each", "attacking", "blocking", "tapped", "untapped", "nontoken", "token",
		"legendary", "your", "those", "the", "more", "many", "number", "of", "artifact", "enchantment":
		return ""
	}
	if strings.ContainsAny(w, "0123456789") {
		return ""
	}
	return w
}

func leadingColorWord(subject string) string {
	for _, c := range []string{"white", "blue", "black", "red", "green"} {
		if strings.Contains(subject, c+" creature") {
			return c
		}
	}
	return ""
}

func permHasColor(gs *GameState, p *Permanent, colorWord string) bool {
	letter := map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}[colorWord]
	if letter == "" || p == nil || p.Card == nil {
		return false
	}
	for _, c := range p.Card.Colors {
		if strings.EqualFold(c, letter) {
			return true
		}
	}
	return false
}
