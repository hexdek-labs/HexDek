package gameengine

import (
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// percard_trigger_scope.go — does a per_card trigger handler's printed
// ability trigger on THIS event at all?
//
// Per-card OnTrigger handlers listen on global events ("upkeep",
// "creature_attacks", "spell_cast", "permanent_etb") and check "is this
// mine?" inside the handler body. The trigger bridge pushes the handler
// onto the stack BEFORE that body runs, so a "your upkeep" card put a
// trigger on the stack in every player's upkeep that then resolved doing
// nothing (tape review r2 P1: The One Ring 21 phantom triggers in one
// game, Rafiq 44, Coram 45; issue #1277 for the cast family). Whether an
// ability triggers is decided when the event happens (CR 603.2), not when
// it resolves.
//
// The printed trigger condition still says whose event it watches. This
// file reads it from the card's ability text and answers one question:
// can a handler on this event be skipped because the event belongs to the
// wrong player? It answers yes only when EVERY trigger condition on the
// card that could match the event is scoped to the same side (all "your
// upkeep", or all "an opponent casts"). Anything else — no matching
// condition found, a mixed card, unparsed text, a per-card placeholder —
// keeps the historical push, so a handler implementing an effect the text
// does not show is never silenced.

type perCardScope uint8

const (
	perCardScopeUnknown perCardScope = iota // push as before
	perCardScopeYou                         // only the controller's events
	perCardScopeOpp                         // only opponents' events
)

type perCardScopeKey struct {
	ast   *gameast.CardAST
	event string
}

var perCardScopeMemo sync.Map // perCardScopeKey -> perCardScope

// perCardScopeEventClass maps a per-card event to the ctx key naming the
// seat whose event it is, and the trigger-text family that can match it.
func perCardScopeEventClass(event string) (seatKey, family string) {
	switch event {
	case "upkeep", "upkeep_controller":
		return "active_seat", "phase:upkeep"
	case "draw_step":
		return "active_seat", "phase:draw step"
	case "end_step":
		return "active_seat", "phase:end step"
	case "combat_begin":
		return "active_seat", "phase:combat"
	case "creature_attacks", "attack":
		return "attacker_seat", "attack"
	case "spell_cast", "creature_spell_cast", "noncreature_spell_cast",
		"instant_or_sorcery_cast", "spell_cast_by_opponent":
		return "caster_seat", "cast"
	case "permanent_etb", "nonland_permanent_etb":
		return "controller_seat", "enter"
	}
	return "", ""
}

// PerCardTriggerOutOfScope reports whether a per-card trigger handler on
// perm should NOT be put on the stack for this event, because the card's
// printed trigger conditions for the event all belong to the other side
// of the table. Conservative: false whenever in doubt.
func PerCardTriggerOutOfScope(gs *GameState, perm *Permanent, event string, ctx map[string]interface{}) bool {
	if gs == nil || perm == nil || perm.Card == nil || perm.Card.AST == nil || ctx == nil {
		return false
	}
	seatKey, family := perCardScopeEventClass(event)
	if seatKey == "" {
		return false
	}
	seat, ok := ctx[seatKey].(int)
	if !ok {
		return false
	}
	// "Whenever ANOTHER creature you control enters" never triggers off
	// the bearer's own entry (Purphoros, tape g103 #1692).
	if family == "enter" {
		if ent, _ := ctx["perm"].(*Permanent); ent == perm && perCardEnterExcludesSelf(perm.Card) {
			return true
		}
	}
	switch perCardEventScope(perm.Card, event, family) {
	case perCardScopeYou:
		return seat != perm.Controller
	case perCardScopeOpp:
		return seat == perm.Controller
	}
	return false
}

// perCardEnterExcludesSelf reports whether every "enters" trigger
// condition on the card is an "another …" / "other …" wording.
func perCardEnterExcludesSelf(card *Card) bool {
	key := perCardScopeKey{ast: card.AST, event: "\x00enter-excludes-self"}
	if v, ok := perCardScopeMemo.Load(key); ok {
		return v.(perCardScope) == perCardScopeYou
	}
	texts, ok := perCardScopeTexts(card)
	found, excl := 0, 0
	if ok {
		for _, t := range texts {
			for _, cond := range triggerConditions(t) {
				subject := strings.TrimPrefix(strings.TrimPrefix(cond, "whenever "), "when ")
				if subject == cond || !strings.Contains(subject, " enter") {
					continue
				}
				found++
				if strings.HasPrefix(subject, "another ") || strings.HasPrefix(subject, "one or more other ") ||
					strings.HasPrefix(subject, "other ") {
					excl++
				}
			}
		}
	}
	res := perCardScopeUnknown
	if ok && found > 0 && excl == found {
		res = perCardScopeYou
	}
	perCardScopeMemo.Store(key, res)
	return res == perCardScopeYou
}

func perCardEventScope(card *Card, event, family string) perCardScope {
	key := perCardScopeKey{ast: card.AST, event: event}
	if v, ok := perCardScopeMemo.Load(key); ok {
		return v.(perCardScope)
	}
	s := computePerCardEventScope(card, family)
	perCardScopeMemo.Store(key, s)
	return s
}

// perCardScopeTexts returns the lowercased text of every ability on the
// card; ok=false when the text is not trustworthy (parse errors, a
// per-card placeholder).
func perCardScopeTexts(card *Card) ([]string, bool) {
	ast := card.AST
	if len(ast.ParseErrors) > 0 {
		return nil, false
	}
	var texts []string
	for _, ab := range ast.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
			if a.Modification != nil && a.Modification.ModKind == "custom" {
				return nil, false
			}
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Keyword:
			// Cumulative upkeep is "at the beginning of your upkeep".
			if strings.HasPrefix(strings.ToLower(a.Name), "cumulative upkeep") {
				raw = "at the beginning of your upkeep, cumulative upkeep"
			}
		}
		raw = strings.ToLower(strings.TrimSpace(raw))
		if strings.HasPrefix(raw, "<") {
			// "<per-card:…>" / "<long-tail:…>": the real text is not here.
			return nil, false
		}
		if raw != "" {
			texts = append(texts, raw)
		}
	}
	return texts, true
}

