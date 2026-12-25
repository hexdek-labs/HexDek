package gameengine

import (
	"regexp"
	"strings"
)

// emblem_generic.go — emblem triggered abilities whose effect is ordinary
// text (#1429).
//
// emblems.go executes a fixed list of emblem shapes; every other emblem
// was created but did nothing. Most of the rest are a standard trigger
// head plus an effect sentence the residual-text resolver already runs:
//
//	at the beginning of your end step, create a 9/9 blue kraken creature token
//	at the beginning of your upkeep, ...
//	at the beginning of combat on your turn, create a 1/1 white soldier ...
//	whenever you cast a spell, draw a card
//	whenever you cast an instant or sorcery spell, ...
//	whenever a land you control enters, you may draw a card
//
// The head is matched here and the effect resolves through
// resolveResidualByText with the emblem as its source. An effect the
// resolver does not recognise reports a parser_gap when the trigger
// fires, so it stays visible.

type emblemGenericTrigger struct {
	event  string // FireCardTrigger event name
	scope  string // "your" or "each"
	filter string // spell filter / entering permanent type
	effect string
}

var (
	reEmblemPhase  = regexp.MustCompile(`^at the beginning of (your|each) (upkeep|end step), (.+)$`)
	reEmblemCombat = regexp.MustCompile(`^at the beginning of combat on your turn, (.+)$`)
	reEmblemCast   = regexp.MustCompile(`^whenever you cast (?:a|an) (?:(instant or sorcery|creature|noncreature|artifact|enchantment|red|blue|black|white|green|[a-z]+) )?spell, (.+)$`)
	reEmblemEnters = regexp.MustCompile(`^whenever (?:a|an) (creature|land|artifact) you control enters, (.+)$`)
)

// parseEmblemGenericTrigger matches a generic emblem trigger. Shapes
// emblems.go executes itself are excluded so they never run twice.
func parseEmblemGenericTrigger(t string) (emblemGenericTrigger, bool) {
	switch {
	case reEmblemCastDmg.MatchString(t), reEmblemCastMill.MatchString(t), reEmblemArtifactD.MatchString(t):
		return emblemGenericTrigger{}, false
	case t == "whenever you cast a spell, exile target permanent",
		t == "whenever a creature you control enters, it deals damage equal to its power to any target",
		strings.HasPrefix(t, "at the beginning of combat on your turn, put three +1/+1 counters on target artifact you control"):
		return emblemGenericTrigger{}, false
	}
	if m := reEmblemPhase.FindStringSubmatch(t); m != nil {
		ev := "upkeep"
		if m[2] == "end step" {
			ev = "end_step"
		}
		return emblemGenericTrigger{event: ev, scope: m[1], effect: m[3]}, true
	}
	if m := reEmblemCombat.FindStringSubmatch(t); m != nil {
		return emblemGenericTrigger{event: "combat_begin", scope: "your", effect: m[1]}, true
	}
	if m := reEmblemCast.FindStringSubmatch(t); m != nil {
		return emblemGenericTrigger{event: "spell_cast", filter: m[1], effect: m[2]}, true
	}
	if m := reEmblemEnters.FindStringSubmatch(t); m != nil {
		return emblemGenericTrigger{event: "permanent_etb", filter: m[1], effect: m[2]}, true
	}
	return emblemGenericTrigger{}, false
}

func runEmblemGenericTrigger(gs *GameState, em *Emblem, g emblemGenericTrigger, event string, ctx map[string]interface{}) {
	if event != g.event {
		return
	}
	owner := em.Owner
	switch g.event {
	case "upkeep", "end_step", "combat_begin":
		active, ok := emblemCtxInt(ctx, "active_seat")
		if !ok || (g.scope == "your" && active != owner) {
			return
		}
	case "spell_cast":
		caster, ok := emblemCtxInt(ctx, "caster_seat")
		if !ok || caster != owner {
			return
		}
		card, _ := ctx["card"].(*Card)
		if !emblemSpellMatches(card, g.filter) {
			return
		}
	case "permanent_etb":
		perm, _ := ctx["perm"].(*Permanent)
		if perm == nil || perm.Controller != owner {
			return
		}
		switch g.filter {
		case "creature":
			if !gs.IsCreatureOf(perm) {
				return
			}
		case "land":
			if !perm.IsLand() {
				return
			}
		case "artifact":
			if !perm.IsArtifact() {
				return
			}
		}
	}
	src := &Permanent{
		Card:       &Card{Name: em.Source + " emblem", Owner: owner},
		Controller: owner,
		Owner:      owner,
		Flags:      map[string]int{},
		Counters:   map[string]int{},
	}
	gs.LogEvent(Event{
		Kind:   "emblem_trigger",
		Seat:   owner,
		Source: src.Card.Name,
		Details: map[string]interface{}{
			"event":  g.event,
			"effect": g.effect,
			"rule":   "114.4",
		},
	})
	if resolveResidualByText(gs, src, g.effect) {
		return
	}
	gs.LogEvent(Event{
		Kind:   "parser_gap",
		Seat:   owner,
		Source: src.Card.Name,
		Details: map[string]interface{}{
			"snippet": "emblem: " + g.effect,
			"reason":  "unresolved_emblem_effect",
		},
	})
}

// emblemSpellMatches: the cast spell satisfies the trigger's spell filter.
func emblemSpellMatches(card *Card, filter string) bool {
	if filter == "" {
		return true
	}
	if card == nil {
		return false
	}
	switch filter {
	case "instant or sorcery":
		return cardHasType(card, "instant") || cardHasType(card, "sorcery")
	case "noncreature":
		return !cardHasType(card, "creature")
	case "creature", "artifact", "enchantment":
		return cardHasType(card, filter)
	}
	if code, ok := colorWords[filter]; ok {
		return cardHasColor(card, code)
	}
	// A creature type ("elf"): the card's subtype.
	return cardHasSubtype(card, filter) || cardHasType(card, filter)
}
