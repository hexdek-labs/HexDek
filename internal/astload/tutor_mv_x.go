package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// tutor_mv_x.go — Whir of Invention (tape r10 g904): "search your library
// for an artifact card with mana value X or less" exported its query as a
// bare artifact filter; the X bound was dropped, so with X=2 it fetched a
// mana value 3 artifact. When a search sentence bounds the card's mana
// value by the spell's own X (no "where X is …" redefinition), mark the
// tutor query with Extra "mana_value_le_x"; the tutor resolver compares
// against the resolving spell's X.

var tutorMVXRE = regexp.MustCompile(`\bsearch your library for [^.]*? with mana value x or less\b`)

func markTutorMVX(eff gameast.Effect, raw string) {
	switch e := eff.(type) {
	case *gameast.Tutor:
		addExtra(&e.Query, "mana_value_le_x")
	case *gameast.Sequence:
		for _, it := range e.Items {
			markTutorMVX(it, raw)
		}
	}
}

func postProcessTutorMVX(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		// An activated ability whose X is chosen as it is activated
		// (Tezzeret the Seeker's "−X: search your library for an artifact
		// card with mana value X or less"; tape r19 g1804).
		if act, ok := ab.(*gameast.Activated); ok {
			raw := strings.ToLower(act.Raw)
			if tutorMVXRE.MatchString(raw) && !strings.Contains(raw, "where x is") {
				markTutorMVX(act.Effect, raw)
			}
			continue
		}
		st, ok := ab.(*gameast.Static)
		if !ok || st.Modification == nil || st.Modification.ModKind != "typed_spell_effect" {
			continue
		}
		raw := strings.ToLower(st.Raw)
		if !tutorMVXRE.MatchString(raw) || strings.Contains(raw, "where x is") {
			continue
		}
		for _, arg := range st.Modification.Args {
			if e, ok := arg.(gameast.Effect); ok {
				markTutorMVX(e, raw)
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTutorMVX(f)
	}
}