func computePerCardEventScope(card *Card, family string) perCardScope {
	texts, ok := perCardScopeTexts(card)
	if !ok {
		return perCardScopeUnknown
	}
	name := strings.ToLower(card.DisplayName())
	short := name
	if i := strings.IndexByte(short, ','); i > 0 {
		short = short[:i]
	}
	found, you, opp := 0, 0, 0
	for _, t := range texts {
		for _, cond := range triggerConditions(t) {
			s, matches := classifyCondition(cond, family, name, short)
			if !matches {
				continue
			}
			found++
			switch s {
			case perCardScopeYou:
				you++
			case perCardScopeOpp:
				opp++
			default:
				return perCardScopeUnknown
			}
		}
	}
	switch {
	case found == 0:
		return perCardScopeUnknown
	case you == found:
		return perCardScopeYou
	case opp == found:
		return perCardScopeOpp
	}
	return perCardScopeUnknown
}

// triggerConditions returns every trigger condition ("at the beginning of
// …", "whenever …", "when …" up to the next comma) in one ability's text,
// including ones quoted inside a granted ability.
func triggerConditions(t string) []string {
	var out []string
	for _, lead := range []string{"at the beginning of ", "whenever ", "when "} {
		rest := t
		for {
			i := strings.Index(rest, lead)
			if i < 0 {
				break
			}
			c := rest[i:]
			if j := strings.IndexAny(c, ",."); j >= 0 {
				c = c[:j]
			}
			out = append(out, c)
			rest = rest[i+len(lead):]
		}
	}
	return out
}

// classifyCondition reports whether cond can match the event family, and
// if so whose event it watches.
func classifyCondition(cond, family, name, short string) (perCardScope, bool) {
	selfRef := func(subject string) bool {
		return strings.HasPrefix(subject, "~") || strings.HasPrefix(subject, "this ") ||
			(name != "" && strings.HasPrefix(subject, name)) ||
			(len(short) >= 3 && strings.HasPrefix(subject, short))
	}
	if kw, ok := strings.CutPrefix(family, "phase:"); ok {
		rest, isPhase := strings.CutPrefix(cond, "at the beginning of ")
		if !isPhase || !strings.Contains(rest, kw) {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasPrefix(rest, "your "), strings.Contains(rest, kw+" on your turn"):
			return perCardScopeYou, true
		case strings.HasPrefix(rest, "each opponent's "), strings.HasPrefix(rest, "each opponent’s "):
			return perCardScopeOpp, true
		}
		return perCardScopeUnknown, true
	}
	subject := ""
	switch {
	case strings.HasPrefix(cond, "whenever "):
		subject = cond[len("whenever "):]
	case strings.HasPrefix(cond, "when "):
		subject = cond[len("when "):]
	default:
		return perCardScopeUnknown, false
	}
	switch family {
	case "attack":
		if !strings.Contains(subject, "attack") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.Contains(subject, "attacks you") || strings.Contains(subject, "attack you"):
			return perCardScopeOpp, true
		case strings.Contains(subject, "opponent") || strings.Contains(subject, "a player") ||
			strings.Contains(subject, "enchanted") || strings.Contains(subject, "each player"):
			return perCardScopeUnknown, true
		case strings.HasPrefix(subject, "you attack") || strings.Contains(subject, "you control") ||
			selfRef(subject) || strings.HasPrefix(subject, "equipped creature"):
			return perCardScopeYou, true
		}
		return perCardScopeUnknown, true
	case "cast":
		if !strings.Contains(subject, " cast") && !strings.HasPrefix(subject, "cast") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.HasPrefix(subject, "you cast"):
			return perCardScopeYou, true
		case strings.HasPrefix(subject, "an opponent casts"), strings.HasPrefix(subject, "each opponent casts"),
			strings.HasPrefix(subject, "one or more opponents cast"):
			return perCardScopeOpp, true
		}
		return perCardScopeUnknown, true
	case "enter":
		if !strings.Contains(subject, " enter") {
			return perCardScopeUnknown, false
		}
		switch {
		case strings.Contains(subject, "an opponent controls") || strings.Contains(subject, "an opponent's control") ||
			strings.Contains(subject, "an opponent’s control") || strings.Contains(subject, "opponents control"):
			return perCardScopeOpp, true
		case strings.Contains(subject, " or another") && !strings.Contains(subject, "you control"):
			return perCardScopeUnknown, true
		case strings.Contains(subject, "you control") || strings.Contains(subject, "under your control"):
			return perCardScopeYou, true
		case selfRef(subject) && !strings.Contains(subject, " or "):
			return perCardScopeYou, true
		}
		return perCardScopeUnknown, true
	}
	return perCardScopeUnknown, false
}
