package gameengine

import (
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// spell_ability_word_body.go — an ability word on an instant or sorcery is
// only a label (CR 207.2c): "Radiance - Target creature and each other
// creature that shares a color with it get +1/+1 until end of turn",
// "Domain - Target player discards a card for each basic land type among
// lands you control", "Paradox - Draw a card for each spell you've cast
// this turn from anywhere other than your hand". The exporter keeps a body
// it cannot type as Static{ability_word [word, "raw"|"condition_only",
// text]}, which was not a spell body, so the spell resolved doing nothing
// (and the census counted it as fully typed). The body text now resolves
// through the residual reader, which does the sentence only when it reads
// all of it.

// abilityWordSequenceWords label several sentences that work together (a
// vote, an offer, a shared payment); their first sentence alone is not the
// spell.
var abilityWordSequenceWords = map[string]bool{
	"will of the council": true, "council's dilemma": true, "tempting offer": true, "join forces": true,
}

// AbilityWordSpellBodyText is the body text of an ability-word static that
// is a spell sentence, or false. The corpus census asks it too.
func AbilityWordSpellBodyText(st *gameast.Static) (string, bool) {
	if st == nil || st.Modification == nil || st.Modification.ModKind != "ability_word" || len(st.Modification.Args) < 3 {
		return "", false
	}
	word, _ := st.Modification.Args[0].(string)
	mode, _ := st.Modification.Args[1].(string)
	body, _ := st.Modification.Args[2].(string)
	word = strings.ToLower(strings.TrimSpace(word))
	if body == "" || abilityWordSequenceWords[word] || (mode != "raw" && mode != "condition_only") {
		return "", false
	}
	// condition_only carries a Condition the reader derived from the body;
	// the body text still holds that condition, except "domain", which is
	// a count, not a condition.
	if st.Condition != nil && mode == "condition_only" && st.Condition.Kind != "domain" &&
		!strings.Contains(strings.ToLower(body), "if ") {
		return "", false
	}
	return strings.TrimSpace(body), true
}

// AbilityWordSpellBodies lists the ability-word sentences an instant or
// sorcery with this AST resolves as its body (only when it has no typed
// body; bareStaticSpellBodyEffect). The corpus census asks it.
func AbilityWordSpellBodies(ast *gameast.CardAST) []string {
	if ast == nil {
		return nil
	}
	bodies := map[string]bool{}
	for _, ab := range ast.Abilities {
		if st, ok := ab.(*gameast.Static); ok {
			if b, ok := AbilityWordSpellBodyText(st); ok {
				bodies[b] = true
			}
		}
	}
	if len(bodies) == 0 {
		return nil
	}
	eff := collectSpellEffect(&Card{Name: ast.Name, Types: []string{"instant"}, AST: ast})
	var items []gameast.Effect
	if seq, ok := eff.(*gameast.Sequence); ok {
		items = seq.Items
	} else if eff != nil {
		items = []gameast.Effect{eff}
	}
	var out []string
	for _, it := range items {
		if me, ok := it.(*gameast.ModificationEffect); ok && me.ModKind == "parsed_tail" && len(me.Args) > 0 {
			if t, _ := me.Args[0].(string); bodies[t] {
				out = append(out, t)
			}
		}
	}
	return out
}
