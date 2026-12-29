package astload

import (
	"reflect"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// long_tail_yield.go — the exporter's long-tail stubs
// (scripts/extensions/long_tail_handlers.py) replaced a card's WHOLE AST
// with one `<long-tail:slug>` custom static, because the grammar once
// left one clause of the card unparsed. The grammar has since learned
// most of those clauses, but the stub still won, so a card such as
// Control Magic did nothing at all. The per_card.py snowflake stubs
// ("<per-card:slug>") yield the same way when their handler emits only
// placeholders and the grammar's parse is fully typed (no fallback node).
//
// The exporter now runs the grammar first. When it parses the card with
// no parse error, the row carries the grammar's abilities with the stub's
// placeholders appended as markers whose raw text starts "<yield:" (the
// stub's own raw with "yield:" inserted). This pass decides which one the
// engine uses:
//
//   - a Go per_card handler implements the card (PlaceholderHandled):
//     keep the stub (its raw text restored) and the keywords only,
//     exactly the shape the handler was written against, so nothing
//     fires twice;
//   - otherwise: drop the markers; the grammar's abilities are the card.
//
// A row with no "<yield:" marker (the grammar still fails, or the stub
// never yields) is left as exported.

// PlaceholderHandled reports whether a per_card handler implements the
// named card. Installed by the per_card package at init; nil means no
// handlers are linked in (offline tools), so every stub yields.
var PlaceholderHandled func(name string) bool

const yieldMarkerPrefix = "<yield:"

func postProcessLongTailYield(card *gameast.CardAST, oracle, typeLine string) {
	if card == nil {
		return
	}
	markers := 0
	for _, ab := range card.Abilities {
		if strings.HasPrefix(abilityRawText(ab), yieldMarkerPrefix) {
			markers++
		}
	}
	if markers == 0 {
		return
	}
	// The stub also wins when the grammar's parse brings in a mass,
	// extra-turn or game-result node (yieldRefusedNode): the exporter
	// refuses those yields too; this guards a dataset exported before it
	// did.
	handled := PlaceholderHandled != nil && PlaceholderHandled(card.Name)
	if !handled {
		for _, ab := range card.Abilities {
			if !strings.HasPrefix(abilityRawText(ab), yieldMarkerPrefix) && yieldRefusedNode(reflect.ValueOf(ab)) {
				handled = true
				break
			}
		}
	}
	// The stub also wins when the loader's own placeholder rebuild
	// (placeholder_sentences.go and friends) turns the stub back into a
	// whole card from the oracle text: those rebuilds were written for
	// these cards and are typed where the grammar's parse is not (Corpse
	// Dance's top-of-graveyard return read as residual text, Tempt with
	// Bunnies' tempting offer as an ability-word line, Slave of Bolas'
	// haste as a pronoun grant).
	// A spell's rebuild reads every line itself (buyback included) and
	// only runs on a lone placeholder, so its keywords go with the stub.
	dropKeywords := false
	if !handled && rebuildsFromOracle(card, oracle, typeLine) {
		handled = true
		dropKeywords = yieldSpellType(typeLine)
	}
	kept := card.Abilities[:0]
	for _, ab := range card.Abilities {
		marker := strings.HasPrefix(abilityRawText(ab), yieldMarkerPrefix)
		_, keyword := ab.(*gameast.Keyword)
		switch {
		case handled && marker:
			setAbilityRawText(ab, "<"+strings.TrimPrefix(abilityRawText(ab), yieldMarkerPrefix))
			kept = append(kept, ab)
		case handled && keyword && !dropKeywords, !handled && !marker:
			kept = append(kept, ab)
		}
	}
	card.Abilities = kept
}

func abilityRawText(ab gameast.Ability) string {
	switch a := ab.(type) {
	case *gameast.Static:
		return a.Raw
	case *gameast.Triggered:
		return a.Raw
	case *gameast.Activated:
		return a.Raw
	}
	return ""
}

func setAbilityRawText(ab gameast.Ability, raw string) {
	switch a := ab.(type) {
	case *gameast.Static:
		a.Raw = raw
	case *gameast.Triggered:
		a.Raw = raw
	case *gameast.Activated:
		a.Raw = raw
	}
}

// yieldRefusedNode reports whether v holds a typed node a yielded stub
// must not bring in: Destroy / Exile / Bounce / Sacrifice / GainControl /
// Reanimate / Damage / CopyPermanent over all or each, or any ExtraTurn /
// WinGame / LoseGame / SetLife. The grammar drops qualifiers on these
// shapes often enough (Golden Argosy's "exile each creature that crewed
// it" read as "exile each creature") that the inert stub is safer.
// Mirrors scripts/parser.py _has_high_impact_node.
func yieldRefusedNode(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Interface, reflect.Ptr:
		if v.IsNil() {
			return false
		}
		return yieldRefusedNode(v.Elem())
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if yieldRefusedNode(v.Index(i)) {
				return true
			}
		}
	case reflect.Struct:
		switch v.Type() {
		case reflect.TypeOf(gameast.ExtraTurn{}), reflect.TypeOf(gameast.WinGame{}),
			reflect.TypeOf(gameast.LoseGame{}), reflect.TypeOf(gameast.SetLife{}):
			return true
		case reflect.TypeOf(gameast.Destroy{}), reflect.TypeOf(gameast.Exile{}), reflect.TypeOf(gameast.Bounce{}),
			reflect.TypeOf(gameast.Sacrifice{}), reflect.TypeOf(gameast.GainControl{}), reflect.TypeOf(gameast.Reanimate{}),
			reflect.TypeOf(gameast.Damage{}), reflect.TypeOf(gameast.CopyPermanent{}):
			for _, f := range []string{"Target", "Query"} {
				if fv := v.FieldByName(f); fv.IsValid() {
					if q := fv.FieldByName("Quantifier"); q.IsValid() && (q.String() == "all" || q.String() == "each") {
						return true
					}
				}
			}
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() && yieldRefusedNode(v.Field(i)) {
				return true
			}
		}
	}
	return false
}

