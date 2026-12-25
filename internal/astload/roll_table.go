package astload

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// postProcessRollTable rebuilds a "Roll a d20" result table (#1428).
//
// The export splits a table into one Static per row, and each further
// sentence of a row into its own Static:
//
//	Cone of Cold   Static{tse: roll_die [20]}          "roll a d20"
//	               Static{tse: roll_table_row []}      "1-9 | tap all creatures ..."
//	               Static{tse: roll_table_row []}      "10-19 | tap all creatures ..."
//	               Static{no_untap}                    "those creatures don't untap ..."
//	               Static{tse: roll_table_row []}      "20 | tap all creatures ..."
//	               ...
//
// The row node has no args, so a row resolved as an unhandled
// modification (parser_gap), and a typed sentence under a row resolved on
// every roll. The loader folds the rows into ONE "roll_table" effect
// appended to the ability that rolls (a triggered/activated ability, or
// the spell sentence that rolls). Each row carries its range, its text and
// its rider sentences. The row and rider Statics are neutralized in place
// (kind roll_table_part, no args) so ability indices do not shift and they
// no longer resolve on their own.
//
// Effect shape: ModificationEffect{ModKind: "roll_table", Args: [sides,
// rollSelf, modifier, row...]}, where each row is a ModificationEffect
// {ModKind: "roll_table_entry", Args: [lo, hi, text, rider...]} and a rider
// is a gameast.Effect or a raw sentence string. rollSelf is true when the
// rolling ability has no roll_die node of its own (the roll is buried in
// residual text), so the table rolls the die itself.
func postProcessRollTable(card *gameast.CardAST) {
	if card == nil {
		return
	}
	first := -1
	for i, ab := range card.Abilities {
		if _, _, _, ok := rollTableRowOf(ab); ok {
			first = i
			break
		}
	}
	if first <= 0 {
		return
	}
	anchor := -1
	for j := first - 1; j >= 0; j-- {
		if strings.Contains(strings.ToLower(abilityRaw(card.Abilities[j])), "d20") {
			anchor = j
			break
		}
	}
	if anchor < 0 {
		return
	}
	anchorRaw := strings.ToLower(abilityRaw(card.Abilities[anchor]))

	// Collect the rows and the rider sentences under each.
	var rows []interface{}
	var parts []int
	var cur *gameast.ModificationEffect
	for j := first; j < len(card.Abilities); j++ {
		ab := card.Abilities[j]
		if lo, hi, text, ok := rollTableRowOf(ab); ok {
			cur = &gameast.ModificationEffect{ModKind: "roll_table_entry", Args: []interface{}{lo, hi, text}}
			rows = append(rows, cur)
			parts = append(parts, j)
			continue
		}
		st, ok := ab.(*gameast.Static)
		if !ok || cur == nil {
			break
		}
		rider := rollTableRider(st)
		if rider == nil {
			break
		}
		cur.Args = append(cur.Args, rider)
		parts = append(parts, j)
	}
	if len(rows) == 0 {
		return
	}

	switch a := card.Abilities[anchor].(type) {
	case *gameast.Triggered:
		a.Effect = appendRingTempt(a.Effect, newRollTable(anchorRaw, !effectHasModKind(a.Effect, "roll_die"), rows))
	case *gameast.Activated:
		a.Effect = appendRingTempt(a.Effect, newRollTable(anchorRaw, !effectHasModKind(a.Effect, "roll_die"), rows))
	case *gameast.Static:
		m := a.Modification
		if m != nil && m.ModKind == "ability_word" && len(m.Args) >= 3 {
			// "Siege Monster — When this creature enters, roll a d20."
			// (postProcessAbilityWordTail).
			inner, ok := m.Args[2].(*gameast.Triggered)
			if !ok || inner == nil {
				return
			}
			inner.Effect = appendRingTempt(inner.Effect, newRollTable(anchorRaw, !effectHasModKind(inner.Effect, "roll_die"), rows))
			break
		}
		if m == nil || (m.ModKind != "typed_spell_effect" && m.ModKind != "spell_effect") || len(m.Args) == 0 {
			// The rolling sentence is not a resolvable spell sentence
			// (an unparsed "when this creature enters, roll a d20"):
			// nothing would ever run the table, so leave the card alone.
			return
		}
		var body gameast.Effect
		switch inner := m.Args[0].(type) {
		case gameast.Effect:
			body = inner
		case *gameast.Modification:
			if inner == nil || inner.ModKind == "" {
				return
			}
			body = &gameast.ModificationEffect{ModKind: inner.ModKind, Args: inner.Args}
		default:
			return
		}
		m.Args[0] = appendRingTempt(body, newRollTable(anchorRaw, !effectHasModKind(body, "roll_die"), rows))
	default:
		return
	}
	for _, j := range parts {
		if st, ok := card.Abilities[j].(*gameast.Static); ok {
			st.Modification = &gameast.Modification{ModKind: "roll_table_part"}
			st.Condition = nil
		}
	}
}

