package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// temp_control_target.go — "Gain control of target <noun> until end of
// turn." (Act of Treason and ~40 more).
//
// The exporter writes the sentence as a bare temp_control Modification
// with no target. The engine's handler for it (temp_control_mod_r63.go)
// therefore steals the opponents' highest-power CREATURE whatever the
// card says: Metallic Mastery ("target artifact") took a creature, Claim
// the Firstborn ("creature with mana value 3 or less") took any creature,
// Catch ("target permanent") could never take a land or an artifact. This
// rebuilds the sentence as a GainControl node with the printed target and
// an until-end-of-turn duration; resolveGainControl already untaps the
// creature, lets it attack this turn and gives it back at cleanup. A noun
// it doesn't understand ("creature or Vehicle", "creature with power 4 or
// less") is left as exported.

var tempControlTargetRE = regexp.MustCompile(`^gain control of target (.+?) until end of turn$`)
var tempControlMVRE = regexp.MustCompile(`^(.+?) with mana value (\d+) or (less|greater)$`)

func postProcessTempControlTarget(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "temp_control" || len(st.Modification.Args) != 0 {
			continue
		}
		m := tempControlTargetRE.FindStringSubmatch(strings.ToLower(strings.TrimSpace(st.Raw)))
		if m == nil {
			continue
		}
		f, ok := tempControlFilter(m[1])
		if !ok {
			continue
		}
		st.Modification = &gameast.Modification{
			ModKind: "typed_spell_effect",
			Args:    []interface{}{&gameast.GainControl{Target: f, Duration: "until_end_of_turn"}},
		}
	}
	for _, face := range card.Faces {
		postProcessTempControlTarget(face)
	}
}

func tempControlFilter(noun string) (gameast.Filter, bool) {
	op, mv := "", 0
	if m := tempControlMVRE.FindStringSubmatch(noun); m != nil {
		noun = m[1]
		mv, _ = strconv.Atoi(m[2])
		op = "<="
		if m[3] == "greater" {
			op = ">="
		}
	}
	f, ok := libraryTuckFilter(noun)
	if !ok {
		return f, false
	}
	if op != "" {
		f.ManaValueOp, f.ManaValue = op, &mv
	}
	return f, true
}