// rebuildsFromOracle reports whether the stub alone (with the card's
// keywords) is rebuilt by the placeholder passes into a card with no
// placeholder left. It runs the passes on a scratch copy.
func rebuildsFromOracle(card *gameast.CardAST, oracle, typeLine string) bool {
	if oracle == "" {
		return false
	}
	trial := &gameast.CardAST{Name: card.Name, FullyParsed: card.FullyParsed, Faces: card.Faces}
	for _, ab := range card.Abilities {
		raw := abilityRawText(ab)
		if strings.HasPrefix(raw, yieldMarkerPrefix) {
			st, ok := ab.(*gameast.Static)
			if !ok || st.Modification == nil {
				return false // a marker the rebuild passes do not read
			}
			cp := *st
			cp.Raw = "<" + strings.TrimPrefix(raw, yieldMarkerPrefix)
			trial.Abilities = append(trial.Abilities, &cp)
			continue
		}
		if _, kw := ab.(*gameast.Keyword); kw && !yieldSpellType(typeLine) {
			trial.Abilities = append(trial.Abilities, ab)
		}
	}
	postProcessOracleRecover(trial, oracle)
	postProcessLongTailKeywords(trial, oracle)
	postProcessNonSubtypeModal(trial, oracle, typeLine)
	postProcessPlaceholderFlicker(trial, oracle, typeLine)
	postProcessPlaceholderSentences(trial, card.Name, oracle, typeLine)
	postProcessGraveyardReturnRoll(trial, oracle, typeLine)
	for _, ab := range trial.Abilities {
		if strings.HasPrefix(strings.TrimSpace(abilityRawText(ab)), "<") {
			return false
		}
		if st, ok := ab.(*gameast.Static); ok && st.Modification != nil && st.Modification.ModKind == "custom" {
			return false
		}
	}
	return len(trial.Abilities) > 0
}

func yieldSpellType(typeLine string) bool {
	tl := strings.ToLower(typeLine)
	if i := strings.Index(tl, " // "); i >= 0 {
		tl = tl[:i]
	}
	return strings.Contains(tl, "instant") || strings.Contains(tl, "sorcery")
}
