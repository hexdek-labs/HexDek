package gameengine

import (
	"regexp"
	"strings"
	"sync"

	"github.com/hexdek/hexdek/internal/gameast"
)

// trigger_doubling.go — "If a triggered ability of <permanent> you control
// triggers, that ability triggers an additional time." (Roaming Throne,
// Katara the Fearless, Twinflame Travelers, Annie Joins Up, Clara Oswald,
// Splinter Radical Rat, Mirror Room.)
//
// The engine had one trigger-doubling hook, the would_fire_etb_trigger
// replacement chain, which Panharmonicon / Yarok / Ancient Greenwarden use:
// they double triggers BY THE EVENT that caused them (something entering).
// The doublers here double triggers BY THEIR SOURCE: any triggered ability
// of a matching permanent, whatever the event — attack, death, upkeep,
// cast. They were printed as statics nothing read (Roaming Throne logged
// "trigger doubling not yet implemented"; Katara and Clara hooked only the
// ETB chain, so their creatures' attack and dies triggers fired once).
//
// The rule (CR 603.2d) is applied at the two places every triggered
// ability is put on the stack: pushTriggeredAbility (AST triggers) and
// pushPerCardTrigger (per_card handlers). Each doubler that matches the
// trigger's source adds one more instance. ETB triggers count their
// copies once, in FireETBTriggerEventFor, together with the event-based
// doublers (Panharmonicon + Roaming Throne on a chosen-type creature's ETB
// is three triggers, not four), and the ETB dispatch loops push those
// copies with source doubling suppressed.
//
// The source filter is read from the printed text with the same subject
// parser the enters observers use (etbSubjectFromRaw), and "of the chosen
// type" is checked against the doubler's chosen creature type. A filter it
// cannot read (Delney's "with power 2 or less", Harmonic Prodigy's "a
// Shaman or another Wizard") is skipped: such a card doubles nothing
// rather than the wrong thing. Wizard's Staff ("of equipped creature") is
// prowess_instances.go's and is left to it.

var triggerDoublerRE = regexp.MustCompile(`^if a triggered ability of (.+?) triggers, (?:that ability|it) triggers an additional time$`)

// sourceTriggerDoubler is one parsed "triggers an additional time" static.
type sourceTriggerDoubler struct {
	spec       etbSubjectSpec
	chosenType bool // "... of the chosen type" (Roaming Throne)
}

var sourceTriggerDoublerMemo sync.Map // *gameast.CardAST -> []sourceTriggerDoubler

// sourceTriggerDoublersOf returns the card's source-based trigger doublers
// (nil when it has none).
func sourceTriggerDoublersOf(card *Card) []sourceTriggerDoubler {
	if card == nil || card.AST == nil {
		return nil
	}
	if v, ok := sourceTriggerDoublerMemo.Load(card.AST); ok {
		return v.([]sourceTriggerDoubler)
	}
	// A Room's door abilities work only once that door is unlocked, which
	// the engine does not track (Mirror Room // Fractured Realm): skip
	// rather than double every trigger from a locked door.
	if cardHasType(card, "room") || strings.Contains(strings.ToLower(card.TypeLine), "room") {
		sourceTriggerDoublerMemo.Store(card.AST, []sourceTriggerDoubler(nil))
		return nil
	}
	var texts []string
	for _, ab := range card.AST.Abilities {
		if st, ok := ab.(*gameast.Static); ok {
			texts = append(texts, st.Raw)
		}
	}
	if card.AST.OracleText != "" {
		texts = append(texts, perCardOracleTexts(card.AST.OracleText)...)
	}
	var out []sourceTriggerDoubler
	seen := map[string]bool{}
	for _, t := range texts {
		t = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(t)), ".")
		m := triggerDoublerRE.FindStringSubmatch(t)
		if m == nil || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		subject := m[1]
		if strings.Contains(subject, "equipped creature") {
			continue // Wizard's Staff: prowess_instances.go
		}
		d := sourceTriggerDoubler{}
		if s, ok := strings.CutSuffix(subject, " of the chosen type"); ok {
			subject, d.chosenType = s, true
		}
		spec := etbSubjectFromRaw("whenever "+subject+" enters", card.DisplayName())
		if spec.kind != etbSubjObserver || spec.qualified || spec.who == "opp" {
			continue
		}
		d.spec = spec
		out = append(out, d)
	}
	sourceTriggerDoublerMemo.Store(card.AST, out)
	return out
}

// sourceTriggerExtra is how many additional times a triggered ability of
// src triggers because of source-based doublers its controller controls.
func sourceTriggerExtra(gs *GameState, src *Permanent) int {
	if gs == nil || src == nil || src.Card == nil || gs.triggerDoublingSuppressed > 0 {
		return 0
	}
	seat := src.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return 0
	}
	n := 0
	for _, q := range gs.Seats[seat].Battlefield {
		if q == nil || q.Card == nil || q.Card.AST == nil || q.PhasedOut || IsFaceDown(q) {
			continue
		}
		for _, d := range sourceTriggerDoublersOf(q.Card) {
			if d.spec.excludesSelf && q == src {
				continue
			}
			if m, ok := d.spec.matches(src); !ok || !m {
				continue
			}
			if d.chosenType && (q.ChosenCreatureType == "" || !PermanentIsCreatureType(gs, src, q.ChosenCreatureType)) {
				continue
			}
			n++
		}
	}
	return n
}

// withoutSourceTriggerDoubling runs push with source doubling suppressed:
// the extra instances of a trigger, and ETB copies whose count already
// includes the source doublers.
func withoutSourceTriggerDoubling(gs *GameState, push func()) {
	if gs == nil {
		push()
		return
	}
	gs.triggerDoublingSuppressed++
	defer func() { gs.triggerDoublingSuppressed-- }()
	push()
}
