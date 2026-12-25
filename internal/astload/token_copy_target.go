package astload

import (
	"regexp"
	"strings"

	"github.com/hexdek/hexdek/internal/gameast"
)

// token_copy_target.go — "create a token that's a copy of target [artifact |
// creature] token you control" (Worldwalker Helm, Saheeli's Directive-style
// token copiers, ~20 corpus abilities). The exporter keeps the copy source
// as Filter{base: artifact} and drops "token", so Worldwalker Helm copied
// Sol Ring and Tree of Tales (tape r5 g404, r6 g505). This pass marks the
// copy-source filter with Extra "token" when the sentence says so; the
// engine's permanent matcher reads it.

var reCopyOfTargetToken = regexp.MustCompile(`\bcopy of target (?:[a-z]+ )?token\b`)

func postProcessTokenCopyTarget(card *gameast.CardAST) {
	if card == nil {
		return
	}
	for _, ab := range card.Abilities {
		switch a := ab.(type) {
		case *gameast.Activated:
			markTokenCopySource(a.Effect, a.Raw)
		case *gameast.Triggered:
			markTokenCopySource(a.Effect, a.Raw)
		case *gameast.Static:
			if a.Modification != nil && a.Modification.ModKind == "typed_spell_effect" {
				for _, arg := range a.Modification.Args {
					if e, ok := arg.(gameast.Effect); ok {
						markTokenCopySource(e, a.Raw)
					}
				}
			}
		}
	}
	for _, f := range card.Faces {
		postProcessTokenCopyTarget(f)
	}
}

func markTokenCopySource(eff gameast.Effect, raw string) {
	if eff == nil || !reCopyOfTargetToken.MatchString(strings.ToLower(raw)) {
		return
	}
	switch e := eff.(type) {
	case *gameast.CreateToken:
		if e.IsCopyOf != nil && !strings.Contains(strings.ToLower(e.IsCopyOf.Base), "token") {
			addExtra(e.IsCopyOf, "token")
		}
	case *gameast.Sequence:
		for _, it := range e.Items {
			markTokenCopySource(it, raw)
		}
	}
}
