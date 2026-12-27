package gameengine

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// enters_additional_counter.go — "Each other Warrior creature you control
// enters with an additional +1/+1 counter on it" (Bramblewood Paragon,
// Oona's Blackguard, Slinza, Sage of Fables, Grumgully, Tromell, Renata,
// Dragonstorm Globe) and "each other creature you control of the chosen
// type enters with an additional +1/+1 counter on it" (Metallic Mimic).
//
// These are replacement effects that modify how another permanent enters
// (CR 614.1c, 614.12). No engine path read them: the exporter writes them
// as enters_additional_counter / each_other_qualified_rider / parsed_tail
// statics that nothing handles, so the creature entered with no counter
// (lane 30 probe). This applies them as the permanent enters, next to the
// entering permanent's own "enters with N counters" (ApplyStaticETBCounters),
// before any enters trigger looks at it.

var entersAdditionalCounterRE = regexp.MustCompile(`^each (other )?(.+?) you control( of the chosen type)? enters with an additional \+1/\+1 counter on it$`)

type entersAdditionalSpec struct {
	other, creature, nontoken, chosen bool
	subtype, notSubtype               string
}

func parseEntersAdditionalCounter(raw string) (entersAdditionalSpec, bool) {
	m := entersAdditionalCounterRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return entersAdditionalSpec{}, false
	}
	s := entersAdditionalSpec{other: m[1] != "", chosen: m[3] != ""}
	for _, w := range strings.Fields(m[2]) {
		switch {
		case w == "creature":
			s.creature = true
		case w == "nontoken":
			s.nontoken = true
		case strings.HasPrefix(w, "non-") && isPlainWord(w[4:]):
			s.notSubtype = w[4:]
		case isPlainWord(w) && s.subtype == "":
			s.subtype = w
		default:
			return entersAdditionalSpec{}, false
		}
	}
	if !s.creature && s.subtype == "" {
		return entersAdditionalSpec{}, false
	}
	return s, true
}

func isPlainWord(w string) bool {
	if w == "" {
		return false
	}
	for _, r := range w {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

func (s entersAdditionalSpec) applies(gs *GameState, src, ent *Permanent) bool {
	if s.creature && !ent.IsCreature() {
		return false
	}
	if s.nontoken && ent.IsToken() {
		return false
	}
	if s.subtype != "" && !PermanentIsCreatureType(gs, ent, s.subtype) {
		return false
	}
	if s.notSubtype != "" && PermanentIsCreatureType(gs, ent, s.notSubtype) {
		return false
	}
	if s.chosen && (src.ChosenCreatureType == "" || !PermanentIsCreatureType(gs, ent, src.ChosenCreatureType)) {
		return false
	}
	return true
}

// ApplyOthersEntersWithAdditionalCounters puts the additional +1/+1
// counters that permanents ent's controller already controls give it.
func ApplyOthersEntersWithAdditionalCounters(gs *GameState, ent *Permanent) {
	if gs == nil || ent == nil || ent.Card == nil {
		return
	}
	seat := ent.Controller
	if seat < 0 || seat >= len(gs.Seats) || gs.Seats[seat] == nil {
		return
	}
	n := 0
	for _, src := range gs.Seats[seat].Battlefield {
		// The entering permanent's own text doesn't apply to it (it isn't
		// on the battlefield yet as it enters, CR 614.12).
		if src == nil || src == ent || src.Card == nil || src.Card.AST == nil || src.PhasedOut {
			continue
		}
		if src.Flags != nil && src.Flags["face_down"] != 0 {
			continue
		}
		for _, ab := range src.Card.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Condition != nil {
				continue
			}
			spec, ok := parseEntersAdditionalCounter(st.Raw)
			if !ok || !spec.applies(gs, src, ent) {
				continue
			}
			n++
			gs.LogEvent(Event{
				Kind:   "enters_additional_counter",
				Seat:   seat,
				Source: src.Card.DisplayName(),
				Amount: 1,
				Details: map[string]interface{}{
					"entering":     ent.Card.DisplayName(),
					"counter_kind": "+1/+1",
					"rule":         "614.1c",
				},
			})
		}
	}
	if n > 0 {
		PutCountersTriggered(gs, ent, "+1/+1", n, ent)
		gs.InvalidateCharacteristicsCache()
	}
}
