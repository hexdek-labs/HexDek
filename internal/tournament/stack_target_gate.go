package tournament

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
	"github.com/hexdek/hexdek/internal/gameengine"
)

// stack_target_gate.go — #1274: an instant or sorcery whose spell body
// targets a spell or an ability can't be cast with an empty stack (CR
// 601.2c: no legal target). The castable list only knew counterspells
// (CardHasCounterSpell) and creature removal, so Imp's Mischief ("change
// the target of target spell with a single target") was cast in a main
// phase with nothing to target.

var (
	reStackTargetText = regexp.MustCompile(`\btarget (?:(?:instant|sorcery|creature|noncreature|artifact|enchantment|multicolored|colorless|monocolored|white|blue|black|red|green|nonred|nonblack|nonblue|nonwhite|nongreen|legendary|or|and/or),? )*(?:spell|activated ability|triggered ability|activated or triggered ability)\b`)
	// "target spell or nonland permanent" can target a permanent instead.
	reStackOrPermanent = regexp.MustCompile(`spell(?:,| or)[a-z ]*(?:permanent|creature)|(?:permanent|creature)(?:,| or)[a-z ]*spell`)
)

// spellNeedsStackTarget: c is an instant/sorcery whose first spell
// sentence targets a spell or ability. Modal spells (another mode may need
// no stack target) and counterspells (their own gate) are excluded.
func spellNeedsStackTarget(c *gameengine.Card) bool {
	if c == nil || c.AST == nil {
		return false
	}
	tl := strings.ToLower(c.TypeLine + " " + strings.Join(c.Types, " "))
	if !strings.Contains(tl, "instant") && !strings.Contains(tl, "sorcery") {
		return false
	}
	if gameengine.CardHasCounterSpell(c) {
		return false
	}
	for _, ab := range c.AST.Abilities {
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil {
			continue
		}
		switch st.Modification.ModKind {
		case "typed_spell_effect", "spell_effect":
		default:
			continue
		}
		raw := strings.ToLower(st.Raw)
		if strings.Contains(raw, "choose one") || strings.Contains(raw, "•") {
			return false
		}
		if len(st.Modification.Args) > 0 {
			if _, isChoice := st.Modification.Args[0].(*gameast.Choice); isChoice {
				return false
			}
		}
		// The first clause of the first spell sentence decides ("put X
		// counters on target creature. Then counter up to one target
		// spell" needs no spell).
		for _, sep := range []string{". ", ", then ", " then "} {
			if i := strings.Index(raw, sep); i >= 0 {
				raw = raw[:i]
			}
		}
		return reStackTargetText.MatchString(raw) && !reStackOrPermanent.MatchString(raw)
	}
	return false
}
