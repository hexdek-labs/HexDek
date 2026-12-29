package astload

import (
	"reflect"
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// exile_until_leaves.go — "exile target nonland permanent an opponent
// controls until this enchantment leaves the battlefield" (Banishing Light,
// Cast Out, Ixalan's Binding, Silkwrap, Banisher Priest + ~115).
//
// The exporter drops the duration clause, so the Exile node's Until is
// empty and the card stayed exiled forever. The loader marks the node
// Until "leaves_battlefield" when the ability's own text carries the
// clause for its source ("until this/~ ... leaves the battlefield"). The
// engine then links the exiled card to the source and returns it when the
// source leaves (CR 610.3).

var exileUntilLeavesRE = regexp.MustCompile(`\bexile[^.]*\buntil (this|~)( [a-z]+)? leaves the battlefield`)

func postProcessExileUntilLeaves(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		raw := ""
		switch a := ab.(type) {
		case *gameast.Triggered:
			raw = a.Raw
		case *gameast.Activated:
			raw = a.Raw
		case *gameast.Static:
			raw = a.Raw
		}
		if !exileUntilLeavesRE.MatchString(strings.ToLower(raw)) {
			continue
		}
		var exiles []*gameast.Exile
		collectExiles(reflect.ValueOf(ab), &exiles, 0)
		if len(exiles) != 1 || exiles[0].Until != "" {
			continue
		}
		exiles[0].Until = "leaves_battlefield"
	}
	for _, f := range card.Faces {
		postProcessExileUntilLeaves(f)
	}
}