func newRollTable(anchorRaw string, rollSelf bool, rows []interface{}) *gameast.ModificationEffect {
	args := []interface{}{20, rollSelf, rollTableModifier(anchorRaw)}
	args = append(args, rows...)
	return &gameast.ModificationEffect{ModKind: "roll_table", Args: args}
}

// rollTableModifier names the "and add / subtract ..." clause of the roll
// that the engine evaluates; "" for a plain roll or a clause it cannot.
func rollTableModifier(raw string) string {
	switch {
	case strings.Contains(raw, "and add the number of cards in your hand"):
		return "add_hand_size"
	case strings.Contains(raw, "and subtract the number of cards in your hand"):
		return "sub_hand_size"
	case strings.Contains(raw, "and add the greatest power among creatures you control"):
		return "add_greatest_power"
	}
	return ""
}

var rollTableRowRE = regexp.MustCompile(`^(\d+)(?:\s*[-–—]\s*(\d+)|(\+))?\s*\|\s*(.*)$`)

// rollTableRowOf reports whether ab is a table-row Static ("1-9 | ...",
// "20 | ...", "15+ | ...") and returns its range and row text.
func rollTableRowOf(ab gameast.Ability) (lo, hi int, text string, ok bool) {
	st, isStatic := ab.(*gameast.Static)
	if !isStatic {
		return 0, 0, "", false
	}
	m := rollTableRowRE.FindStringSubmatch(strings.TrimSpace(st.Raw))
	if m == nil {
		return 0, 0, "", false
	}
	lo, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, 0, "", false
	}
	switch {
	case m[2] != "":
		if hi, err = strconv.Atoi(m[2]); err != nil {
			return 0, 0, "", false
		}
	case m[3] != "":
		hi = 1 << 20
	default:
		hi = lo
	}
	return lo, hi, strings.TrimSpace(m[4]), true
}

// rollTableRider converts a sentence under a row into a rider: the typed
// effect when the parser produced one, else the raw sentence (resolved by
// text). nil when the Static has no text.
func rollTableRider(st *gameast.Static) interface{} {
	if m := st.Modification; m != nil && st.Condition == nil &&
		(m.ModKind == "typed_spell_effect" || m.ModKind == "spell_effect") && len(m.Args) > 0 {
		if eff, ok := m.Args[0].(gameast.Effect); ok && eff != nil {
			return eff
		}
	}
	if raw := strings.TrimSpace(st.Raw); raw != "" {
		return raw
	}
	return nil
}

func abilityRaw(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Triggered:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	case *gameast.Static:
		return a.Raw
	}
	return ""
}

// effectHasModKind reports whether eff (or an item of a Sequence) is a
// ModificationEffect of the given kind.
func effectHasModKind(eff gameast.Effect, kind string) bool {
	switch e := eff.(type) {
	case *gameast.ModificationEffect:
		return e != nil && e.ModKind == kind
	case *gameast.Sequence:
		if e == nil {
			return false
		}
		for _, it := range e.Items {
			if effectHasModKind(it, kind) {
				return true
			}
		}
	}
	return false
}
