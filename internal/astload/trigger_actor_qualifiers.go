package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessTriggerActorQualifiers restores qualifiers of a structured
// trigger actor that the exporter dropped from the subject phrase:
//
//   - "Whenever a creature token leaves the battlefield" (Twilight Drover,
//     Zurgo Stormrender, Dance of Many) exports the actor as a plain
//     creature, so every creature leaving matched. The loader adds the
//     Extra "token" the engine's actor matcher checks.
//   - "Whenever a legendary creature you control with mana value 4 or
//     greater enters" (Faramir, Steward of Gondor) loses the mana-value
//     bound; the loader sets ManaValueOp / ManaValue.
//
// Only the subject phrase (before the trigger verb) is read, so a "token"
// or "mana value" in the effect text is never mistaken for a qualifier.
func postProcessTriggerActorQualifiers(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		t, ok := ab.(*gameast.Triggered)
		if !ok || t.Trigger.Actor == nil {
			continue
		}
		a := t.Trigger.Actor
		switch strings.ToLower(a.Base) {
		case "self", "this", "it", "this_creature", "this_permanent":
			continue
		}
		subj := triggerSubjectPhrase(t.Raw)
		if subj == "" {
			continue
		}
		if actorTokenRE.MatchString(subj) && !strings.Contains(subj, "nontoken") && !a.NonToken && !actorHasExtra(a, "token") {
			a.Extra = append(a.Extra, "token")
		}
		if a.ManaValueOp == "" && a.ManaValue == nil {
			if m := actorManaValueRE.FindStringSubmatch(subj); m != nil {
				if n, err := strconv.Atoi(m[1]); err == nil {
					op := ">="
					if m[2] == "less" {
						op = "<="
					}
					a.ManaValueOp, a.ManaValue = op, &n
				}
			}
		}
	}
}

var (
	actorSubjectRE   = regexp.MustCompile(`^(?:whenever|when) (.+?) (?:enters|leaves|dies|is put into|attacks|becomes|deals)\b`)
	actorTokenRE     = regexp.MustCompile(`\btokens?\b`)
	actorManaValueRE = regexp.MustCompile(`with mana value (\d+) or (greater|less)`)
)

func triggerSubjectPhrase(raw string) string {
	m := actorSubjectRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(raw)))
	if m == nil {
		return ""
	}
	return m[1]
}

func actorHasExtra(f *gameast.Filter, want string) bool {
	for _, e := range f.Extra {
		if strings.EqualFold(strings.TrimSpace(e), want) {
			return true
		}
	}
	return false
}
