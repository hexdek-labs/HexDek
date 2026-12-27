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
// (CR 614.12). No engine path read them: the exporter writes them
// as enters_additional_counter / each_other_qualified_rider / parsed_tail
// statics that nothing handles, so the creature entered with no counter
// (lane 30 probe). This applies them as the permanent enters, next to the
// entering permanent's own "enters with N counters" (ApplyStaticETBCounters),
// before any enters trigger looks at it.

// Also: any counter kind ("an additional vigilance counter" — Tayam,
// Luminous Enigma), an "A and B" type union with a mana-value split
// ("each other Vehicle and creature you control enters with an additional
// +1/+1 counter on it if its mana value is 4 or less. Otherwise, it enters
// with three additional +1/+1 counters on it" — Thunderous Velocipede),
// and a graveyard source ("As long as this creature is in your graveyard,
// each Human creature you control enters with an additional +1/+1 counter
// on it" — Dearly Departed).
var entersAdditionalCounterRE = regexp.MustCompile(`^each (other )?(.+?) you control( of the chosen type)? enters with an additional ([a-z+/0-9-]+) counter on it(?: if its mana value is (\d+) or less\. otherwise, it enters with (two|three|four|five) additional [a-z+/0-9-]+ counters on it)?\.?$`)

// entersAdditionalGraveyardPrefix: a graveyard-source version of the text.
const entersAdditionalGraveyardPrefix = "as long as this creature is in your graveyard, "

type entersAdditionalSpec struct {
	other, creature, nontoken, chosen bool
	subtype, notSubtype               string
	anyOf                             []string // "vehicle and creature": either
	kind                              string   // counter kind
	mvAtMost, bigN                    int      // mana value split: 1 if mv <= mvAtMost, else bigN
}

var entersAdditionalWords = map[string]int{"two": 2, "three": 3, "four": 4, "five": 5}

func parseEntersAdditionalCounter(raw string) (entersAdditionalSpec, bool) {
	m := entersAdditionalCounterRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return entersAdditionalSpec{}, false
	}
	s := entersAdditionalSpec{other: m[1] != "", chosen: m[3] != "", kind: m[4]}
	if m[5] != "" {
		n := 0
		for _, c := range m[5] {
			n = n*10 + int(c-'0')
		}
		s.mvAtMost, s.bigN = n, entersAdditionalWords[m[6]]
	}
	if a, b, ok := strings.Cut(m[2], " and "); ok && isPlainWord(a) && isPlainWord(b) {
		s.anyOf = []string{a, b}
		return s, true
	}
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
	if len(s.anyOf) > 0 {
		for _, t := range s.anyOf {
			if (t == "creature" && ent.IsCreature()) || (t != "creature" && (ent.hasType(t) || PermanentIsCreatureType(gs, ent, t))) {
				return true
			}
		}
		return false
	}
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
	if s.chosen && (src == nil || src.ChosenCreatureType == "" || !PermanentIsCreatureType(gs, ent, src.ChosenCreatureType)) {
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
	counts := map[string]int{}
	var kinds []string
	add := func(source string, spec entersAdditionalSpec) {
		n := 1
		if spec.bigN > 0 && ent.Card.CMC > spec.mvAtMost {
			n = spec.bigN
		}
		if _, seen := counts[spec.kind]; !seen {
			kinds = append(kinds, spec.kind)
		}
		counts[spec.kind] += n
		gs.LogEvent(Event{
			Kind:   "enters_additional_counter",
			Seat:   seat,
			Source: source,
			Amount: n,
			Details: map[string]interface{}{
				"entering":     ent.Card.DisplayName(),
				"counter_kind": spec.kind,
				"rule":         "614.12",
			},
		})
	}
	// Graveyard sources (Dearly Departed): the text works only while the
	// card is in its owner's graveyard.
	for _, c := range gs.Seats[seat].Graveyard {
		if c == nil || c.AST == nil {
			continue
		}
		for _, ab := range c.AST.Abilities {
			st, ok := ab.(*gameast.Static)
			if !ok {
				continue
			}
			rest, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(st.Raw)), entersAdditionalGraveyardPrefix)
			if !ok {
				continue
			}
			if spec, ok := parseEntersAdditionalCounter(rest); ok && !spec.chosen && spec.applies(gs, nil, ent) {
				add(c.DisplayName(), spec)
			}
		}
	}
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
			add(src.Card.DisplayName(), spec)
		}
	}
	for _, k := range kinds {
		PutCountersTriggered(gs, ent, k, counts[k], ent)
	}
	if len(kinds) > 0 {
		gs.InvalidateCharacteristicsCache()
	}
}
